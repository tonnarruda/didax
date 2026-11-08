package corrections_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestCreateListGetGradeESuggestFeedback(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	value, err := svc.Create(context.Background(), actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if values, err := svc.List(context.Background(), actor, corrections.ListFilter{AssessmentID: "asm_1"}); err != nil || len(values) != 1 {
		t.Fatalf("List() = %+v, %v", values, err)
	}
	if _, err := svc.Get(context.Background(), actor, value.ID); err != nil {
		t.Fatal(err)
	}
	graded, err := svc.Grade(context.Background(), actor, value.ID, 9, "Muito bom")
	if err != nil || graded.Status != correction.StatusGraded {
		t.Fatalf("Grade() = %+v, %v", graded, err)
	}
	feedback, err := svc.SuggestFeedback(context.Background(), actor, value.ID)
	if err != nil || feedback == "" {
		t.Fatalf("SuggestFeedback() = %q, %v", feedback, err)
	}
}

func TestCoordinatorListsTenantCorrections(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}

	created, err := svc.Create(ctx, ana, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(ctx, coord, corrections.ListFilter{})
	if err != nil || len(items) != 1 {
		t.Fatalf("List(coord) = %+v, %v", items, err)
	}
	got, err := svc.Get(ctx, coord, created.ID)
	if err != nil || got.StudentName != "Aluno" {
		t.Fatalf("Get(coord) = %+v, %v", got, err)
	}
	if _, err := svc.Create(ctx, coord, correction.Input{AssessmentID: "asm_1", StudentID: "stu_2", StudentName: "X"}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Create(coord) = %v", err)
	}
}

func TestGradeForbiddenForCoordinator(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	coord := lessonplan.Actor{UserID: "usr_coord", TenantID: "sch_a", Role: lessonplan.RoleCoordinator}
	created, err := svc.Create(ctx, ana, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Grade(ctx, coord, created.ID, 8, "ok"); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Grade(coord) = %v", err)
	}
}

func TestGetNotFoundForOtherOwner(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	bruno := lessonplan.Actor{UserID: "usr_bruno", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, ana, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, bruno, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() = %v", err)
	}
}

func TestSuggestFeedbackNilAI(t *testing.T) {
	svc := corrections.New(memrepo.New(), nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Aluno"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SuggestFeedback(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("SuggestFeedback() = %v", err)
	}
}

func TestGradeRejectsInvalidScore(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	created, err := svc.Create(ctx, actor, correction.Input{AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Grade(ctx, actor, created.ID, 11, "nota inválida"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Grade() = %v", err)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	svc := corrections.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	actor := lessonplan.Actor{UserID: "usr_1", TenantID: "sch_1", Role: lessonplan.RoleProfessor}
	_, err := svc.Create(context.Background(), actor, correction.Input{AssessmentID: "asm_1", StudentName: "  "})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}

func TestStudentGetExamRevealsAnswersOnlyWhenGraded(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "5º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "5º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{
			{Prompt: "Q1", Type: "mcq", Choices: []string{"A", "B"}, Answer: "B", Points: 10},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}

	stu := lessonplan.Actor{UserID: stuID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	sub, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID,
		Answers: []correction.Answer{{ItemIndex: 0, Text: "A"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	pendingExam, err := svc.GetExam(ctx, stu, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pendingExam.Items[0].Answer != "" {
		t.Fatalf("pendente não deve revelar gabarito: %+v", pendingExam.Items[0])
	}

	if _, err := svc.Grade(ctx, prof, sub.ID, 0, "Estude mais"); err != nil {
		t.Fatal(err)
	}
	gradedExam, err := svc.GetExam(ctx, stu, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gradedExam.Items[0].Answer != "B" {
		t.Fatalf("corrigida deve revelar gabarito: %+v", gradedExam.Items[0])
	}

	other := lessonplan.Actor{UserID: "stu_other", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	if _, err := svc.GetExam(ctx, other, sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro aluno = %v, quer not_found", err)
	}
}

func TestStudentListsAndGetsOwnSubmissions(t *testing.T) {
	repo := memrepo.New()
	svc := corrections.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil, nil, nil)
	ctx := context.Background()
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	stu := lessonplan.Actor{UserID: "stu_1", TenantID: "sch_a", Role: lessonplan.RoleStudent}

	own, err := svc.Create(ctx, prof, correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_1", StudentName: "Maria",
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := svc.Create(ctx, prof, correction.Input{
		AssessmentID: "asm_1", ClassID: "cls_1", StudentID: "stu_2", StudentName: "Pedro",
	})
	if err != nil {
		t.Fatal(err)
	}

	items, err := svc.List(ctx, stu, corrections.ListFilter{})
	if err != nil || len(items) != 1 || items[0].ID != own.ID {
		t.Fatalf("List(aluno) = %+v, %v", items, err)
	}
	got, err := svc.Get(ctx, stu, own.ID)
	if err != nil || got.StudentID != "stu_1" {
		t.Fatalf("Get própria = %+v, %v", got, err)
	}
	if _, err := svc.Get(ctx, stu, other.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get de outro aluno = %v, quer not_found", err)
	}
}

func TestStudentSubmitsOwnAssessment(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q1", Type: "open", Points: 1, Answer: "gabarito"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}

	stu := lessonplan.Actor{UserID: stuID, Name: "Maria Silva", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	sub, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID,
		ClassID:      class.ID,
		StudentID:    "stu_outro", // deve ser forçado para o ator
		StudentName:  "Hacker",
		Answers:      []correction.Answer{{ItemIndex: 0, Text: "minha resposta"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if sub.StudentID != stuID || sub.StudentName != "Maria Silva" {
		t.Fatalf("Create forçou identidade: %+v", sub)
	}
	if sub.OwnerID != "usr_ana" {
		t.Fatalf("OwnerID = %q, quer dono da avaliação", sub.OwnerID)
	}

	// Professor vê a submissão.
	asProf, err := svc.Get(ctx, prof, sub.ID)
	if err != nil || asProf.ID != sub.ID {
		t.Fatalf("Get(professor) = %+v, %v", asProf, err)
	}

	// Segundo envio = conflict.
	if _, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "outra"}},
	}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("segundo Create = %v, quer conflict", err)
	}
}

func TestStudentCannotSubmitUnpublishedOrOtherClass(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}

	draft, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Rascunho", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: draft.ID, ClassID: class.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "x"}},
	}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("rascunho = %v, quer not_found", err)
	}

	other, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Outra", Subject: "Mat", Grade: "9º", ClassIDs: []string{"cls_x"},
		Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, other.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: other.ID, ClassID: "cls_x", Answers: []correction.Answer{{ItemIndex: 0, Text: "x"}},
	}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outra turma = %v, quer not_found", err)
	}
}

func TestAutoGradeByAnswerKey(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classestest.AddStudent(ctx, repo, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}

	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Hist", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{
			{Prompt: "Ano?", Type: "mcq", Choices: []string{"1822", "1889"}, Answer: "1822", Points: 5},
			{Prompt: "Aberta", Type: "open", Answer: "cafe", Points: 5},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID,
		Answers: []correction.Answer{
			{ItemIndex: 0, Text: "1822"},
			{ItemIndex: 1, Text: "errado"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	graded, err := svc.AutoGrade(ctx, prof, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if graded.Status != correction.StatusGraded || graded.Score == nil || *graded.Score != 10 {
		t.Fatalf("AutoGrade = %+v, quer nota 10 (só objetiva; discursiva excluída)", graded)
	}
	if graded.Feedback == "" {
		t.Fatal("feedback da correção automática vazio")
	}
}

// BACKLOG P0-2: prova de duas turmas; aluno só na segunda envia sem informar
// turma e a submissão fica na turma dele.
func TestStudentSubmitsMultiClassAssessmentWithoutClassID(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)
	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	classA, _ := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "5º A"})
	classB, _ := classestest.Create(ctx, repo, prof, classes.CreateInput{Name: "5º B"})
	classB, err := classestest.AddStudent(ctx, repo, prof, classB.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := classB.Students[0].ID
	asm, _ := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "5º", ClassIDs: []string{classA.ID, classB.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q1", Type: "mcq", Choices: []string{"A", "B"}, Answer: "B", Points: 10}},
	})
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: stuID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}

	// O que o front mandava antes (1ª turma da prova) falhava:
	if _, err := svc.Create(ctx, stu, correction.Input{AssessmentID: asm.ID, ClassID: classA.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "B"}}}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("turma alheia = %v", err)
	}
	// O que o front manda agora (sem turma) funciona e grava na turma do aluno:
	sub, err := svc.Create(ctx, stu, correction.Input{AssessmentID: asm.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "B"}}})
	if err != nil {
		t.Fatalf("envio sem turma = %v", err)
	}
	if sub.ClassID != classB.ID {
		t.Fatalf("submissão na turma %q, quer %q", sub.ClassID, classB.ID)
	}
}
