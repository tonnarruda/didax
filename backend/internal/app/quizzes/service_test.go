package quizzes_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*quizzes.Service, campus.Actor, campus.Actor, campus.Actor, campus.Actor, string) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra", Status: school.StatusActive})
	class, _ := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	_ = class.Assign("u-ana", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	q, _ := question.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a51", class.TenantID, "u-ana", question.Input{
		Type: question.TypeMCQ, Prompt: "Quanto é 1/2 de 10?", Choices: []string{"2", "5", "8"}, Answer: "5", Subject: "Matemática", Grade: "5º ano",
	}, now)
	_ = store.InsertQuestion(ctx, *q)
	clock := sys.FixedClock{T: now}
	svc := quizzes.New(store, campus.New(store, auth.New(store, clock), clock), clock)
	teacher := campus.Actor{TenantID: class.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	aluno := campus.Actor{TenantID: class.TenantID, UserID: "u-aluno", Role: identity.RoleStudent, Name: "Aluno"}
	director := campus.Actor{TenantID: class.TenantID, UserID: "u-dir", Role: identity.RoleDirector, Name: "Direção"}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleProfessor, Name: "Bruno"}
	return svc, teacher, aluno, director, other, q.ID
}

func TestQuizCycleLiveReportAndIsolation(t *testing.T) {
	svc, teacher, aluno, director, other, questionID := setup(t)
	ctx := context.Background()
	item, err := svc.Create(ctx, teacher, quizzes.Input{Title: "Frações", Subject: "Matemática", Grade: "5º ano"})
	if err != nil {
		t.Fatal(err)
	}
	generated, err := svc.Generate(ctx, teacher, "Frações", "5º ano")
	if err != nil || generated.Title == "" {
		t.Fatalf("gerar = %+v %v", generated, err)
	}
	imported, err := svc.ImportQuestions(ctx, teacher, item.ID, []string{questionID})
	if err != nil || len(imported.Questions) == 0 {
		t.Fatalf("importar = %+v %v", imported, err)
	}
	copied, err := svc.Duplicate(ctx, teacher, item.ID)
	if err != nil || copied.ID == item.ID {
		t.Fatalf("duplicar = %+v %v", copied, err)
	}
	if err := svc.Trash(ctx, teacher, copied.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Restore(ctx, teacher, copied.ID); err != nil {
		t.Fatal(err)
	}
	session, err := svc.OpenSession(ctx, teacher, item.ID)
	if err != nil || session.Code == "" {
		t.Fatalf("sala = %+v %v", session, err)
	}
	joined, err := svc.Join(ctx, teacher.TenantID, session.Code, "Aluno Demo", aluno.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Command(ctx, teacher, session.ID, "start"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Answer(ctx, session.ID, joined.PlayerID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.Command(ctx, teacher, session.ID, "end"); err != nil {
		t.Fatal(err)
	}
	report, err := svc.Report(ctx, teacher, session.ID)
	if err != nil || report.Players == 0 {
		t.Fatalf("relatório = %+v %v", report, err)
	}
	csv, err := svc.ReportCSV(ctx, teacher, session.ID)
	if err != nil || csv == "" {
		t.Fatalf("csv = %q %v", csv, err)
	}
	pdf, err := svc.ExportPDF(ctx, teacher, item.ID)
	if err != nil || pdf == "" {
		t.Fatalf("pdf = %q %v", pdf, err)
	}
	if _, err := svc.Get(ctx, director, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, director, quizzes.Input{Title: "X"}); !errors.Is(err, quizzes.ErrForbidden) {
		t.Fatalf("diretor = %v", err)
	}
	if _, err := svc.List(ctx, aluno, false); !errors.Is(err, quizzes.ErrForbidden) {
		t.Fatalf("aluno = %v", err)
	}
	hidden, err := svc.List(ctx, other, false)
	if err == nil && len(hidden) != 0 {
		t.Fatalf("outra escola = %+v %v", hidden, err)
	}
	if _, err := svc.Get(ctx, other, item.ID); err == nil {
		t.Fatal("outra escola leu o quiz")
	}
}
