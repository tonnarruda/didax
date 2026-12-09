package identity_test

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// SPEC-022 MD-15: sem o módulo Família, o responsável não entra (motivo
// próprio no login, refresh encerra a sessão); os outros papéis seguem.
func TestGuardianNeedsFamilyModule(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	for _, u := range []domainid.User{
		{ID: "usr_resp", Email: "resp@familia.com", Name: "Resp", Role: lessonplan.RoleGuardian, TenantID: "sch_a"},
		{ID: "usr_prof", Email: "prof@escola.com", Name: "Prof", Role: lessonplan.RoleProfessor, TenantID: "sch_a"},
	} {
		if err := f.svc.CreateUser(ctx, u, "senha-modulo-1"); err != nil {
			t.Fatal(err)
		}
	}
	setModules := func(mods []school.Module) {
		t.Helper()
		sc, _ := f.repo.FindSchool(ctx, "sch_a")
		sc.Modules = mods
		if err := f.repo.UpdateSchool(ctx, sc); err != nil {
			t.Fatal(err)
		}
	}

	setModules([]school.Module{school.ModuleFamilia})
	sess, err := f.svc.Login(ctx, identity.Credentials{Login: "resp@familia.com", Password: "senha-modulo-1"})
	if err != nil {
		t.Fatalf("responsável com Família = %v", err)
	}

	setModules([]school.Module{school.ModuleEngajamento})
	_, err = f.svc.Login(ctx, identity.Credentials{Login: "resp@familia.com", Password: "senha-modulo-1"})
	if reason, ok := identity.AccessDeniedReason(err); !ok || reason != identity.ReasonGuardianPortalOff {
		t.Fatalf("responsável sem Família = %v", err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "resp@familia.com", Password: "errada-123"}); !identity.IsUnauthorized(err) {
		t.Fatalf("senha errada revelou o motivo: %v", err)
	}
	if _, err := f.svc.Refresh(ctx, sess.RefreshToken); !identity.IsUnauthorized(err) {
		t.Fatalf("refresh do responsável sem Família = %v", err)
	}
	if _, err := f.svc.Login(ctx, identity.Credentials{Login: "prof@escola.com", Password: "senha-modulo-1"}); err != nil {
		t.Fatalf("professor sem Família = %v", err)
	}
}
