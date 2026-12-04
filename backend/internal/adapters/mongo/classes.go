package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// CollClasses é a coleção de turmas.
const CollClasses = "classes"

type classDoc struct {
	ID       string `bson:"_id"`
	TenantID string `bson:"tenant_id"`
	// OwnerID e Subject são o espelho do primeiro vínculo (F1-02): uma versão
	// anterior da API, ainda no ar durante o deploy ou num rollback, lê e
	// regrava a turma por eles. A fonte da verdade é Teachers.
	OwnerID string `bson:"owner_id"`
	Name    string `bson:"name"`
	Grade   string `bson:"grade"`
	Subject string `bson:"subject"`
	Status  string `bson:"status,omitempty"`
	// CoordinatorIDs são os coordenadores responsáveis (F1-01b).
	CoordinatorIDs []string        `bson:"coordinator_ids,omitempty"`
	Teachers       []assignmentDoc `bson:"teachers"`
	Students       []studentDoc    `bson:"students"`
	Weekdays       []int           `bson:"weekdays,omitempty"`
	StartTime      string          `bson:"start_time,omitempty"`
	// SchoolYear é o ano letivo (F1-18). Documento anterior não tem o campo:
	// vale o ano de criação, e a próxima gravação já o escreve.
	SchoolYear   int       `bson:"school_year,omitempty"`
	PromotedFrom string    `bson:"promoted_from,omitempty"`
	PromotedTo   string    `bson:"promoted_to,omitempty"`
	CreatedAt    time.Time `bson:"created_at"`
	UpdatedAt    time.Time `bson:"updated_at"`
}

type assignmentDoc struct {
	TeacherID string `bson:"teacher_id"`
	Subject   string `bson:"subject"`
}

type studentDoc struct {
	ID        string    `bson:"id"`
	Name      string    `bson:"name"`
	Email     string    `bson:"email"`
	CreatedAt time.Time `bson:"created_at"`
}

