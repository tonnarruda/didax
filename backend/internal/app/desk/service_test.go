package desk

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/notice"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const (
	demoTenant  = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	otherTenant = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22"
	adminID     = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31"
	coordID     = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a32"
	directorID  = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	teacherID   = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34"
	studentUID  = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a36"
	otherProfID = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35"
)

func setup(t *testing.T) (*Service, *memory.Store, *campus.Service) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	_ = store.InsertSchool(ctx, school.School{ID: demoTenant, Slug: "demo", Name: "Escola Demo", Status: school.StatusActive})
	_ = store.InsertSchool(ctx, school.School{ID: otherTenant, Slug: "outra", Name: "Outra Escola", Status: school.StatusActive})
	users := []identity.User{
		{ID: adminID, TenantID: demoTenant, Email: "admin@escola.didax", Name: "Administração", Role: identity.RoleAdmin, PasswordHash: hash, Status: identity.StatusActive},
		{ID: coordID, TenantID: demoTenant, Email: "celia@escola.didax", Name: "Coord. Célia", Role: identity.RoleCoordinator, PasswordHash: hash, Status: identity.StatusActive},
		{ID: directorID, TenantID: demoTenant, Email: "diretor@escola.didax", Name: "Direção", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive},
		{ID: teacherID, TenantID: demoTenant, Email: "ana@escola.didax", Name: "Prof. Ana", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: studentUID, TenantID: demoTenant, Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive},
		{ID: otherProfID, TenantID: otherTenant, Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, user := range users {
		if err := store.InsertUser(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	clock := sys.FixedClock{T: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}
	authSvc := auth.New(store, clock)
	campusSvc := campus.New(store, authSvc, clock)
	return New(store, campusSvc, clock), store, campusSvc
}

func actor(id string, role identity.Role) campus.Actor {
	return campus.Actor{TenantID: demoTenant, UserID: id, Role: role, Name: string(role)}
}

func TestTeacherHomeShowsCorrectAndPrepareQueues(t *testing.T) {
	svc, _, campusSvc := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	class, err := campusSvc.CreateClass(ctx, admin, "5º A", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if err := campusSvc.AssignTeacher(ctx, admin, class.ID, teacherID, "Língua Portuguesa"); err != nil {
		t.Fatal(err)
	}
	home, err := svc.Home(ctx, actor(teacherID, identity.RoleProfessor))
	if err != nil {
		t.Fatal(err)
	}
	if home.Role != "professor" {
		t.Fatalf("papel = %s", home.Role)
	}
	if home.ToCorrect == nil || home.ToPrepare == nil {
		t.Fatal("professor precisa das filas de correção e preparo")
	}
	if len(home.Classes) != 1 || home.Classes[0].Name != "5º A" {
		t.Fatalf("turmas do professor = %+v", home.Classes)
	}
	if home.Tip == nil || home.Tip.Text == "" {
		t.Fatal("professor vê a dica do dia")
	}
}

func TestCoordinatorAndDirectorHomes(t *testing.T) {
	svc, _, campusSvc := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	if _, err := campusSvc.CreateClass(ctx, admin, "5º A", "5º ano", 2026); err != nil {
		t.Fatal(err)
	}
	if _, err := campusSvc.CreateStudent(ctx, admin, student.Input{Name: "Lívia Dias"}); err != nil {
		t.Fatal(err)
	}
	coord, err := svc.Home(ctx, actor(coordID, identity.RoleCoordinator))
	if err != nil {
		t.Fatal(err)
	}
	if coord.Stats == nil || coord.Stats.Classes != 1 || coord.Stats.Students != 1 {
		t.Fatalf("coordenação = %+v", coord.Stats)
	}
	if coord.Tip == nil {
		t.Fatal("coordenação vê a dica do dia")
	}
	dir, err := svc.Home(ctx, actor(directorID, identity.RoleDirector))
	if err != nil {
		t.Fatal(err)
	}
	if dir.Stats == nil || dir.Stats.Classes != 1 {
		t.Fatalf("direção = %+v", dir.Stats)
	}
	if dir.Tip != nil {
		t.Fatal("direção não recebe dica do dia")
	}
}

func TestStudentHomeListsEnrolledClass(t *testing.T) {
	svc, store, campusSvc := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	class, err := campusSvc.CreateClass(ctx, admin, "5º A", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	st, err := campusSvc.CreateStudent(ctx, admin, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"})
	if err != nil {
		t.Fatal(err)
	}
	st.UserID = studentUID
	if err := store.UpdateStudent(ctx, st); err != nil {
		t.Fatal(err)
	}
	if _, err := campusSvc.Enroll(ctx, admin, class.ID, []string{st.ID}); err != nil {
		t.Fatal(err)
	}
	home, err := svc.Home(ctx, actor(studentUID, identity.RoleStudent))
	if err != nil {
		t.Fatal(err)
	}
	if len(home.Classes) != 1 {
		t.Fatalf("turmas do aluno = %+v", home.Classes)
	}
	if home.Today == nil {
		t.Fatal("aluno precisa da lista do que fazer")
	}
}

func TestNotificationsStayOnTheOwnerAndTenant(t *testing.T) {
	svc, store, _ := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	item, err := notice.New(sys.NewID(), demoTenant, teacherID, "welcome", notice.KindInfo, "Bem-vindo", "A escola já está no Didax.", "primeiro acesso", "/", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertNotice(ctx, *item); err != nil {
		t.Fatal(err)
	}
	listed, err := svc.ListNotices(ctx, actor(teacherID, identity.RoleProfessor))
	if err != nil || !hasNotice(listed, item.ID) {
		t.Fatalf("lista = %+v %v", listed, err)
	}
	other, err := svc.ListNotices(ctx, actor(coordID, identity.RoleCoordinator))
	if err != nil || hasNotice(other, item.ID) {
		t.Fatalf("aviso de outra pessoa = %+v %v", other, err)
	}
	if err := svc.MarkNoticeRead(ctx, actor(coordID, identity.RoleCoordinator), item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("marcar aviso alheio = %v", err)
	}
	if err := svc.MarkNoticeRead(ctx, actor(teacherID, identity.RoleProfessor), item.ID); err != nil {
		t.Fatal(err)
	}
	listed, err = svc.ListNotices(ctx, actor(teacherID, identity.RoleProfessor))
	if err != nil || !noticeRead(listed, item.ID) {
		t.Fatalf("depois de ler = %+v %v", listed, err)
	}
	foreign := campus.Actor{TenantID: otherTenant, UserID: otherProfID, Role: identity.RoleProfessor, Name: "Bruno"}
	hidden, err := svc.ListNotices(ctx, foreign)
	if err != nil || hasNotice(hidden, item.ID) {
		t.Fatalf("outra escola = %+v %v", hidden, err)
	}
}

func hasNotice(items []notice.Notice, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func noticeRead(items []notice.Notice, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return item.Read
		}
	}
	return false
}

func TestSearchRespectsRoleAndTenant(t *testing.T) {
	svc, store, _ := setup(t)
	ctx := context.Background()
	if err := store.InsertSearchDoc(ctx, SearchDoc{ID: sys.NewID(), TenantID: demoTenant, Kind: "plan", Title: "Frações na pizza", Path: "/planos"}); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertSearchDoc(ctx, SearchDoc{ID: sys.NewID(), TenantID: otherTenant, Kind: "plan", Title: "Frações da outra escola", Path: "/planos"}); err != nil {
		t.Fatal(err)
	}
	hits, err := svc.Search(ctx, actor(teacherID, identity.RoleProfessor), "frações")
	if err != nil || len(hits) != 1 || hits[0].Title != "Frações na pizza" {
		t.Fatalf("busca professor = %+v %v", hits, err)
	}
	if _, err := svc.Search(ctx, actor(directorID, identity.RoleDirector), "frações"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor busca = %v", err)
	}
	if _, err := svc.Search(ctx, actor(studentUID, identity.RoleStudent), "frações"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("aluno busca = %v", err)
	}
	if _, err := svc.Tip(ctx, actor(directorID, identity.RoleDirector)); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor dica = %v", err)
	}
}
