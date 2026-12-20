package campus

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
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
	otherProfID = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35"
)

func setup(t *testing.T) (*Service, *memory.Store) {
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
		{ID: otherProfID, TenantID: otherTenant, Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, user := range users {
		if err := store.InsertUser(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	clock := sys.FixedClock{T: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}
	return New(store, auth.New(store, clock), clock), store
}

func actor(id string, role identity.Role) Actor {
	return Actor{TenantID: demoTenant, UserID: id, Role: role, Name: string(role)}
}

func TestDirectorCannotCreateClassOrStudent(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()
	if _, err := svc.CreateClass(ctx, actor(directorID, identity.RoleDirector), "5º A", "5º ano", 2026); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor criar turma = %v", err)
	}
	if _, err := svc.CreateStudent(ctx, actor(directorID, identity.RoleDirector), student.Input{Name: "Ana Souza"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor cadastrar aluno = %v", err)
	}
}

func TestClassStudentInviteAttendanceGradebookObservation(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	teacher := actor(teacherID, identity.RoleProfessor)
	coord := actor(coordID, identity.RoleCoordinator)

	class, err := svc.CreateClass(ctx, admin, "5º A", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.AssignTeacher(ctx, admin, class.ID, teacherID, "Língua Portuguesa"); err != nil {
		t.Fatal(err)
	}
	st, err := svc.CreateStudent(ctx, admin, student.Input{Name: "Lívia Dias", Email: "livia@escola.didax"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Enroll(ctx, admin, class.ID, []string{st.ID}); err != nil {
		t.Fatal(err)
	}
	invite, err := svc.InviteStudent(ctx, admin, st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if invite.Token == "" || invite.Login == "" {
		t.Fatal("convite do aluno precisa de login e token")
	}
	if err := svc.SaveAttendance(ctx, teacher, class.ID, "Língua Portuguesa", "2026-03-02", []AttendanceMark{{StudentID: st.ID, Present: true}}); err != nil {
		t.Fatal(err)
	}
	book, err := svc.Gradebook(ctx, teacher, class.ID, "2026-1", "Língua Portuguesa")
	if err != nil {
		t.Fatal(err)
	}
	if book.Status != "open" {
		t.Fatalf("diário = %s", book.Status)
	}
	if err := svc.CloseGradebook(ctx, teacher, class.ID, "2026-1", "Língua Portuguesa"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ReopenGradebook(ctx, coord, class.ID, "2026-1", "Língua Portuguesa", "lançamento atrasado da prova"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AddObservation(ctx, teacher, class.ID, st.ID, "Leu com fluência."); err != nil {
		t.Fatal(err)
	}
	listed, err := svc.ListClasses(ctx, actor(directorID, identity.RoleDirector), false, 2026)
	if err != nil || len(listed) != 1 {
		t.Fatalf("diretor lista turmas: %v %d", err, len(listed))
	}
}

func TestCoordinatorScopeHidesOtherClass(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	first, err := svc.CreateClass(ctx, admin, "5º A", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateClass(ctx, admin, "5º B", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SetCoordinatorClasses(ctx, admin, coordID, []string{first.ID}); err != nil {
		t.Fatal(err)
	}
	listed, err := svc.ListClasses(ctx, actor(coordID, identity.RoleCoordinator), false, 2026)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != first.ID {
		t.Fatalf("recorte = %+v", listed)
	}
	if _, err := svc.GetClass(ctx, actor(coordID, identity.RoleCoordinator), second.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("turma fora do recorte = %v", err)
	}
}

func TestOtherSchoolClassIsHidden(t *testing.T) {
	svc, store := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	foreign, err := classroom.New(sys.NewID(), otherTenant, "9º A", "9º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.InsertClass(ctx, *foreign); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetClass(ctx, actor(adminID, identity.RoleAdmin), foreign.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("turma de outra escola = %v", err)
	}
}

func TestTeacherInviteAndRollover(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	invite, err := svc.InviteTeacher(ctx, admin, "Novo Professor", "novo.prof@escola.didax")
	if err != nil {
		t.Fatal(err)
	}
	if invite.Token == "" {
		t.Fatal("convite do professor sem token")
	}
	reissued, err := svc.ReissueTeacherInvite(ctx, admin, invite.UserID)
	if err != nil || reissued.Token == "" || reissued.Token == invite.Token {
		t.Fatalf("reenvio = %+v %v", reissued, err)
	}
	class, err := svc.CreateClass(ctx, admin, "5º A", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := svc.RolloverPreview(ctx, admin, 2026)
	if err != nil || len(preview.Classes) != 1 {
		t.Fatalf("prévia = %+v %v", preview, err)
	}
	if err := svc.RunRollover(ctx, admin, 2026, []RolloverClass{{ClassID: class.ID, Name: "6º A", Grade: "6º ano"}}, true, true, true); err != nil {
		t.Fatal(err)
	}
	next, err := svc.ListClasses(ctx, admin, false, 2027)
	if err != nil || len(next) != 1 || next[0].Name != "6º A" {
		t.Fatalf("ano seguinte = %+v %v", next, err)
	}
}

func TestTermSaveAndSupportAdminCanWrite(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	term, err := svc.GetTerm(ctx, admin, 2026)
	if err != nil || len(term.Periods) != 4 {
		t.Fatalf("período padrão = %+v %v", term, err)
	}
	term.MinGrade = 7
	if err := svc.SaveTerm(ctx, admin, term); err != nil {
		t.Fatal(err)
	}
	support := Actor{TenantID: demoTenant, UserID: "nina", Role: identity.RoleAdmin, Name: "Nina", Support: true}
	if _, err := svc.CreateClass(ctx, support, "4º A", "4º ano", 2026); err != nil {
		t.Fatalf("suporte altera dado da escola: %v", err)
	}
}

func TestClassEditCloseAndStudentTransfer(t *testing.T) {
	svc, _ := setup(t)
	ctx := context.Background()
	admin := actor(adminID, identity.RoleAdmin)
	director := actor(directorID, identity.RoleDirector)

	first, err := svc.CreateClass(ctx, admin, "5º A", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateClass(ctx, admin, "5º B", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := svc.UpdateClass(ctx, admin, first.ID, "5º A manhã", "5º ano")
	if err != nil || updated.Name != "5º A manhã" {
		t.Fatalf("editar turma = %+v %v", updated, err)
	}
	ended, err := svc.SetClassStatus(ctx, admin, second.ID, classroom.StatusEnded)
	if err != nil || ended.Status != classroom.StatusEnded {
		t.Fatalf("encerrar turma = %+v %v", ended, err)
	}
	if _, err := svc.UpdateClass(ctx, director, first.ID, "X", "5º ano"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor editar turma = %v", err)
	}

	st, err := svc.CreateStudent(ctx, admin, student.Input{Name: "Lívia Dias", Email: "livia.transfer@escola.didax"})
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := svc.UpdateStudent(ctx, admin, st.ID, student.Input{Name: "Lívia Souza"}, "")
	if err != nil || renamed.Name != "Lívia Souza" {
		t.Fatalf("ficha = %+v %v", renamed, err)
	}
	enrolled, err := svc.Enroll(ctx, admin, first.ID, []string{st.ID})
	if err != nil || len(enrolled) != 1 {
		t.Fatalf("matrícula = %+v %v", enrolled, err)
	}
	if _, err := svc.Transfer(ctx, admin, enrolled[0].ID, second.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("transferir para turma encerrada = %v", err)
	}
	open, err := svc.CreateClass(ctx, admin, "5º C", "5º ano", 2026)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := svc.Transfer(ctx, admin, enrolled[0].ID, open.ID)
	if err != nil || moved.ClassID != open.ID {
		t.Fatalf("transferência = %+v %v", moved, err)
	}
	if _, err := svc.Transfer(ctx, director, moved.ID, first.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor transferir = %v", err)
	}
	closed, err := svc.UpdateStudent(ctx, admin, st.ID, student.Input{Name: "Lívia Souza"}, student.StatusInactive)
	if err != nil || closed.Status != student.StatusInactive {
		t.Fatalf("encerrar aluno = %+v %v", closed, err)
	}

	invites, err := svc.InviteClassStudents(ctx, admin, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(invites) != 0 {
		t.Fatalf("turma de origem sem aluno ativo = %+v", invites)
	}
	classInvites, err := svc.InviteClassStudents(ctx, admin, open.ID)
	if err != nil || len(classInvites) != 1 || classInvites[0].Token == "" {
		t.Fatalf("convite da turma = %+v %v", classInvites, err)
	}
}
