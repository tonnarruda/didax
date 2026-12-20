package materials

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
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const (
	demoTenant  = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	otherTenant = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22"
	plainTenant = "c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	adminID     = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a31"
	coordID     = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a32"
	directorID  = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	teacherID   = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34"
	studentUID  = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a36"
	otherProfID = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35"
	plainProfID = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a37"
	classID     = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41"
	studentID   = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42"
)

type env struct {
	svc   *Service
	plans *plans.Service
}

func setup(t *testing.T) env {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	_ = store.InsertSchool(ctx, school.School{ID: demoTenant, Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: otherTenant, Slug: "outra", Name: "Outra Escola", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: plainTenant, Slug: "simples", Name: "Escola Simples", Status: school.StatusActive})
	users := []identity.User{
		{ID: adminID, TenantID: demoTenant, Email: "admin@escola.didax", Name: "Administração", Role: identity.RoleAdmin, PasswordHash: hash, Status: identity.StatusActive},
		{ID: coordID, TenantID: demoTenant, Email: "celia@escola.didax", Name: "Coord. Célia", Role: identity.RoleCoordinator, PasswordHash: hash, Status: identity.StatusActive},
		{ID: directorID, TenantID: demoTenant, Email: "diretor@escola.didax", Name: "Direção", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive},
		{ID: teacherID, TenantID: demoTenant, Email: "ana@escola.didax", Name: "Prof. Ana", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: studentUID, TenantID: demoTenant, Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive},
		{ID: otherProfID, TenantID: otherTenant, Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: plainProfID, TenantID: plainTenant, Email: "lia@simples.didax", Name: "Prof. Lia", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, user := range users {
		if err := store.InsertUser(ctx, user); err != nil {
			t.Fatal(err)
		}
	}
	clock := sys.FixedClock{T: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)}
	class, err := classroom.New(classID, demoTenant, "5º A", "5º ano", clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := class.Assign(teacherID, "Matemática", clock.Now()); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertClass(ctx, *class); err != nil {
		t.Fatal(err)
	}
	st, err := student.New(studentID, demoTenant, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	st.UserID = studentUID
	if err := store.InsertStudent(ctx, *st); err != nil {
		t.Fatal(err)
	}
	if err := store.InsertEnrollment(ctx, student.Enrollment{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: demoTenant, StudentID: studentID, ClassID: classID,
		SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: clock.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	catalog := bncc.New([]bncc.Skill{{Code: "EF05MA03", Description: "Identificar frações", ComponentName: "Matemática", YearsLabel: "5º ano"}})
	campusSvc := campus.New(store, auth.New(store, clock), clock)
	planSvc := plans.New(store, campusSvc, catalog, ai.Fake{}, clock)
	return env{svc: New(store, campusSvc, planSvc, ai.Fake{}, clock), plans: planSvc}
}

func actor(id string, role identity.Role) campus.Actor {
	return campus.Actor{TenantID: demoTenant, UserID: id, Role: role, Name: string(role)}
}

func TestCreateEditListDeleteAndPermissions(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	item, err := e.svc.Create(ctx, teacher, material.Input{
		Title: "Folha de frações", Type: material.TypeWorksheet, Subject: "Matemática", Grade: "5º ano",
		ClassIDs: []string{classID}, Body: "Pinte a metade.",
	})
	if err != nil {
		t.Fatal(err)
	}
	listed, err := e.svc.List(ctx, teacher, Query{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("lista = %+v %v", listed, err)
	}
	title := "Folha revisada"
	updated, err := e.svc.Update(ctx, teacher, item.ID, material.Patch{Title: &title})
	if err != nil || updated.Title != title {
		t.Fatalf("editar = %+v %v", updated, err)
	}
	if _, err := e.svc.Create(ctx, actor(directorID, identity.RoleDirector), material.Input{
		Title: "Não", Type: material.TypeOther, Body: "x",
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor criar = %v", err)
	}
	if _, err := e.svc.List(ctx, actor(directorID, identity.RoleDirector), Query{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor listar = %v", err)
	}
	coordList, err := e.svc.List(ctx, actor(coordID, identity.RoleCoordinator), Query{})
	if err != nil || len(coordList) != 1 {
		t.Fatalf("coordenação lista = %+v %v", coordList, err)
	}
	if err := e.svc.Delete(ctx, teacher, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Get(ctx, teacher, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("depois de apagar = %v", err)
	}
}

func TestGenerateFromPlanPublishStudentAndIsolation(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	student := actor(studentUID, identity.RoleStudent)
	generated, err := e.svc.Generate(ctx, teacher, GenerateInput{
		Title: "Slides de frações", Type: material.TypeSlides, Subject: "Matemática", Grade: "5º ano",
		ClassIDs: []string{classID}, Outline: []string{"Metade"},
	})
	if err != nil || generated.Origin != material.OriginAI || len(generated.Slides) == 0 {
		t.Fatalf("gerar = %+v %v", generated, err)
	}
	plan, err := e.plans.Create(ctx, teacher, lessonplan.Info{Title: "Aula de frações", Subject: "Matemática", Grade: "5º ano"}, lessonplan.Content{
		Objectives: []string{"Identificar frações"},
	})
	if err != nil {
		t.Fatal(err)
	}
	fromPlan, err := e.svc.CreateFromPlan(ctx, teacher, plan.ID, []string{classID}, material.TypeWorksheet)
	if err != nil || fromPlan.SourcePlanID != plan.ID || fromPlan.Body == "" {
		t.Fatalf("do plano = %+v %v", fromPlan, err)
	}
	if _, err := e.svc.Get(ctx, student, generated.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("aluno rascunho = %v", err)
	}
	if _, err := e.svc.Publish(ctx, teacher, generated.ID); err != nil {
		t.Fatal(err)
	}
	seen, err := e.svc.Get(ctx, student, generated.ID)
	if err != nil || len(seen.Slides) == 0 || seen.Slides[0].Notes != "" {
		t.Fatalf("aluno publicado = %+v %v", seen, err)
	}
	listed, err := e.svc.List(ctx, student, Query{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("aluno lista = %+v %v", listed, err)
	}
	exported, err := e.svc.Export(ctx, teacher, generated.ID)
	if err != nil || exported.Title != "Slides de frações" || exported.HTML == "" {
		t.Fatalf("exportar = %+v %v", exported, err)
	}
	if _, err := e.svc.Export(ctx, student, generated.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("aluno exportar = %v", err)
	}
	foreign := campus.Actor{TenantID: otherTenant, UserID: otherProfID, Role: identity.RoleProfessor, Name: "Bruno"}
	if _, err := e.svc.Get(ctx, foreign, generated.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
	plain := campus.Actor{TenantID: plainTenant, UserID: plainProfID, Role: identity.RoleProfessor, Name: "Lia"}
	if _, err := e.svc.Create(ctx, plain, material.Input{Title: "Sem módulo", Type: material.TypeOther, Body: "x"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("módulo desligado = %v", err)
	}
}

func TestPublishWithoutClassFails(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	item, err := e.svc.Create(ctx, teacher, material.Input{
		Title: "Sem turma", Type: material.TypeWorksheet, Body: "Texto",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Publish(ctx, teacher, item.ID); !errors.Is(err, ErrValidation) {
		t.Fatalf("publicar sem turma = %v", err)
	}
}
