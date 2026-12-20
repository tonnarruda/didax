package plans

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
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

func setup(t *testing.T) *Service {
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
	catalog := bncc.New([]bncc.Skill{{Code: "EF05MA03", Description: "Identificar frações", ComponentName: "Matemática", YearsLabel: "5º ano"}})
	return New(store, campus.New(store, auth.New(store, clock), clock), catalog, ai.Fake{}, clock)
}

func actor(id string, role identity.Role) campus.Actor {
	return campus.Actor{TenantID: demoTenant, UserID: id, Role: role, Name: string(role)}
}

func TestCreateListAndDirectorCannotWrite(t *testing.T) {
	svc := setup(t)
	ctx := context.Background()
	plan, err := svc.Create(ctx, actor(teacherID, identity.RoleProfessor), lessonplan.Info{Title: "Frações na pizza", Subject: "Matemática", Grade: "5º ano"}, lessonplan.Content{})
	if err != nil {
		t.Fatal(err)
	}
	listed, err := svc.List(ctx, actor(teacherID, identity.RoleProfessor), Query{Text: "frações"})
	if err != nil || len(listed) != 1 {
		t.Fatalf("lista = %+v %v", listed, err)
	}
	if _, err := svc.Create(ctx, actor(directorID, identity.RoleDirector), lessonplan.Info{Title: "Não pode"}, lessonplan.Content{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor criar = %v", err)
	}
	if _, err := svc.Get(ctx, actor(directorID, identity.RoleDirector), plan.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("diretor não vê rascunho = %v", err)
	}
	if _, err := svc.List(ctx, actor(studentUID, identity.RoleStudent), Query{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("aluno lista = %v", err)
	}
}

func TestReviewShareVersionLessonAndIsolation(t *testing.T) {
	svc := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	coord := actor(coordID, identity.RoleCoordinator)
	plan, err := svc.Create(ctx, teacher, lessonplan.Info{Title: "Frações"}, lessonplan.Content{Objectives: []string{"Identificar meios"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Update(ctx, teacher, plan.ID, lessonplan.Info{Title: "Frações na pizza"}, plan.Content); err != nil {
		t.Fatal(err)
	}
	versions, err := svc.Versions(ctx, teacher, plan.ID)
	if err != nil || len(versions) < 2 {
		t.Fatalf("versões = %+v %v", versions, err)
	}
	if err := svc.Submit(ctx, teacher, plan.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Approve(ctx, coord, plan.ID, "ok"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Favorite(ctx, teacher, plan.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := svc.ShareSchool(ctx, teacher, plan.ID, true); err != nil {
		t.Fatal(err)
	}
	lesson, err := svc.Schedule(ctx, teacher, plan.ID, "class-1", "2026-03-03")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordLesson(ctx, teacher, plan.ID, lesson.ID, "turma participou"); err != nil {
		t.Fatal(err)
	}
	foreign := campus.Actor{TenantID: otherTenant, UserID: otherProfID, Role: identity.RoleProfessor, Name: "Bruno"}
	if _, err := svc.Get(ctx, foreign, plan.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
}

func TestWizardBNCCExportAndOnboarding(t *testing.T) {
	svc := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	ob, err := svc.Onboarding(ctx, teacher)
	if err != nil || !ob.FirstAccess {
		t.Fatalf("onboarding = %+v %v", ob, err)
	}
	skills, err := svc.SearchBNCC(ctx, teacher, "EF05MA03", "Matemática", "5º ano")
	if err != nil || len(skills) == 0 {
		t.Fatalf("bncc = %+v %v", skills, err)
	}
	questions, err := svc.Clarify(ctx, teacher, WizardInput{Subject: "Matemática", Grade: "5º ano", Theme: "Frações"})
	if err != nil || len(questions) == 0 {
		t.Fatalf("clarify = %+v %v", questions, err)
	}
	plan, err := svc.Generate(ctx, teacher, WizardInput{Subject: "Matemática", Grade: "5º ano", Theme: "Frações"})
	if err != nil || plan.Origin != lessonplan.OriginAI {
		t.Fatalf("gerar = %+v %v", plan, err)
	}
	if err := svc.Submit(ctx, teacher, plan.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Approve(ctx, actor(coordID, identity.RoleCoordinator), plan.ID, "ok"); err != nil {
		t.Fatal(err)
	}
	exported, err := svc.Export(ctx, actor(directorID, identity.RoleDirector), plan.ID, "markdown")
	if err != nil || exported == "" {
		t.Fatalf("exportar = %q %v", exported, err)
	}
	if _, err := svc.ApplyAI(ctx, teacher, plan.ID, "simplify"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Complete(ctx, teacher, plan.ID); err != nil {
		t.Fatal(err)
	}
	adapted, err := svc.Adapt(ctx, teacher, plan.ID, "tdah")
	if err != nil || adapted.ID == plan.ID {
		t.Fatalf("adaptação = %+v %v", adapted, err)
	}
	seq, err := svc.Sequence(ctx, teacher, plan.ID, 2)
	if err != nil || len(seq) != 2 {
		t.Fatalf("sequência = %+v %v", seq, err)
	}
}
