package mongo_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-016 BO-01, BO-06.
func TestOperatorsAndAuditMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	o := &operator.Operator{ID: "opr_1", Email: "Ops@Didax.com.br", Name: "Ops", PasswordHash: "h", Status: operator.StatusActive, CreatedAt: t0}
	if err := repo.InsertOperator(ctx, o); err != nil {
		t.Fatal(err)
	}
	dup := &operator.Operator{ID: "opr_2", Email: "ops@didax.com.br", Name: "X", PasswordHash: "h", Status: operator.StatusActive, CreatedAt: t0}
	if err := repo.InsertOperator(ctx, dup); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("e-mail duplicado = %v", err)
	}
	got, err := repo.FindOperatorByEmail(ctx, " OPS@didax.com.br ")
	if err != nil || got.ID != "opr_1" || got.PasswordHash != "h" {
		t.Fatalf("por e-mail = %+v %v", got, err)
	}
	now := t0.Add(time.Hour)
	got.LastLoginAt = &now
	got.Status = operator.StatusDisabled
	if err := repo.UpdateOperator(ctx, got); err != nil {
		t.Fatal(err)
	}
	byID, _ := repo.FindOperatorByID(ctx, "opr_1")
	if byID.Active() || byID.LastLoginAt == nil {
		t.Fatalf("por ID = %+v", byID)
	}
	if _, err := repo.FindOperatorByEmail(ctx, ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("e-mail vazio = %v", err)
	}
	if err := repo.UpdateOperator(ctx, &operator.Operator{ID: "opr_x"}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("update inexistente = %v", err)
	}

	for i, school := range []string{tenant, other, tenant} {
		if err := repo.AppendAudit(ctx, operator.AuditEntry{
			ID: "aud_" + string(rune('a'+i)), At: t0.Add(time.Duration(i) * time.Minute),
			OperatorID: "opr_1", OperatorEmail: "ops@didax.com.br", Action: operator.ActionImport, SchoolID: school,
		}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := repo.ListAudit(ctx, ports.AuditFilter{})
	if err != nil || len(all) != 3 || all[0].ID != "aud_c" {
		t.Fatalf("auditoria = %+v %v", all, err)
	}
	mine, _ := repo.ListAudit(ctx, ports.AuditFilter{SchoolID: tenant, Limit: 1})
	if len(mine) != 1 || mine[0].ID != "aud_c" {
		t.Fatalf("filtro = %+v", mine)
	}
}

// BO-11: perfil da escola persistido e CNPJ único no Mongo.
func TestSchoolProfileMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	a, _ := school.New("sch_a", "A", t0)
	p := school.Profile{
		Name: "A", LegalName: "A Ltda", CNPJ: "11222333000181",
		Address: school.Address{CEP: "01310100", Street: "Av", Number: "1", Complement: "sala 2", District: "B", City: "SP", UF: "SP"},
		Contact: school.Contact{Name: "D", Email: "d@x.com", Phone: "11988887777"},
	}
	if err := a.ApplyProfile(p, t0); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertSchool(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindSchoolByCNPJ(ctx, "11222333000181")
	if err != nil || got.Address.Complement != "sala 2" || got.Contact.Phone != "11988887777" || got.LegalName != "A Ltda" {
		t.Fatalf("lida = %+v %v", got, err)
	}
	b, _ := school.New("sch_b", "B", t0)
	_ = b.ApplyProfile(p, t0)
	if err := repo.InsertSchool(ctx, b); lessonplan.CodeOf(err) != lessonplan.CodeConflict || !strings.Contains(err.Error(), "CNPJ") {
		t.Fatalf("CNPJ repetido = %v", err)
	}
	// Escolas sem CNPJ (legado) não colidem no índice parcial.
	for _, id := range []string{"sch_c", "sch_d"} {
		s, _ := school.New(id, id, t0)
		if err := repo.InsertSchool(ctx, s); err != nil {
			t.Fatalf("legado sem CNPJ %s: %v", id, err)
		}
	}
	c, _ := repo.FindSchool(ctx, "sch_c")
	c.CNPJ = "11222333000181"
	if err := repo.UpdateSchool(ctx, c); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("update para CNPJ alheio = %v", err)
	}
}

// BO-15 no Mongo: último acesso parcial, contador atômico e convites vencendo.
func TestUsageAndExpiringMongo(t *testing.T) {
	repo := setup(t)
	ctx := context.Background()
	_ = repo.InsertUser(ctx, &identity.User{ID: "u1", Email: "a@b.c", Name: "A", Role: lessonplan.RoleProfessor, TenantID: tenant, ClassIDs: []string{"c1"}, CreatedAt: t0})
	if err := repo.TouchLastLogin(ctx, "u1", t0); err != nil {
		t.Fatal(err)
	}
	u, _ := repo.FindUserByID(ctx, "u1")
	if u.LastLoginAt == nil || !u.LastLoginAt.Equal(t0) || len(u.ClassIDs) != 1 {
		t.Fatalf("depois do touch = %+v", u)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = repo.RecordAIUsage(ctx, tenant, t0) }()
	}
	wg.Wait()
	_ = repo.RecordAIUsage(ctx, other, t0)
	got, err := repo.AIUsageSince(ctx, "2026-05-20")
	if err != nil || len(got) != 2 {
		t.Fatalf("AIUsageSince = %+v %v", got, err)
	}
	for _, g := range got {
		if g.TenantID == tenant && g.Count != 20 {
			t.Fatalf("contador perdeu incrementos: %d", g.Count)
		}
	}
	used := t0
	_ = repo.InsertInvite(ctx, identity.Invite{TokenHash: "vence", UserID: "u1", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(24 * time.Hour)})
	_ = repo.InsertInvite(ctx, identity.Invite{TokenHash: "longe", UserID: "u1", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(240 * time.Hour)})
	_ = repo.InsertInvite(ctx, identity.Invite{TokenHash: "usado", UserID: "u1", TenantID: tenant, CreatedAt: t0, ExpiresAt: t0.Add(time.Hour), UsedAt: &used})
	exp, err := repo.ListUsableInvitesExpiring(ctx, t0, t0.Add(72*time.Hour))
	if err != nil || len(exp) != 1 || exp[0].TokenHash != "vence" {
		t.Fatalf("expiring = %+v %v", exp, err)
	}
}

// BACKLOG P0-8 no Mongo real: 10 aberturas simultâneas do Tuco, nenhuma falha,
// todas na mesma conversa.
func TestEnsureThreadConcurrentMongo(t *testing.T) {
	repo := setup(t)
	svc := aichat.New(repo, nil, nil, sys.NewClock(), sys.NewIDGen())
	actor := lessonplan.Actor{UserID: "usr_ana", Name: "Ana", Role: lessonplan.RoleProfessor, TenantID: tenant}
	var wg sync.WaitGroup
	ids := make(chan string, 10)
	errs := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			th, err := svc.EnsureThread(context.Background(), actor)
			if err != nil {
				errs <- err
				return
			}
			ids <- th.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Fatalf("abertura concorrente falhou: %v", err)
	}
	seen := map[string]bool{}
	for id := range ids {
		seen[id] = true
	}
	stored, err := repo.FindAIChatThread(context.Background(), tenant, "usr_ana")
	if err != nil {
		t.Fatal(err)
	}
	if !seen[stored.ID] {
		t.Fatalf("nenhuma abertura devolveu a conversa gravada %q: %v", stored.ID, seen)
	}
}
