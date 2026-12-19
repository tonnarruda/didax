package memrepo_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var day = time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)

// US-01: e-mail e usuário únicos quando presentes; ausência não colide.
func TestUserDirectoryUsernameAndOptionalEmail(t *testing.T) {
	r := memrepo.New()
	ctx := context.Background()
	a := &identity.User{ID: "stu_1", Username: "ana.5a", Name: "Ana", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	b := &identity.User{ID: "stu_2", Username: "bia.5a", Name: "Bia", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	if err := r.InsertUser(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := r.InsertUser(ctx, b); err != nil {
		t.Fatalf("dois usuários sem e-mail colidiram: %v", err)
	}
	dup := &identity.User{ID: "stu_3", Username: "ANA.5A", Name: "Outra", Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	if err := r.InsertUser(ctx, dup); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("usuário duplicado = %v", err)
	}
	got, err := r.FindUserByUsername(ctx, " Ana.5A ")
	if err != nil || got.ID != "stu_1" {
		t.Fatalf("FindUserByUsername = %+v %v", got, err)
	}
	if _, err := r.FindUserByEmail(ctx, ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("e-mail vazio não pode achar ninguém: %v", err)
	}
	if _, err := r.FindUserByUsername(ctx, ""); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("usuário vazio não pode achar ninguém: %v", err)
	}

	// Troca de usuário reindexa: o antigo some, o novo acha.
	a.Username = "ana.souza"
	a.Email = "ana@familia.com"
	if err := r.UpdateUser(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := r.FindUserByUsername(ctx, "ana.5a"); err == nil {
		t.Fatal("usuário antigo continua indexado")
	}
	if u, err := r.FindUserByEmail(ctx, "ana@familia.com"); err != nil || u.ID != "stu_1" {
		t.Fatalf("e-mail novo = %+v %v", u, err)
	}
	// Atualizar para um login de outra pessoa é conflito.
	b.Username = "ana.souza"
	if err := r.UpdateUser(ctx, b); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("update para login alheio = %v", err)
	}

	other := &identity.User{ID: "usr_x", Email: "x@b.com", Name: "X", Role: lessonplan.RoleProfessor, TenantID: "sch_b"}
	_ = r.InsertUser(ctx, other)
	list, _ := r.ListUsersByTenant(ctx, "sch_a")
	if len(list) != 2 || list[0].ID != "stu_1" || list[1].ID != "stu_2" {
		t.Fatalf("ListUsersByTenant = %+v", list)
	}
}

// IV-03, IV-04.
func TestInviteStore(t *testing.T) {
	r := memrepo.New()
	ctx := context.Background()
	inv := identity.Invite{TokenHash: "h1", UserID: "stu_1", TenantID: "sch_a", CreatedAt: day, ExpiresAt: day.Add(time.Hour)}
	if err := r.InsertInvite(ctx, inv); err != nil {
		t.Fatal(err)
	}
	if err := r.InsertInvite(ctx, inv); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("hash duplicado = %v", err)
	}
	if err := r.ConsumeInvite(ctx, "h1", day.Add(time.Hour)); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("consumo expirado = %v", err)
	}
	if err := r.ConsumeInvite(ctx, "h1", day); err != nil {
		t.Fatal(err)
	}
	if err := r.ConsumeInvite(ctx, "h1", day); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("segundo consumo = %v", err)
	}
	got, _ := r.FindInvite(ctx, "h1")
	if got.UsedAt == nil {
		t.Fatal("UsedAt não gravado")
	}

	_ = r.InsertInvite(ctx, identity.Invite{TokenHash: "h2", UserID: "stu_1", ExpiresAt: day.Add(time.Hour)})
	_ = r.InsertInvite(ctx, identity.Invite{TokenHash: "h3", UserID: "stu_2", ExpiresAt: day.Add(time.Hour)})
	if err := r.RevokeUserInvites(ctx, "stu_1", day); err != nil {
		t.Fatal(err)
	}
	h1, _ := r.FindInvite(ctx, "h1")
	h2, _ := r.FindInvite(ctx, "h2")
	h3, _ := r.FindInvite(ctx, "h3")
	if h1.RevokedAt != nil {
		t.Error("convite já usado não deve ser marcado revogado")
	}
	if h2.RevokedAt == nil || h3.RevokedAt != nil {
		t.Errorf("revogação: h2=%v h3=%v", h2.RevokedAt, h3.RevokedAt)
	}
	if _, err := r.FindInvite(ctx, "nao"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("FindInvite inexistente = %v", err)
	}
}

