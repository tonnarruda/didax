package assessments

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
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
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
	return env{svc: New(store, campusSvc, planSvc, catalog, ai.Fake{}, clock), plans: planSvc}
}

func actor(id string, role identity.Role) campus.Actor {
	return campus.Actor{TenantID: demoTenant, UserID: id, Role: role, Name: string(role)}
}

func sampleItems() []assessment.Item {
	return []assessment.Item{{
		Prompt: "Quanto é 1/2 de 8?", Type: question.TypeMCQ, Choices: []string{"2", "4", "8"},
		Answer: "4", Points: 1, SkillCodes: []string{"EF05MA03"},
	}}
}

func TestCreateEditListDeleteDraftAndPermissions(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	item, err := e.svc.Create(ctx, teacher, assessment.Input{
		Title: "Frações", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{classID}, Items: sampleItems(),
	})
	if err != nil {
		t.Fatal(err)
	}
	listed, err := e.svc.List(ctx, teacher, Query{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("lista = %+v %v", listed, err)
	}
	title := "Frações equivalentes"
	updated, err := e.svc.Update(ctx, teacher, item.ID, assessment.Patch{Title: &title})
	if err != nil || updated.Title != title {
		t.Fatalf("editar = %+v %v", updated, err)
	}
	if _, err := e.svc.Create(ctx, actor(directorID, identity.RoleDirector), assessment.Input{
		Title: "Não", Subject: "Matemática", Grade: "5º ano",
	}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor criar = %v", err)
	}
	if err := e.svc.Delete(ctx, teacher, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Get(ctx, teacher, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("depois de apagar = %v", err)
	}
}

func TestGenerateFromPlanPublishAndIsolation(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	generated, err := e.svc.Generate(ctx, teacher, GenerateInput{
		Title: "Prova de frações", Subject: "Matemática", Grade: "5º ano", Theme: "Frações",
		Count: 2, ClassIDs: []string{classID}, SkillCodes: []string{"EF05MA03"},
	})
	if err != nil || len(generated.Items) != 2 || generated.Origin != assessment.OriginAI {
		t.Fatalf("gerar = %+v %v", generated, err)
	}
	plan, err := e.plans.Create(ctx, teacher, lessonplan.Info{Title: "Aula de frações", Subject: "Matemática", Grade: "5º ano"}, lessonplan.Content{
		Objectives: []string{"Identificar frações"}, Skills: []lessonplan.Skill{{Code: "EF05MA03", Description: "Identificar frações"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	fromPlan, err := e.svc.CreateFromPlan(ctx, teacher, plan.ID, []string{classID})
	if err != nil || fromPlan.SourcePlanID != plan.ID || len(fromPlan.Items) == 0 {
		t.Fatalf("do plano = %+v %v", fromPlan, err)
	}
	published, err := e.svc.Publish(ctx, teacher, generated.ID, assessment.ApplicationDigital)
	if err != nil || published.Status != assessment.StatusPublished {
		t.Fatalf("publicar = %+v %v", published, err)
	}
	if err := e.svc.Delete(ctx, teacher, generated.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("apagar publicada = %v", err)
	}
	foreign := campus.Actor{TenantID: otherTenant, UserID: otherProfID, Role: identity.RoleProfessor, Name: "Bruno"}
	if _, err := e.svc.Get(ctx, foreign, generated.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
}

func TestStudentDraftPrintHybridExportAndSkills(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	student := actor(studentUID, identity.RoleStudent)
	item, err := e.svc.Create(ctx, teacher, assessment.Input{
		Title: "Frações", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{classID}, Items: sampleItems(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Get(ctx, student, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("aluno rascunho = %v", err)
	}
	if _, err := e.svc.Publish(ctx, teacher, item.ID, assessment.ApplicationHybrid); err != nil {
		t.Fatal(err)
	}
	seen, err := e.svc.Get(ctx, student, item.ID)
	if err != nil || seen.Items[0].Answer != "" {
		t.Fatalf("aluno publicada = %+v %v", seen, err)
	}
	listed, err := e.svc.List(ctx, student, Query{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("aluno lista = %+v %v", listed, err)
	}
	draft, err := e.svc.SaveAttempt(ctx, student, item.ID, []assessment.Answer{{ItemIndex: 0, Text: "4"}}, false)
	if err != nil || draft.Status != assessment.AttemptDraft {
		t.Fatalf("rascunho = %+v %v", draft, err)
	}
	again, err := e.svc.GetAttempt(ctx, student, item.ID)
	if err != nil || again.Answers[0].Text != "4" {
		t.Fatalf("rascunho salvo = %+v %v", again, err)
	}
	submitted, err := e.svc.SaveAttempt(ctx, student, item.ID, []assessment.Answer{{ItemIndex: 0, Text: "4"}}, true)
	if err != nil || submitted.Status != assessment.AttemptSubmitted || submitted.Score != 1 {
		t.Fatalf("envio = %+v %v", submitted, err)
	}
	sheets, err := e.svc.Sheets(ctx, teacher, item.ID)
	if err != nil || len(sheets) != 1 || sheets[0].Token == "" || sheets[0].QRText == "" {
		t.Fatalf("folhas = %+v %v", sheets, err)
	}
	exported, err := e.svc.Export(ctx, teacher, item.ID)
	if err != nil || exported.Title != "Frações" || len(exported.Items) != 1 {
		t.Fatalf("exportar = %+v %v", exported, err)
	}
	results, err := e.svc.SkillResults(ctx, actor(directorID, identity.RoleDirector), item.ID)
	if err != nil || len(results) != 1 || results[0].Code != "EF05MA03" || results[0].Correct != 1 {
		t.Fatalf("habilidade = %+v %v", results, err)
	}
	if _, err := e.svc.SaveAttempt(ctx, student, item.ID, []assessment.Answer{{ItemIndex: 0, Text: "2"}}, false); !errors.Is(err, ErrConflict) {
		t.Fatalf("rascunho depois do envio = %v", err)
	}
}
