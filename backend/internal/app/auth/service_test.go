package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*auth.Service, *memory.Store) {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := store.InsertSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive,
		Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertSchool(ctx, school.School{
		ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, identity.User{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva",
		Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, identity.User{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Email: "bruno@outra.didax", Name: "Prof. Bruno",
		Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertOperator(ctx, identity.Operator{
		ID: "e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "nina@didax", Name: "Nina", PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	return auth.New(store, sys.RealClock{}), store
}

func TestLoginSchool(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()

	sess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if sess.TenantID != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" || sess.Role != identity.RoleProfessor {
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
	if sess.Kind != auth.KindAdmin || sess.TenantID != "" {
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

	selected, err := svc.SelectSchool(ctx, admin.Token, "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11")
	if err != nil {
		t.Fatal(err)
	}
	if selected.TenantID != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" {
		t.Fatalf("escola escolhida = %q", selected.TenantID)
	}
	tenantID, err := svc.RequireTenant(ctx, selected.Token)
	if err != nil {
		t.Fatal(err)
	}
	if tenantID != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" {
		t.Fatalf("tenant = %q", tenantID)
	}

	schoolSess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SelectSchool(ctx, schoolSess.Token, "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22"); err == nil {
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

func TestLoginAllSchoolRoles(t *testing.T) {
	svc, store := setup(t)
	ctx := context.Background()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	roles := []struct {
		id    string
		email string
		role  identity.Role
	}{
		{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31", "celia@escola.didax", identity.RoleCoordinator},
		{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a32", "diretor@escola.didax", identity.RoleDirector},
		{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33", "admin@escola.didax", identity.RoleAdmin},
		{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34", "aluno@escola.didax", identity.RoleStudent},
		{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35", "responsavel@escola.didax", identity.RoleGuardian},
	}
	for _, item := range roles {
		if err := store.InsertUser(ctx, identity.User{
			ID: item.id, TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: item.email,
			Name: item.email, Role: item.role, PasswordHash: hash, Status: identity.StatusActive,
		}); err != nil {
			t.Fatal(err)
		}
		sess, err := svc.Login(ctx, "demo.localhost:5173", item.email, "Didax!demo")
		if err != nil {
			t.Fatalf("%s: %v", item.email, err)
		}
		if sess.Role != item.role {
			t.Fatalf("%s papel = %s", item.email, sess.Role)
		}
	}
}

func TestLoginByUsername(t *testing.T) {
	svc, store := setup(t)
	ctx := context.Background()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, identity.User{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		Username: "ana.souza.5a", Name: "Ana Souza", Role: identity.RoleStudent,
		PasswordHash: hash, Status: identity.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	sess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "Ana.Souza.5A", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if sess.UserID != "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41" {
		t.Fatalf("sessão = %+v", sess)
	}
}

func TestSuspendedSchoolAndDisabledAccount(t *testing.T) {
	svc, store := setup(t)
	ctx := context.Background()

	if err := store.UpdateSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo",
		Status: school.StatusSuspended, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "errada"); !errors.Is(err, auth.ErrUnauthenticated) {
		t.Fatalf("senha errada com escola suspensa = %v", err)
	}
	if _, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo"); !errors.Is(err, auth.ErrSchoolSuspended) {
		t.Fatalf("escola suspensa = %v", err)
	}

	if err := store.UpdateSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo",
		Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	user, err := store.FindUserByID(ctx, "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11")
	if err != nil {
		t.Fatal(err)
	}
	user.Status = identity.StatusDisabled
	if err := store.UpdateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo"); !errors.Is(err, auth.ErrAccountDisabled) {
		t.Fatalf("conta desativada = %v", err)
	}
}

func TestSessionDropsWhenSchoolSuspends(t *testing.T) {
	svc, store := setup(t)
	ctx := context.Background()

	sess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo",
		Status: school.StatusSuspended, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Me(ctx, sess.Token, "demo.localhost:5173"); !errors.Is(err, auth.ErrSchoolSuspended) {
		t.Fatalf("me com escola suspensa = %v", err)
	}

	if err := store.UpdateSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo",
		Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	refreshSess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "ana@escola.didax", "Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo",
		Status: school.StatusSuspended, Modules: []school.Module{school.ModuleGestao, school.ModuleFluencia},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(ctx, refreshSess.Token, "demo.localhost:5173"); !errors.Is(err, auth.ErrSchoolSuspended) {
		t.Fatalf("refresh com escola suspensa = %v", err)
	}
}

func TestInviteInspectAndAccept(t *testing.T) {
	store := memory.New()
	clock := sys.FixedClock{T: time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)}
	svc := auth.New(store, clock)
	ctx := context.Background()
	if err := store.InsertSchool(ctx, school.School{
		ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertSchool(ctx, school.School{
		ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertUser(ctx, identity.User{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a51", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		Email: "nova@escola.didax", Name: "Nova Pessoa", Role: identity.RoleProfessor, Status: identity.StatusPending,
	}); err != nil {
		t.Fatal(err)
	}

	issued, err := svc.IssueInvite(ctx, "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a51")
	if err != nil {
		t.Fatal(err)
	}
	if issued.Token == "" {
		t.Fatal("token cru ausente")
	}

	preview, err := svc.InspectInvite(ctx, "demo.localhost:5173", issued.Token)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Name != "Nova Pessoa" || preview.Login != "nova@escola.didax" || preview.SchoolName != "Escola Demo" {
		t.Fatalf("preview = %+v", preview)
	}
	if _, err := svc.InspectInvite(ctx, "outra.localhost:5173", issued.Token); !errors.Is(err, auth.ErrInvalidInvite) {
		t.Fatalf("convite no host errado = %v", err)
	}
	if err := svc.AcceptInvite(ctx, "demo.localhost:5173", issued.Token, "curta"); err == nil {
		t.Fatal("senha curta não pode aceitar")
	}
	if err := svc.AcceptInvite(ctx, "demo.localhost:5173", issued.Token, "senha-nova-1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptInvite(ctx, "demo.localhost:5173", issued.Token, "outra-senha-1"); !errors.Is(err, auth.ErrInvalidInvite) {
		t.Fatalf("reuso = %v", err)
	}
	sess, err := svc.LoginSchool(ctx, "demo.localhost:5173", "nova@escola.didax", "senha-nova-1")
	if err != nil {
		t.Fatal(err)
	}
	if sess.Role != identity.RoleProfessor {
		t.Fatalf("papel = %s", sess.Role)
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
