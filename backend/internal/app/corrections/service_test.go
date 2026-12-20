package corrections

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

const (
	demoTenant  = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"
	otherTenant = "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22"
	coordID     = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a32"
	directorID  = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33"
	teacherID   = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a34"
	studentUID  = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a36"
	otherProfID = "c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a35"
	classID     = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41"
	studentID   = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42"
)

type env struct {
	corr *Service
	asm  *assessments.Service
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
	asm := assessments.New(store, campusSvc, planSvc, catalog, ai.Fake{}, clock)
	return env{corr: New(store, campusSvc, asm, ai.Fake{}, clock), asm: asm}
}

func actor(id string, role identity.Role) campus.Actor {
	return campus.Actor{TenantID: demoTenant, UserID: id, Role: role, Name: string(role)}
}

func publishOpenExam(t *testing.T, e env) assessment.Assessment {
	t.Helper()
	teacher := actor(teacherID, identity.RoleProfessor)
	item, err := e.asm.Create(context.Background(), teacher, assessment.Input{
		Title: "Frações", Subject: "Matemática", Grade: "5º ano", ClassIDs: []string{classID},
		Items: []assessment.Item{
			{Prompt: "Quanto é 1/2 de 8?", Type: question.TypeMCQ, Choices: []string{"2", "4"}, Answer: "4", Points: 1, SkillCodes: []string{"EF05MA03"}},
			{Prompt: "Explique a fração.", Type: question.TypeOpen, Answer: "parte de um todo", Points: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	published, err := e.asm.Publish(context.Background(), teacher, item.ID, assessment.ApplicationHybrid)
	if err != nil {
		t.Fatal(err)
	}
	return published
}

func TestQueueAutoGradeManualReviewAndStudentGrades(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	student := actor(studentUID, identity.RoleStudent)
	exam := publishOpenExam(t, e)
	if _, err := e.asm.SaveAttempt(ctx, student, exam.ID, []assessment.Answer{
		{ItemIndex: 0, Text: "4"}, {ItemIndex: 1, Text: "parte de um todo"},
	}, true); err != nil {
		t.Fatal(err)
	}
	queue, err := e.corr.Queue(ctx, teacher)
	if err != nil || len(queue) != 1 || queue[0].Pending != 1 {
		t.Fatalf("fila = %+v %v", queue, err)
	}
	listed, err := e.corr.List(ctx, teacher, exam.ID)
	if err != nil || len(listed) != 1 {
		t.Fatalf("entregas = %+v %v", listed, err)
	}
	got, err := e.corr.Get(ctx, teacher, listed[0].ID)
	if err != nil || got.Items[0].Score != 1 || got.Items[1].Status != correction.ItemPending {
		t.Fatalf("entrega = %+v %v", got, err)
	}
	if _, err := e.corr.Queue(ctx, actor(directorID, identity.RoleDirector)); !errors.Is(err, ErrForbidden) {
		t.Fatalf("diretor fila = %v", err)
	}
	suggested, err := e.corr.SuggestFeedback(ctx, teacher, got.ID)
	if err != nil || suggested.SuggestedFeedback == "" {
		t.Fatalf("ia = %+v %v", suggested, err)
	}
	if suggested.Feedback != "" {
		t.Fatal("a nota final e o feedback oficial continuam com o professor")
	}
	graded, err := e.corr.Grade(ctx, teacher, got.ID, GradeInput{
		Items:    []correction.ItemGrade{{Index: 1, Score: 2, Feedback: "Explicou bem."}},
		Feedback: "Bom trabalho.",
	})
	if err != nil || graded.Status != correction.StatusGraded || graded.Score != 3 {
		t.Fatalf("correção = %+v %v", graded, err)
	}
	byQuestion, err := e.corr.ByQuestion(ctx, teacher, exam.ID, 1)
	if err != nil || len(byQuestion) != 1 || byQuestion[0].Score != 2 {
		t.Fatalf("por questão = %+v %v", byQuestion, err)
	}
	grades, err := e.corr.StudentGrades(ctx, student)
	if err != nil || len(grades) != 1 || grades[0].Score != 3 {
		t.Fatalf("notas do aluno = %+v %v", grades, err)
	}
	foreign := campus.Actor{TenantID: otherTenant, UserID: otherProfID, Role: identity.RoleProfessor, Name: "Bruno"}
	if _, err := e.corr.Get(ctx, foreign, got.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outra escola = %v", err)
	}
}

func TestScanBatchReviewDuplicateReprocessAndDiscard(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	teacher := actor(teacherID, identity.RoleProfessor)
	exam := publishOpenExam(t, e)
	sheets, err := e.asm.Sheets(ctx, teacher, exam.ID)
	if err != nil || len(sheets) == 0 {
		t.Fatalf("folhas = %+v %v", sheets, err)
	}
	batch, err := e.corr.CreateBatch(ctx, teacher, exam.ID)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := e.corr.AddFile(ctx, teacher, batch.ID, FileInput{
		Filename: "folha.png", QRText: sheets[0].QRText, Readable: true,
		Answers: []assessment.Answer{{ItemIndex: 0, Text: "4"}, {ItemIndex: 1, Text: "parte"}},
	})
	if err != nil || ok.Status != scan.StatusCommitted {
		t.Fatalf("folha boa = %+v %v", ok, err)
	}
	illegible, err := e.corr.AddFile(ctx, teacher, batch.ID, FileInput{Filename: "ilegivel.png", QRText: sheets[0].QRText, Readable: false})
	if err != nil || illegible.Status != scan.StatusNeedsReview || illegible.Reason != scan.ReasonIllegible {
		t.Fatalf("ilegível = %+v %v", illegible, err)
	}
	unknown, err := e.corr.AddFile(ctx, teacher, batch.ID, FileInput{Filename: "sem-qr.png", Readable: true})
	if err != nil || unknown.Reason != scan.ReasonUnidentified {
		t.Fatalf("sem aluno = %+v %v", unknown, err)
	}
	dup, err := e.corr.AddFile(ctx, teacher, batch.ID, FileInput{Filename: "folha2.png", QRText: sheets[0].QRText, Readable: true})
	if err != nil || dup.Status != scan.StatusDuplicate {
		t.Fatalf("duplicada = %+v %v", dup, err)
	}
	reviewed, err := e.corr.ReviewPage(ctx, teacher, unknown.ID, ReviewInput{StudentID: studentID, Answers: []assessment.Answer{{ItemIndex: 0, Text: "4"}}})
	if err != nil || reviewed.Status != scan.StatusDuplicate && reviewed.Status != scan.StatusCommitted {
		t.Fatalf("revisão = %+v %v", reviewed, err)
	}
	reprocessed, err := e.corr.ReprocessPage(ctx, teacher, illegible.ID)
	if err != nil || reprocessed.Status == scan.StatusDiscarded {
		t.Fatalf("reprocessar = %+v %v", reprocessed, err)
	}
	if err := e.corr.DiscardPage(ctx, teacher, dup.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.corr.CreateBatch(ctx, actor(coordID, identity.RoleCoordinator), exam.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("coordenação não envia lote: %v", err)
	}
	if _, err := e.corr.Queue(ctx, actor(coordID, identity.RoleCoordinator)); err != nil {
		t.Fatalf("coordenação fila = %v", err)
	}
}
