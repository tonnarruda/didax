package mongo_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	mongoadapter "github.com/tonnarruda/didax/backend/internal/adapters/mongo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// US-01: usuário único, e-mail opcional (índices parciais), status persistido.
func TestUserDirectoryUsernameStatusAndOptionalEmail(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	a := &identity.User{ID: "stu_1", Username: "ana.5a", Name: "Ana", Role: lessonplan.RoleStudent, TenantID: tenant, Status: identity.StatusPending, CreatedAt: t0}
	b := &identity.User{ID: "stu_2", Username: "bia.5a", Name: "Bia", Role: lessonplan.RoleStudent, TenantID: tenant, CreatedAt: t0}
	if err := repo.InsertUser(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertUser(ctx, b); err != nil {
		t.Fatalf("dois usuários sem e-mail colidiram no índice: %v", err)
	}
	dup := &identity.User{ID: "stu_3", Username: "ana.5a", Name: "X", Role: lessonplan.RoleStudent, TenantID: tenant, CreatedAt: t0}
	if err := repo.InsertUser(ctx, dup); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("usuário duplicado = %v", err)
	}
	got, err := repo.FindUserByUsername(ctx, "ANA.5A")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "stu_1" || got.Status != identity.StatusPending || got.Email != "" || got.PasswordHash != "" {
		t.Fatalf("lido = %+v", got)
	}
	if _, err := repo.FindUserByEmail(ctx, ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("e-mail vazio achou alguém: %v", err)
	}

	// Update que colide com o usuário de outra pessoa é conflito, não erro genérico.
	b.Username = "ana.5a"
	if err := repo.UpdateUser(ctx, b); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("update colidindo = %v", err)
	}

	other := &identity.User{ID: "usr_o", Email: "o@x.com", Name: "O", Role: lessonplan.RoleProfessor, TenantID: other, CreatedAt: t0}
	_ = repo.InsertUser(ctx, other)
	list, err := repo.ListUsersByTenant(ctx, tenant)
	if err != nil || len(list) != 2 || list[0].ID != "stu_1" {
		t.Fatalf("ListUsersByTenant = %+v %v", list, err)
	}
}

// Migração: o índice único não parcial "email_1" (antes da SPEC-015) é trocado.
func TestEnsureIndexesMigratesLegacyEmailIndex(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI não definida")
	}
	ctx := context.Background()
	client, db, err := mongoadapter.Connect(ctx, uri, "didax_test_legacy_idx")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})
	users := db.Collection(mongoadapter.CollUsers)
	if _, err := users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true),
	}); err != nil {
		t.Fatal(err)
	}
	// Dado legado com e-mail.
	if _, err := users.InsertOne(ctx, bson.M{"_id": "usr_old", "email": "old@x.com", "name": "Old", "role": "professor", "tenant_id": tenant, "password_hash": "h", "created_at": t0}); err != nil {
		t.Fatal(err)
	}

	repo := mongoadapter.NewRepo(db)
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes sobre índice legado: %v", err)
	}
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes não é idempotente: %v", err)
	}
	names := indexNames(t, users)
	if names["email_1"] || !names["email_unique"] || !names["username_unique"] {
		t.Fatalf("índices = %v", names)
	}
	// Legado sem status continua ativo e encontrável.
	u, err := repo.FindUserByEmail(ctx, "old@x.com")
	if err != nil || !u.CanLogin() {
		t.Fatalf("legado = %+v %v", u, err)
	}
	for i, id := range []string{"stu_a", "stu_b"} {
		if err := repo.InsertUser(ctx, &identity.User{ID: id, Username: "aluno" + string(rune('a'+i)) + ".5a", Name: "A", Role: lessonplan.RoleStudent, TenantID: tenant, CreatedAt: t0}); err != nil {
			t.Fatalf("usuário sem e-mail depois da migração: %v", err)
		}
	}
	if err := repo.InsertUser(ctx, &identity.User{ID: "usr_dup", Email: "OLD@x.com", Name: "D", Role: lessonplan.RoleProfessor, TenantID: tenant, CreatedAt: t0}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("e-mail continua único? %v", err)
	}
}

func indexNames(t *testing.T, c *mongo.Collection) map[string]bool {
	t.Helper()
	cur, err := c.Indexes().List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var specs []bson.M
	if err := cur.All(context.Background(), &specs); err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, s := range specs {
		out[s["name"].(string)] = true
	}
	return out
}

