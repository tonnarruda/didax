package questions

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
	"github.com/tonnarruda/didax/backend/internal/domain/question"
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

func TestCreateListEditDeleteAndPermissions(t *testing.T) {
	svc := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	item, err := svc.Create(ctx, teacher, question.Input{
		Prompt: "Quanto é 1/2 de 8?", Type: question.TypeMCQ, Difficulty: question.DifficultyEasy,
		Choices: []string{"2", "4", "8"}, Answer: "4", Subject: "Matemática", Grade: "5º ano",
		SkillCodes: []string{"EF05MA03"},
	})
	if err != nil {
		t.Fatal(err)
	}
	listed, err := svc.List(ctx, teacher, Query{Text: "1/2"})
	if err != nil || len(listed) != 1 {
		t.Fatalf("lista = %+v %v", listed, err)
	}
	prompt := "Quanto é metade de 8?"
	updated, err := svc.Update(ctx, teacher, item.ID, question.Patch{Prompt: &prompt})
	if err != nil || updated.Prompt != prompt {
		t.Fatalf("editar = %+v %v", updated, err)
	}
	if _, err := svc.Create(ctx, actor(directorID, identity.RoleDirector), question.Input{
		Prompt: "Não", Type: question.TypeOpen, Difficulty: question.DifficultyEasy,
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor criar = %v", err)
	}
	if _, err := svc.List(ctx, actor(studentUID, identity.RoleStudent), Query{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("aluno lista = %v", err)
	}
	if err := svc.Delete(ctx, teacher, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, teacher, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("depois de apagar = %v", err)
	}
}

func TestGenerateBNCCAndIsolation(t *testing.T) {
	svc := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	items, err := svc.Generate(ctx, teacher, GenerateInput{
		Subject: "Matemática", Grade: "5º ano", Theme: "Frações", Count: 2, Type: question.TypeMCQ,
		SkillCodes: []string{"EF05MA03"},
	})
	if err != nil || len(items) != 2 {
		t.Fatalf("gerar = %+v %v", items, err)
	}
	if len(items[0].SkillCodes) == 0 || items[0].SkillCodes[0] != "EF05MA03" {
		t.Fatalf("bncc = %+v", items[0])
	}
	coordList, err := svc.List(ctx, actor(coordID, identity.RoleCoordinator), Query{})
	if err != nil || len(coordList) < 2 {
		t.Fatalf("coordenação lista = %+v %v", coordList, err)
	}
	foreign := campus.Actor{TenantID: otherTenant, UserID: otherProfID, Role: identity.RoleProfessor, Name: "Bruno"}
	if _, err := svc.Get(ctx, foreign, items[0].ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
	if _, err := svc.Generate(ctx, actor(directorID, identity.RoleDirector), GenerateInput{
		Subject: "Matemática", Grade: "5º ano", Theme: "Frações", Count: 1,
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor gerar = %v", err)
	}
}