func toClassDoc(c *classroom.Class) classDoc {
	students := make([]studentDoc, 0, len(c.Students))
	for _, s := range c.Students {
		students = append(students, studentDoc{
			ID: s.ID, Name: s.Name, Email: s.Email, CreatedAt: s.CreatedAt,
		})
	}
	teachers := make([]assignmentDoc, 0, len(c.Teachers))
	for _, a := range c.Teachers {
		teachers = append(teachers, assignmentDoc{TeacherID: a.TeacherID, Subject: a.Subject})
	}
	d := classDoc{
		ID: c.ID, TenantID: c.TenantID,
		Name: c.Name, Grade: c.Grade, Teachers: teachers, Status: string(c.Status), CoordinatorIDs: c.Coordinators,
		Students: students, Weekdays: c.Weekdays, StartTime: c.StartTime,
		SchoolYear: c.Year(), PromotedFrom: c.PromotedFrom, PromotedTo: c.PromotedTo,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
	if len(teachers) > 0 {
		d.OwnerID, d.Subject = teachers[0].TeacherID, teachers[0].Subject
	}
	return d
}

func fromClassDoc(d classDoc) *classroom.Class {
	students := make([]classroom.Student, 0, len(d.Students))
	for _, s := range d.Students {
		students = append(students, classroom.Student{
			ID: s.ID, Name: s.Name, Email: s.Email, CreatedAt: s.CreatedAt,
		})
	}
	teachers := make([]classroom.Assignment, 0, len(d.Teachers))
	for _, a := range d.Teachers {
		teachers = append(teachers, classroom.Assignment{TeacherID: a.TeacherID, Subject: a.Subject})
	}
	// Documento sem teachers (anterior à F1-02, ou regravado por uma versão
	// anterior da API): o dono e a disciplina antigos viram o vínculo.
	if d.Teachers == nil && d.OwnerID != "" {
		teachers = append(teachers, classroom.Assignment{TeacherID: d.OwnerID, Subject: d.Subject})
	}
	return &classroom.Class{
		ID: d.ID, TenantID: d.TenantID,
		Name: d.Name, Grade: d.Grade, Teachers: teachers, Status: classroom.Status(d.Status), Coordinators: d.CoordinatorIDs,
		Students: students, Weekdays: d.Weekdays, StartTime: d.StartTime,
		SchoolYear: d.SchoolYear, PromotedFrom: d.PromotedFrom, PromotedTo: d.PromotedTo,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

// legacyOwner acha a turma ainda sem teachers pelo dono antigo.
func legacyOwner(teacherID string) bson.M {
	return bson.M{"owner_id": teacherID, "teachers": bson.M{"$exists": false}}
}

// dropIndexIfExists derruba um índice que mudou de forma; não existir é ok.
func dropIndexIfExists(ctx context.Context, coll *mongo.Collection, name string) {
	_, _ = coll.Indexes().DropOne(ctx, name)
}

// migrateRecordSubjects dá a disciplina da turma à chamada, ao fechamento e à
// foto do boletim gravados antes da F1-02 (sem o campo subject). Até ali,
// toda turma tinha uma disciplina só: a do primeiro vínculo. Idempotente.
func (r *Repo) migrateRecordSubjects(ctx context.Context) error {
	ctx = CrossTenant(ctx, "migração F1-02: chamada e fechamento ganham a disciplina da turma, em todas as escolas")
	for _, coll := range []*mongo.Collection{r.attendance, r.closures, r.results} {
		missing := bson.M{"subject": bson.M{"$exists": false}}
		classIDs, err := coll.Distinct(ctx, "class_id", missing)
		if err != nil {
			return err
		}
		for _, id := range classIDs {
			classID, _ := id.(string)
			var d classDoc
			subject := ""
			if err := r.classes.FindOne(ctx, bson.M{"_id": classID}).Decode(&d); err == nil && len(d.Teachers) > 0 {
				subject = d.Teachers[0].Subject
			} else if err == nil {
				subject = d.Subject
			}
			if _, err := coll.UpdateMany(ctx, bson.M{"class_id": classID, "subject": bson.M{"$exists": false}},
				bson.M{"$set": bson.M{"subject": subject}}); err != nil {
				return err
			}
		}
	}
	return nil
}

// RenameClassSubject leva o histórico da disciplina para o nome novo.
func (r *Repo) RenameClassSubject(ctx context.Context, tenantID, classID, from, to string) error {
	for _, coll := range []*mongo.Collection{r.attendance, r.closures, r.results} {
		if _, err := coll.UpdateMany(ctx, bson.M{"tenant_id": tenantID, "class_id": classID, "subject": from},
			bson.M{"$set": bson.M{"subject": to}}); err != nil {
			return err
		}
	}
	return nil
}

// migrateClassTeachers converte as turmas anteriores à F1-02: o dono e a
// disciplina viram o primeiro vínculo. Idempotente; roda na subida da API.
func (r *Repo) migrateClassTeachers(ctx context.Context) (int64, error) {
	ctx = CrossTenant(ctx, "migração F1-02: dono da turma vira vínculo, em todas as escolas")
	withOwner, err := r.classes.UpdateMany(ctx,
		bson.M{"teachers": bson.M{"$exists": false}, "owner_id": bson.M{"$nin": bson.A{"", nil}}},
		mongo.Pipeline{{{Key: "$set", Value: bson.M{"teachers": bson.A{bson.M{
			"teacher_id": "$owner_id", "subject": bson.M{"$ifNull": bson.A{"$subject", ""}},
		}}}}}})
	if err != nil {
		return 0, err
	}
	if _, err := r.classes.UpdateMany(ctx, bson.M{"teachers": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"teachers": bson.A{}}}); err != nil {
		return 0, err
	}
	return withOwner.ModifiedCount, nil
}

// migrateClassYear grava o ano letivo nas turmas que não o têm (F1-18): o
// ano em que foram criadas, no fuso da escola. As turmas de produção de
// antes da F1-18 são todas de 2026. Idempotente; roda em toda subida da API,
// e por isso também conserta a turma regravada sem o campo por uma versão
// anterior (deploy em andamento ou rollback).
func (r *Repo) migrateClassYear(ctx context.Context) (int64, error) {
	ctx = CrossTenant(ctx, "migração F1-18: ano letivo da turma, em todas as escolas")
	res, err := r.classes.UpdateMany(ctx,
		bson.M{"school_year": bson.M{"$exists": false}},
		mongo.Pipeline{{{Key: "$set", Value: bson.M{"school_year": bson.M{
			"$year": bson.M{"date": "$created_at", "timezone": "America/Sao_Paulo"},
		}}}}})
	if err != nil {
		return 0, err
	}
	return res.ModifiedCount, nil
}

// InsertClass grava uma turma nova.
func (r *Repo) InsertClass(ctx context.Context, c *classroom.Class) error {
	_, err := r.classes.InsertOne(ctx, toClassDoc(c))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("turma já existe")
	}
	return err
}

// UpdateClass substitui a turma.
func (r *Repo) UpdateClass(ctx context.Context, c *classroom.Class) error {
	res, err := r.classes.ReplaceOne(ctx, bson.M{"_id": c.ID, "tenant_id": c.TenantID}, toClassDoc(c))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("turma não encontrada")
	}
	return nil
}

// FindClassByID devolve a turma do tenant.
func (r *Repo) FindClassByID(ctx context.Context, tenantID, id string) (*classroom.Class, error) {
	var d classDoc
	err := r.classes.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return fromClassDoc(d), nil
}

// ListClasses lista as turmas (teacherID vazio = tenant inteiro; senão, as
// turmas em que o professor tem algum vínculo).
func (r *Repo) ListClasses(ctx context.Context, tenantID, teacherID string) ([]*classroom.Class, error) {
	q := bson.M{"tenant_id": tenantID}
	if teacherID != "" {
		q["$or"] = bson.A{bson.M{"teachers.teacher_id": teacherID}, legacyOwner(teacherID)}
	}
	cur, err := r.classes.Find(ctx,
		q,
		options.Find().SetSort(bson.D{{Key: "name", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	out := make([]*classroom.Class, 0)
	for cur.Next(ctx) {
		var d classDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, fromClassDoc(d))
	}
	return out, cur.Err()
}

// DeleteClass remove a turma.
func (r *Repo) DeleteClass(ctx context.Context, tenantID, id string) error {
	res, err := r.classes.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("turma não encontrada")
	}
	return nil
}
