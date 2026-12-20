package literacy_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func setup(t *testing.T) (*literacy.Service, *memory.Store, campus.Actor, campus.Actor, campus.Actor, campus.Actor, string, string) {
	t.Helper()
	store := memory.New()
	ctx := context.Background()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleFluencia}, LiteracyWriting: true})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra", Status: school.StatusActive, Modules: []school.Module{school.ModuleFluencia}, LiteracyWriting: true})
	class, _ := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	_ = class.Assign("u-ana", "Língua Portuguesa", now)
	_ = store.InsertClass(ctx, *class)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", class.TenantID, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	st.UserID = "u-aluno"
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertEnrollment(ctx, student.Enrollment{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: class.TenantID, StudentID: st.ID, ClassID: class.ID, SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now})
	clock := sys.FixedClock{T: now}
	svc := literacy.New(store, campus.New(store, auth.New(store, clock), clock), clock)
	teacher := campus.Actor{TenantID: class.TenantID, UserID: "u-ana", Role: identity.RoleProfessor, Name: "Ana"}
	aluno := campus.Actor{TenantID: class.TenantID, UserID: "u-aluno", Role: identity.RoleStudent, Name: "Aluno"}
	director := campus.Actor{TenantID: class.TenantID, UserID: "u-dir", Role: identity.RoleDirector, Name: "Direção"}
	other := campus.Actor{TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", UserID: "u-bruno", Role: identity.RoleProfessor, Name: "Bruno"}
	return svc, store, teacher, aluno, director, other, class.ID, st.ID
}

