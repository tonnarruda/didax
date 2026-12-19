package mongo_test

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
)

// F1-02: a turma antiga (owner_id + subject) vira um vínculo na subida da
// API; turma regravada por uma versão anterior (sem teachers) continua
// achável pelo professor; e o documento novo espelha o primeiro vínculo em
// owner_id/subject, para um rollback não perder o dono.
func TestClassTeachersMigrationAndRoundTrip(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	legacy := func(id, owner, subject string) bson.M {
		return bson.M{"_id": id, "tenant_id": tenant, "owner_id": owner, "name": id, "grade": "7º ano", "subject": subject,
			"students": bson.A{}, "created_at": now, "updated_at": now}
	}
	if _, err := raw.Collection(mongoadapter.CollClasses).InsertMany(ctx, []any{legacy("cls_old", "usr_ana", "Ciências"), legacy("cls_noowner", "", "")}); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Teachers []struct {
			TeacherID string `bson:"teacher_id"`
			Subject   string `bson:"subject"`
		} `bson:"teachers"`
	}
	if err := raw.Collection(mongoadapter.CollClasses).FindOne(ctx, bson.M{"_id": "cls_old"}).Decode(&doc); err != nil ||
		len(doc.Teachers) != 1 || doc.Teachers[0].TeacherID != "usr_ana" || doc.Teachers[0].Subject != "Ciências" {
		t.Fatalf("migração: %+v, %v", doc, err)
	}
	var noOwner bson.M
	_ = raw.Collection(mongoadapter.CollClasses).FindOne(ctx, bson.M{"_id": "cls_noowner"}).Decode(&noOwner)
	if v, ok := noOwner["teachers"].(bson.A); !ok || len(v) != 0 {
		t.Fatalf("turma sem dono tem que ganhar teachers vazio: %v", noOwner["teachers"])
	}
	// Rodar de novo não muda nada.
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}

	// Versão anterior da API regravou a turma sem teachers durante o deploy.
	if _, err := raw.Collection(mongoadapter.CollClasses).InsertOne(ctx, legacy("cls_rollback", "usr_beto", "Artes")); err != nil {
		t.Fatal(err)
	}
	list, err := repo.ListClasses(ctx, tenant, "usr_beto")
	if err != nil || len(list) != 1 || list[0].ID != "cls_rollback" || list[0].TeacherOf("Artes") != "usr_beto" {
		t.Fatalf("turma sem teachers achada pelo dono antigo: %+v, %v", list, err)
	}

	// Ida e volta com dois professores, e o espelho do primeiro vínculo.
	c, _ := classroom.New("cls_new", tenant, "usr_ana", "8º A", "8º ano", "História", now)
	_ = c.Assign("usr_beto", "Matemática", now)
	if err := repo.InsertClass(ctx, c); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindClassByID(ctx, tenant, "cls_new")
	if err != nil || len(got.Teachers) != 2 || got.TeacherOf("Matemática") != "usr_beto" {
		t.Fatalf("ida e volta: %+v, %v", got, err)
	}
	for teacher, want := range map[string]int{"usr_beto": 2, "usr_ana": 2, "usr_caio": 0} {
		if list, _ := repo.ListClasses(ctx, tenant, teacher); len(list) != want {
			t.Fatalf("turmas de %s = %d, quer %d", teacher, len(list), want)
		}
	}
	// F1-03: a situação sobrevive ao banco; turma antiga (sem status) é ativa.
	if err := got.SetStatus(classroom.StatusEnded, now); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateClass(ctx, got); err != nil {
		t.Fatal(err)
	}
	if again, _ := repo.FindClassByID(ctx, tenant, "cls_new"); again.IsActive() || again.Status != classroom.StatusEnded {
		t.Fatalf("situação depois do banco = %q", again.Status)
	}
	if old, _ := repo.FindClassByID(ctx, tenant, "cls_old"); !old.IsActive() {
		t.Fatal("turma anterior à F1-03 tem que ser ativa")
	}
	var mirror bson.M
	_ = raw.Collection(mongoadapter.CollClasses).FindOne(ctx, bson.M{"_id": "cls_new"}).Decode(&mirror)
	if mirror["owner_id"] != "usr_ana" || mirror["subject"] != "História" {
		t.Fatalf("espelho para rollback = %v / %v", mirror["owner_id"], mirror["subject"])
	}
}

// F1-02 parte 2: chamada e fechamento antigos (sem subject) ganham a
// disciplina da turma; o índice único antigo (turma + data) sai, e duas
// disciplinas fazem chamada no mesmo dia.
func TestRecordSubjectsMigration(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	_, raw, err := mongoadapter.Connect(ctx, os.Getenv("MONGO_URI"), "didax_test_"+t.Name())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	att := raw.Collection(mongoadapter.CollAttendanceSessions)
	// Índice e documentos como estavam antes da F1-02.
	_, _ = att.Indexes().DropOne(ctx, "tenant_id_1_class_id_1_subject_1_date_-1")
	if _, err := att.Indexes().CreateOne(ctx, mongodriver.IndexModel{
		Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "date", Value: -1}}, Options: options.Index().SetUnique(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Collection(mongoadapter.CollClasses).InsertOne(ctx, bson.M{"_id": "cls_a", "tenant_id": tenant, "owner_id": "usr_ana", "name": "7º A",
		"subject": "Ciências", "students": bson.A{}, "created_at": now, "updated_at": now}); err != nil {
		t.Fatal(err)
	}
	if _, err := att.InsertOne(ctx, bson.M{"_id": "att_old", "tenant_id": tenant, "class_id": "cls_a", "owner_id": "usr_ana", "date": "2026-05-12",
		"marks": bson.A{}, "created_at": now, "updated_at": now}); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	list, err := repo.ListAttendance(ctx, tenant, "cls_a")
	if err != nil || len(list) != 1 || list[0].Subject != "Ciências" {
		t.Fatalf("chamada antiga migrada: %+v, %v", list, err)
	}
	other, _ := attendance.New("att_mat", tenant, "cls_a", "Matemática", "usr_beto", "2026-05-12", nil, now)
	if err := repo.UpsertAttendance(ctx, other); err != nil {
		t.Fatalf("segunda disciplina no mesmo dia (índice antigo tem que ter saído): %v", err)
	}
	if list, _ := repo.ListAttendance(ctx, tenant, "cls_a"); len(list) != 2 {
		t.Fatalf("chamadas no dia = %d, quer 2", len(list))
	}
	// Renomear a disciplina leva o histórico junto.
	if err := repo.RenameClassSubject(ctx, tenant, "cls_a", "Ciências", "Biologia"); err != nil {
		t.Fatal(err)
	}
	subjects := map[string]bool{}
	list, _ = repo.ListAttendance(ctx, tenant, "cls_a")
	for _, s := range list {
		subjects[s.Subject] = true
	}
	if !subjects["Biologia"] || subjects["Ciências"] || !subjects["Matemática"] {
		t.Fatalf("depois de renomear = %v", subjects)
	}
}
