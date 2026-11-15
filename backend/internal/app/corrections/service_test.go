package corrections_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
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
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "5º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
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
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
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
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor}
	class, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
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
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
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
	// C3: prova mista. Antes saía nota 10 "corrigida" (objetiva esticada até
	// 10) e o aluno via nota e gabarito. Agora: 5 de 10 pontos, pendente.
	if graded.Status != correction.StatusPending || graded.Score == nil || *graded.Score != 5 {
		t.Fatalf("AutoGrade = %+v, quer nota parcial 5 e status pendente", graded)
	}
	if graded.Feedback == "" {
		t.Fatal("feedback da correção automática vazio")
	}

	// Enquanto pendente, o aluno não vê a nota parcial nem o gabarito.
	mine, err := svc.Get(ctx, stu, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if mine.Score != nil || mine.Feedback != "" {
		t.Fatalf("aluno viu nota parcial: score=%v feedback=%q", mine.Score, mine.Feedback)
	}
	list, err := svc.List(ctx, stu, corrections.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Score != nil {
		t.Fatalf("aluno viu nota parcial na lista: %+v", list)
	}
	exam, err := svc.GetExam(ctx, stu, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if exam.Items[0].Answer != "" {
		t.Fatal("aluno viu o gabarito com a correção pendente")
	}

	// O professor conclui à mão; aí o aluno vê a nota.
	if _, err := svc.Grade(ctx, prof, sub.ID, 7.5, "Discursiva parcialmente correta."); err != nil {
		t.Fatal(err)
	}
	mine, err = svc.Get(ctx, stu, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if mine.Score == nil || *mine.Score != 7.5 {
		t.Fatalf("depois da correção manual o aluno deveria ver 7.5: %+v", mine.Score)
	}

	// REG-02: "Corrigir pelo gabarito" de novo numa prova mista já concluída
	// não pode derrubar a nota fechada para a parcial nem voltar a pendente.
	if _, err := svc.AutoGrade(ctx, prof, sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("AutoGrade em submissão mista já corrigida: err=%v, quer conflict", err)
	}
	after, err := svc.Get(ctx, prof, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != correction.StatusGraded || after.Score == nil || *after.Score != 7.5 ||
		after.Feedback != "Discursiva parcialmente correta." {
		t.Fatalf("submissão alterada pelo AutoGrade recusado: %+v", after)
	}
	mine, err = svc.Get(ctx, stu, sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if mine.Score == nil || *mine.Score != 7.5 {
		t.Fatalf("aluno deixou de ver a nota 7.5: %+v", mine.Score)
	}
}

func TestAutoGradeRejectsOpenOnlyAssessment(t *testing.T) {
	// C3: prova só discursiva gravava nota 0 como final.
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Redação", Subject: "Port", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Disserte", Type: "open", Points: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}
	sub, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID,
		Answers: []correction.Answer{{ItemIndex: 0, Text: "texto"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AutoGrade(ctx, prof, sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("AutoGrade em prova só discursiva: err=%v, quer validation_failed", err)
	}
	after, _ := svc.Get(ctx, prof, sub.ID)
	if after.Status != correction.StatusPending || after.Score != nil {
		t.Fatalf("submissão não podia ter sido corrigida: %+v", after)
	}
}

func TestAssessmentGradingIsLockedAfterFirstSubmission(t *testing.T) {
	// A7: remover a Q1 depois do envio fazia a resposta da antiga Q2 ser
	// corrigida contra o gabarito da nova Q1.
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo).WithSubmissions(repo)
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	class, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, prof, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stu := lessonplan.Actor{UserID: class.Students[0].ID, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	items := []assessment.AssessmentItem{
		{Prompt: "Q1", Type: "mcq", Choices: []string{"A", "B"}, Answer: "A", Points: 5},
		{Prompt: "Q2", Type: "mcq", Choices: []string{"A", "B"}, Answer: "B", Points: 5},
	}
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID}, Items: items,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}

	// Antes de qualquer envio, mudar as questões é livre.
	reordered := []assessment.AssessmentItem{items[1], items[0]}
	if _, err := asmSvc.Update(ctx, prof, asm.ID, assessments.UpdateInput{Items: &reordered}); err != nil {
		t.Fatalf("sem envio, alterar questões deveria funcionar: %v", err)
	}
	if _, err := asmSvc.Update(ctx, prof, asm.ID, assessments.UpdateInput{Items: &items}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID,
		Answers: []correction.Answer{{ItemIndex: 0, Text: "A"}, {ItemIndex: 1, Text: "B"}},
	}); err != nil {
		t.Fatal(err)
	}

	// Depois do envio: remover questão, trocar gabarito ou pontos é recusado.
	onlyQ2 := []assessment.AssessmentItem{items[1]}
	newKey := append([]assessment.AssessmentItem(nil), items...)
	newKey[0].Answer = "B"
	newPoints := append([]assessment.AssessmentItem(nil), items...)
	newPoints[1].Points = 9
	for name, change := range map[string][]assessment.AssessmentItem{
		"remover questão": onlyQ2, "trocar gabarito": newKey, "trocar pontos": newPoints,
	} {
		if _, err := asmSvc.Update(ctx, prof, asm.ID, assessments.UpdateInput{Items: &change}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
			t.Errorf("%s depois do envio: err=%v, quer conflict", name, err)
		}
	}

	// Corrigir o texto do enunciado continua permitido.
	typo := append([]assessment.AssessmentItem(nil), items...)
	typo[0].Prompt = "Q1 (enunciado corrigido)"
	title := "Prova bimestral"
	updated, err := asmSvc.Update(ctx, prof, asm.ID, assessments.UpdateInput{Items: &typo, Title: &title})
	if err != nil {
		t.Fatalf("corrigir enunciado deveria funcionar: %v", err)
	}
	if updated.Items[0].Prompt != "Q1 (enunciado corrigido)" || updated.Title != title {
		t.Fatalf("edição não aplicada: %+v", updated)
	}

	// A correção continua alinhada: 10/10.
	subs, _ := svc.List(ctx, prof, corrections.ListFilter{AssessmentID: asm.ID})
	graded, err := svc.AutoGrade(ctx, prof, subs[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if graded.Score == nil || *graded.Score != 10 {
		t.Fatalf("nota = %v, quer 10", graded.Score)
	}
}

func TestTeacherCannotSubmitForAnotherTeachersAssessment(t *testing.T) {
	// M1: Beto criava submissão para a prova da Ana, lia o gabarito pelo
	// GetExam e bloqueava o envio real da aluna ("você já enviou").
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	ana := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	beto := lessonplan.Actor{UserID: "usr_beto", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Beto"}
	class, err := clsSvc.Create(ctx, ana, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = clsSvc.AddStudent(ctx, ana, class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	maria := class.Students[0].ID
	asm, err := asmSvc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q1", Type: "mcq", Choices: []string{"A", "B"}, Answer: "A", Points: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, ana, asm.ID); err != nil {
		t.Fatal(err)
	}

	_, err = svc.Create(ctx, beto, correction.Input{
		AssessmentID: asm.ID, ClassID: class.ID, StudentID: maria, StudentName: "Maria",
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Beto lançou submissão na prova da Ana: err=%v, quer not_found", err)
	}

	stu := lessonplan.Actor{UserID: maria, Name: "Maria", TenantID: "sch_a", Role: lessonplan.RoleStudent}
	if _, err := svc.Create(ctx, stu, correction.Input{
		AssessmentID: asm.ID, Answers: []correction.Answer{{ItemIndex: 0, Text: "A"}},
	}); err != nil {
		t.Fatalf("a aluna deveria conseguir enviar: %v", err)
	}
}

func TestStudentInSecondClassCanSubmit(t *testing.T) {
	// A2: o front mandava class_ids[0] da prova; aluna da segunda turma
	// recebia "avaliação não encontrada" e não conseguia entregar.
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	asmSvc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	clsSvc := classes.New(repo, clock, ids, nil)
	svc := corrections.New(repo, &ai.Fake{}, clock, ids, repo, repo, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", TenantID: "sch_a", Role: lessonplan.RoleProfessor, Name: "Ana"}
	first, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := clsSvc.Create(ctx, prof, classes.CreateInput{Name: "9º B"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Bia", "Duda"} {
		second, err = clsSvc.AddStudent(ctx, prof, second.ID, classes.AddStudentInput{Name: name})
		if err != nil {
			t.Fatal(err)
		}
	}
	asm, err := asmSvc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "9º", ClassIDs: []string{first.ID, second.ID},
		Items: []assessment.AssessmentItem{{Prompt: "Q1", Type: "open", Points: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := asmSvc.Publish(ctx, prof, asm.ID); err != nil {
		t.Fatal(err)
	}

	cases := []struct{ name, sent string }{
		{"cliente antigo manda a 1ª turma", first.ID},
		{"cliente novo manda vazio", ""},
	}
	for i, tc := range cases {
		name, sent := tc.name, tc.sent
		stu := lessonplan.Actor{UserID: second.Students[i].ID, Name: second.Students[i].Name, TenantID: "sch_a", Role: lessonplan.RoleStudent}
		sub, err := svc.Create(ctx, stu, correction.Input{
			AssessmentID: asm.ID, ClassID: sent, Answers: []correction.Answer{{ItemIndex: 0, Text: "resposta"}},
		})
		if err != nil {
			t.Fatalf("%s: envio falhou: %v", name, err)
		}
		if sub.ClassID != second.ID {
			t.Errorf("%s: submissão gravada na turma %s, quer %s", name, sub.ClassID, second.ID)
		}
	}
}
