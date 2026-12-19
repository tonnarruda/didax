package auth

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*Service, *memory.Store) {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.InsertSchool(ctx, school.School{
		ID: "sch_demo", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive,
		Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertSchool(ctx, school.School{
		ID: "sch_outra", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, identity.User{
		ID: "usr_ana", TenantID: "sch_demo", Email: "ana@escola.didax", Name: "Prof. Ana Silva",
		Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, identity.User{
		ID: "usr_bruno", TenantID: "sch_outra", Email: "bruno@outra.didax", Name: "Prof. Bruno",
		Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertOperator(ctx, identity.Operator{
		ID: "op_nina", Email: "nina@didax", Name: "Nina", PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	return New(store, sys.RealClock{}), store
}

func TestLoginSchool(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()

	sess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if sess.TenantID != "sch_demo" || sess.Role != identity.RoleProfessor {
		t.Fatalf("sessão = %+v", sess)
	}

	if _, err := svc.LoginSchool(ctx, "demo.localhost:5173", "bruno@outra.didax", "Didax!demo"); err == nil {
		t.Fatal("usuário de outra escola não entra neste host")
	}
	if _, err := svc.LoginSchool(ctx, "admin.localhost:5173", "ana@escola.didax", "Didax!demo"); err == nil {
		t.Fatal("login da escola no host admin deve falhar")
	}
	if _, err := svc.LoginSchool(ctx, "localhost:5173", "ana@escola.didax", "Didax!demo"); err == nil {
		t.Fatal("host desconhecido não abre login")
	}
}

func TestLoginAdmin(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()

	sess, err := svc.LoginAdmin(ctx, "admin.localhost:5173", "nina@didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if sess.Kind != KindAdmin || sess.TenantID != "" {
		t.Fatalf("admin começa sem escola: %+v", sess)
	}

	if _, err := svc.LoginAdmin(ctx, "demo.localhost:5173", "nina@didax", "Didax!demo"); err == nil {
		t.Fatal("operador não entra no host da escola")
	}
	if _, err := svc.LoginAdmin(ctx, "admin.localhost:5173", "ana@escola.didax", "Didax!demo"); err == nil {
		t.Fatal("usuário da escola não entra no admin")
	}
}

func TestSelectSchoolAndMe(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()

	admin, err := svc.LoginAdmin(ctx, "admin.localhost:5173", "nina@didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RequireTenant(ctx, admin.Token); err == nil {
		t.Fatal("admin sem escola escolhida não tem tenant")
	}

	selected, err := svc.SelectSchool(ctx, admin.Token, "sch_demo")
	if err != nil {
		t.Fatal(err)
	}
	if selected.TenantID != "sch_demo" {
		t.Fatalf("escola escolhida = %q", selected.TenantID)
	}
	tenantID, err := svc.RequireTenant(ctx, selected.Token)
	if err != nil {
		t.Fatal(err)
	}
	if tenantID != "sch_demo" {
		t.Fatalf("tenant = %q", tenantID)
	}

	schoolSess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SelectSchool(ctx, schoolSess.Token, "sch_outra"); err == nil {
		t.Fatal("sessão da escola não escolhe outro tenant")
	}

	me, err := svc.Me(ctx, schoolSess.Token, "demo.localhost:5173")
	if err != nil {
		t.Fatal(err)
	}
	if me.User == nil || me.User.Email != "ana@escola.didax" {
		t.Fatalf("me = %+v", me)
	}
	if _, err := svc.Me(ctx, schoolSess.Token, "outra.localhost:5173"); err == nil {
		t.Fatal("cookie da escola A não vale no host da escola B")
	}
	if _, err := svc.Me(ctx, schoolSess.Token, "admin.localhost:5173"); err == nil {
		t.Fatal("token de escola é recusado no host admin")
	}
}

func TestLogout(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()

	sess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(ctx, sess.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Me(ctx, sess.Token, "demo.localhost:5173"); err == nil {
		t.Fatal("sessão encerrada")
	}
}