// IV-03, IV-04: consumo atômico no Mongo, inclusive sob concorrência.
func TestInviteStoreMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	inv := identity.Invite{TokenHash: "h1", UserID: "stu_1", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)}
	if err := repo.InsertInvite(ctx, inv); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertInvite(ctx, inv); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("duplicado = %v", err)
	}
	if err := repo.ConsumeInvite(ctx, "h1", t0.Add(time.Hour)); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("consumo após expirar = %v", err)
	}

	var wg sync.WaitGroup
	wins := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wins <- repo.ConsumeInvite(ctx, "h1", t0) == nil
		}()
	}
	wg.Wait()
	close(wins)
	n := 0
	for w := range wins {
		if w {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d consumos venceram, quer 1", n)
	}
	got, err := repo.FindInvite(ctx, "h1")
	if err != nil || got.UsedAt == nil || got.TenantID != tenant {
		t.Fatalf("lido = %+v %v", got, err)
	}

	_ = repo.InsertInvite(ctx, identity.Invite{TokenHash: "h2", UserID: "stu_1", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)})
	_ = repo.InsertInvite(ctx, identity.Invite{TokenHash: "h3", UserID: "stu_2", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)})
	if err := repo.RevokeUserInvites(ctx, "stu_1", t0); err != nil {
		t.Fatal(err)
	}
	h1, _ := repo.FindInvite(ctx, "h1")
	h2, _ := repo.FindInvite(ctx, "h2")
	h3, _ := repo.FindInvite(ctx, "h3")
	if h1.RevokedAt != nil || h2.RevokedAt == nil || h3.RevokedAt != nil {
		t.Fatalf("revogação: h1=%v h2=%v h3=%v", h1.RevokedAt, h2.RevokedAt, h3.RevokedAt)
	}
	if err := repo.ConsumeInvite(ctx, "h2", t0); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("consumo de revogado = %v", err)
	}
	if _, err := repo.FindInvite(ctx, "nao"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("inexistente = %v", err)
	}
}

// SC-01, SC-02.
func TestSchoolRepositoryMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	b, _ := school.New("sch_b", "B", t0)
	a, _ := school.New("sch_a", "A", t0)
	for _, s := range []*school.School{b, a} {
		if err := repo.InsertSchool(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.InsertSchool(ctx, a); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("duplicada = %v", err)
	}
	_ = a.SetStatus(school.StatusSuspended, t0.Add(time.Hour))
	if err := repo.UpdateSchool(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindSchool(ctx, "sch_a")
	if err != nil || got.Active() || !got.UpdatedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("lida = %+v %v", got, err)
	}
	list, _ := repo.ListSchools(ctx)
	if len(list) != 2 || list[0].ID != "sch_a" {
		t.Fatalf("lista = %+v", list)
	}
	ghost, _ := school.New("sch_x", "X", t0)
	if err := repo.UpdateSchool(ctx, ghost); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("update inexistente = %v", err)
	}
	if _, err := repo.FindSchool(ctx, "sch_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("find inexistente = %v", err)
	}
}

// Regressão (auditoria #6): no Mongo a ativação é condicional e parcial.
func TestActivateWithPasswordMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	u := &identity.User{ID: "stu_1", Username: "ana.5a", Name: "Ana", Role: lessonplan.RoleStudent, TenantID: tenant, Status: identity.StatusPending, CreatedAt: t0}
	_ = repo.InsertUser(ctx, u)
	fresh, _ := repo.FindUserByID(ctx, "stu_1")
	fresh.ClassIDs = []string{"cls_novo"}
	_ = repo.UpdateUser(ctx, fresh)
	if err := repo.ActivateWithPassword(ctx, "stu_1", "hash"); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.FindUserByID(ctx, "stu_1")
	if got.Status != identity.StatusActive || got.PasswordHash != "hash" || len(got.ClassIDs) != 1 {
		t.Fatalf("ativado = %+v", got)
	}
	got.Status = identity.StatusDisabled
	_ = repo.UpdateUser(ctx, got)
	if err := repo.ActivateWithPassword(ctx, "stu_1", "hash2"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("ativar desativado = %v", err)
	}
	if has, _ := repo.HasUsableInvite(ctx, "stu_1", t0); has {
		t.Fatal("sem convite")
	}
	_ = repo.InsertInvite(ctx, identity.Invite{TokenHash: "h", UserID: "stu_1", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(time.Hour)})
	if has, err := repo.HasUsableInvite(ctx, "stu_1", t0); err != nil || !has {
		t.Fatalf("convite válido = %v %v", has, err)
	}
	if has, _ := repo.HasUsableInvite(ctx, "stu_1", t0.Add(time.Hour)); has {
		t.Fatal("expirado contou como válido")
	}
}