// SC-01, SC-02.
func TestSchoolRepository(t *testing.T) {
	r := memrepo.New()
	ctx := context.Background()
	b, _ := school.New("sch_b", "B", day)
	a, _ := school.New("sch_a", "A", day)
	for _, s := range []*school.School{b, a} {
		if err := r.InsertSchool(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.InsertSchool(ctx, a); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("duplicada = %v", err)
	}
	_ = a.SetStatus(school.StatusSuspended, day)
	if err := r.UpdateSchool(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, _ := r.FindSchool(ctx, "sch_a")
	if got.Active() {
		t.Fatal("suspensão não gravada")
	}
	got.Name = "mutado"
	again, _ := r.FindSchool(ctx, "sch_a")
	if again.Name != "A" {
		t.Fatal("FindSchool devolveu referência interna")
	}
	list, _ := r.ListSchools(ctx)
	if len(list) != 2 || list[0].ID != "sch_a" {
		t.Fatalf("ListSchools = %+v", list)
	}
	ghost, _ := school.New("sch_x", "X", day)
	if err := r.UpdateSchool(ctx, ghost); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("update inexistente = %v", err)
	}
	if _, err := r.FindSchool(ctx, "sch_x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("find inexistente = %v", err)
	}
}

// Regressão (auditoria #6, IV-07): ativação não sobrescreve outros campos e
// recusa desativado.
func TestActivateWithPasswordAndHasUsableInvite(t *testing.T) {
	r := memrepo.New()
	ctx := context.Background()
	u := &identity.User{ID: "stu_1", Username: "ana.5a", Name: "Ana", Role: lessonplan.RoleStudent, TenantID: "sch_a", Status: identity.StatusPending}
	_ = r.InsertUser(ctx, u)
	// Outra escrita muda as turmas depois da leitura do aceite.
	fresh, _ := r.FindUserByID(ctx, "stu_1")
	fresh.ClassIDs = []string{"cls_novo"}
	_ = r.UpdateUser(ctx, fresh)

	if err := r.ActivateWithPassword(ctx, "stu_1", "hash"); err != nil {
		t.Fatal(err)
	}
	got, _ := r.FindUserByID(ctx, "stu_1")
	if got.Status != identity.StatusActive || got.PasswordHash != "hash" || len(got.ClassIDs) != 1 {
		t.Fatalf("ativado = %+v", got)
	}
	got.Status = identity.StatusDisabled
	_ = r.UpdateUser(ctx, got)
	if err := r.ActivateWithPassword(ctx, "stu_1", "hash2"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("ativar desativado = %v", err)
	}
	if err := r.ActivateWithPassword(ctx, "nao", "h"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("inexistente = %v", err)
	}

	has, _ := r.HasUsableInvite(ctx, "stu_1", day)
	if has {
		t.Fatal("sem convite")
	}
	_ = r.InsertInvite(ctx, identity.Invite{TokenHash: "h", UserID: "stu_1", ExpiresAt: day.Add(time.Hour)})
	if has, _ := r.HasUsableInvite(ctx, "stu_1", day); !has {
		t.Fatal("convite válido não encontrado")
	}
	if has, _ := r.HasUsableInvite(ctx, "stu_1", day.Add(time.Hour)); has {
		t.Fatal("convite expirado contou como válido")
	}
}

// BO-15: último acesso, contador de IA e convites vencendo.
func TestUsageAndExpiringMemrepo(t *testing.T) {
	r := memrepo.New()
	ctx := context.Background()
	_ = r.InsertUser(ctx, &identity.User{ID: "u1", Email: "a@b.c", Name: "A", Role: lessonplan.RoleProfessor, TenantID: "sch_a"})
	if err := r.TouchLastLogin(ctx, "u1", day); err != nil {
		t.Fatal(err)
	}
	u, _ := r.FindUserByID(ctx, "u1")
	if u.LastLoginAt == nil || !u.LastLoginAt.Equal(day) {
		t.Fatalf("LastLoginAt = %v", u.LastLoginAt)
	}
	if err := r.TouchLastLogin(ctx, "nao", day); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("inexistente = %v", err)
	}

	call := func(tenant string, feature usage.Feature, at time.Time, ok bool) {
		_ = r.RecordAICall(ctx, ports.AICall{TenantID: tenant, Feature: feature, Model: "claude-sonnet-5", OK: ok, At: at})
	}
	for i := 0; i < 3; i++ {
		call("sch_a", usage.FeaturePlanGenerate, day, i != 0)
	}
	call("sch_a", usage.FeatureChat, day, true)
	call("sch_b", usage.FeaturePlanGenerate, day, true)
	call("sch_a", usage.FeaturePlanGenerate, day.AddDate(0, 0, -10), true)
	got, _ := r.AIUsageSince(ctx, "2026-11-01")
	if len(got) != 3 {
		t.Fatalf("AIUsageSince = %+v", got)
	}
	if g := got[0]; g.TenantID != "sch_a" || g.Feature != usage.FeatureChat || g.Count != 1 {
		t.Fatalf("chat de A = %+v", g)
	}
	if g := got[1]; g.Feature != usage.FeaturePlanGenerate || g.Count != 3 || g.Errors != 1 || g.Model != "claude-sonnet-5" {
		t.Fatalf("plano de A = %+v", g)
	}
	if g := got[2]; g.TenantID != "sch_b" || g.Count != 1 || g.Errors != 0 {
		t.Fatalf("plano de B = %+v", g)
	}

	used := day
	for _, inv := range []identity.Invite{
		{TokenHash: "vence", UserID: "u1", ExpiresAt: day.Add(24 * time.Hour)},
		{TokenHash: "longe", UserID: "u1", ExpiresAt: day.Add(10 * 24 * time.Hour)},
		{TokenHash: "usado", UserID: "u1", ExpiresAt: day.Add(time.Hour), UsedAt: &used},
		{TokenHash: "vencido", UserID: "u1", ExpiresAt: day.Add(-time.Hour)},
	} {
		_ = r.InsertInvite(ctx, inv)
	}
	exp, _ := r.ListUsableInvitesExpiring(ctx, day, day.Add(72*time.Hour))
	if len(exp) != 1 || exp[0].TokenHash != "vence" {
		t.Fatalf("expiring = %+v", exp)
	}
}