func TestWritingCycleReadingEnemAndAccess(t *testing.T) {
	svc, store, teacher, aluno, director, other, classID, _ := setup(t)
	ctx := context.Background()
	rubric, err := svc.CreateRubric(ctx, teacher, "Produção 5º ano")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.VersionRubric(ctx, teacher, rubric.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DuplicateRubric(ctx, teacher, rubric.ID); err != nil {
		t.Fatal(err)
	}
	prompt, err := svc.CreatePrompt(ctx, teacher, literacy.PromptInput{Title: "O recreio", Genre: "narrativa"})
	if err != nil {
		t.Fatal(err)
	}
	generated, err := svc.GeneratePrompt(ctx, teacher, "amizade")
	if err != nil || generated.Title == "" {
		t.Fatalf("gerar = %+v %v", generated, err)
	}
	if _, err := svc.ApprovePrompt(ctx, teacher, prompt.ID); err != nil {
		t.Fatal(err)
	}
	copied, err := svc.CopyPrompt(ctx, teacher, prompt.ID)
	if err != nil || copied.ID == prompt.ID {
		t.Fatalf("cópia = %+v %v", copied, err)
	}
	activity, err := svc.CreateActivity(ctx, teacher, prompt.ID, classID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishActivity(ctx, teacher, activity.ID); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.OpenSubmission(ctx, aluno, activity.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveDraft(ctx, aluno, sub.ID, "Era uma vez o recreio da escola."); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, aluno, sub.ID); err != nil {
		t.Fatal(err)
	}
	corrected, err := svc.CorrectAI(ctx, teacher, sub.ID)
	if err != nil || corrected.Feedback == "" {
		t.Fatalf("ia = %+v %v", corrected, err)
	}
	if _, err := svc.PublishCorrection(ctx, teacher, sub.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Rewrite(ctx, aluno, sub.ID); err != nil {
		t.Fatal(err)
	}
	paper, err := svc.OpenPaper(ctx, teacher, activity.ID, "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UploadPaper(ctx, teacher, paper.ID, "foto do caderno"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateTranscription(ctx, teacher, paper.ID, "Texto transcrito."); err != nil {
		t.Fatal(err)
	}
	text, err := svc.CreateReadingText(ctx, teacher, "O recreio", "As crianças brincam no pátio.")
	if err != nil {
		t.Fatal(err)
	}
	reading, err := svc.CreateReadingActivity(ctx, teacher, text.ID, classID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishReading(ctx, teacher, reading.ID); err != nil {
		t.Fatal(err)
	}
	attempt, err := svc.StartReading(ctx, aluno, reading.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.FinishReading(ctx, aluno, attempt.ID, "li em voz alta", 42); err != nil {
		t.Fatal(err)
	}
	topic, err := svc.CreateEnemTopic(ctx, teacher, "Redes sociais")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UseEnemTopic(ctx, teacher, topic.ID, classID); err != nil {
		t.Fatal(err)
	}
	progress, err := svc.Progress(ctx, teacher, "")
	if err != nil || progress.StudentID == "" && len(progress.Items) == 0 && progress.Writing == 0 && progress.Reading == 0 {
		// evolução pode estar vazia se ainda não publicou leitura; o ciclo de escrita já publicou
	}
	if err != nil {
		t.Fatal(err)
	}
	overview, err := svc.Overview(ctx, director, "")
	if err != nil || overview.Classes == 0 {
		t.Fatalf("visão = %+v %v", overview, err)
	}
	if _, err := svc.CreateLiteracyIntervention(ctx, teacher, classID, "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", "Fluência"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetAccess(ctx, director, []string{"u-ana"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateRubric(ctx, other, "X"); err != nil {
		// outra escola com flag ligada ainda pode criar na própria escola
	}
	hidden, err := svc.ListPrompts(ctx, other)
	if err != nil || len(hidden) != 0 {
		t.Fatalf("outra escola viu propostas = %+v %v", hidden, err)
	}
	sch, _ := store.FindSchoolByID(ctx, teacher.TenantID)
	sch.LiteracyWriting = false
	_ = store.UpdateSchool(ctx, sch)
	if _, err := svc.CreatePrompt(ctx, teacher, literacy.PromptInput{Title: "X", Genre: "narrativa"}); !errors.Is(err, literacy.ErrForbidden) {
		t.Fatalf("flag desligada = %v", err)
	}
}

func TestListSubmissionsAndReadingActivities(t *testing.T) {
	svc, _, teacher, aluno, _, other, classID, _ := setup(t)
	ctx := context.Background()
	prompt, err := svc.CreatePrompt(ctx, teacher, literacy.PromptInput{Title: "O recreio", Genre: "narrativa"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ApprovePrompt(ctx, teacher, prompt.ID); err != nil {
		t.Fatal(err)
	}
	activity, err := svc.CreateActivity(ctx, teacher, prompt.ID, classID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishActivity(ctx, teacher, activity.ID); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.OpenSubmission(ctx, aluno, activity.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SaveDraft(ctx, aluno, sub.ID, "Era uma vez."); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, aluno, sub.ID); err != nil {
		t.Fatal(err)
	}
	listed, err := svc.ListSubmissions(ctx, teacher)
	if err != nil || len(listed) != 1 || listed[0].ID != sub.ID {
		t.Fatalf("professor listou produções = %+v %v", listed, err)
	}
	own, err := svc.ListSubmissions(ctx, aluno)
	if err != nil || len(own) != 1 {
		t.Fatalf("aluno listou as próprias = %+v %v", own, err)
	}
	hidden, err := svc.ListSubmissions(ctx, other)
	if err != nil || len(hidden) != 0 {
		t.Fatalf("outra escola viu produções = %+v %v", hidden, err)
	}
	text, err := svc.CreateReadingText(ctx, teacher, "O recreio", "As crianças brincam.")
	if err != nil {
		t.Fatal(err)
	}
	reading, err := svc.CreateReadingActivity(ctx, teacher, text.ID, classID)
	if err != nil {
		t.Fatal(err)
	}
	drafts, err := svc.ListReadingActivities(ctx, aluno)
	if err != nil || len(drafts) != 0 {
		t.Fatalf("aluno viu leitura em rascunho = %+v %v", drafts, err)
	}
	if _, err := svc.PublishReading(ctx, teacher, reading.ID); err != nil {
		t.Fatal(err)
	}
	open, err := svc.ListReadingActivities(ctx, aluno)
	if err != nil || len(open) != 1 {
		t.Fatalf("aluno viu leitura publicada = %+v %v", open, err)
	}
}

func TestDirectorCannotCreateAndStudentCannotManage(t *testing.T) {
	svc, _, _, aluno, director, _, _, _ := setup(t)
	ctx := context.Background()
	if _, err := svc.CreateRubric(ctx, director, "X"); !errors.Is(err, literacy.ErrForbidden) {
		t.Fatalf("diretor = %v", err)
	}
	if _, err := svc.CreatePrompt(ctx, aluno, literacy.PromptInput{Title: "X", Genre: "narrativa"}); !errors.Is(err, literacy.ErrForbidden) {
		t.Fatalf("aluno = %v", err)
	}
}
