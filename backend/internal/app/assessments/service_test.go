package assessments_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/classes/classestest"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestCRUDPublishGenerateEHandoff(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	created, err := svc.Create(ctx, actor, assessments.CreateInput{
		Title: "Prova", Subject: "Matemática", Grade: "5º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Explique frações.", Type: "open", Points: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	title := "Prova de Frações"
	if _, err := svc.Update(ctx, actor, created.ID, assessments.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(ctx, actor, assessments.ListFilter{Subject: "matemática", Grade: "5º ano"})
	if err != nil || len(items) != 1 {
		t.Fatalf("List() = %+v, %v", items, err)
	}
	published, err := svc.Publish(ctx, actor, created.ID)
	if err != nil || published.Status != assessment.StatusPublished {
		t.Fatalf("Publish() = %+v, %v", published, err)
	}
	generated, err := svc.Generate(ctx, actor, assessments.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 2})
	if err != nil || len(generated.Items) != 2 || generated.Origin != assessment.OriginAI {
		t.Fatalf("Generate() = %+v, %v", generated, err)
	}
	handoff, err := svc.CreateFromHandoff(ctx, actor, assessments.HandoffSeed{
		SourcePlanID: "p_1", Title: "Frações", Subject: "Matemática", Grade: "5º ano",
		Objectives: []string{"Comparar frações"}, Skills: []string{"EF05MA03"}, Outline: []string{"Prática"},
	})
	if err != nil || handoff.SourcePlanID != "p_1" {
		t.Fatalf("CreateFromHandoff() = %+v, %v", handoff, err)
	}
	if err := svc.Delete(ctx, actor, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() após delete = %v", err)
	}
}

func TestGenerateRejeitaQuantidadeDivergente(t *testing.T) {
	svc := assessments.New(memrepo.New(), questionAIStub{
		items: []question.Input{{Prompt: "Questão", Type: question.TypeOpen, Difficulty: question.DifficultyMedium}},
	}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	_, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{
		Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 2,
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestCoordinatorListsTenantAssessments(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}, nil)
	ana := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}

	created, err := svc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova", Subject: "Matemática", Grade: "5º ano",
		Items: []assessment.AssessmentItem{{Prompt: "Explique.", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	items, err := svc.List(ctx, coord, assessments.ListFilter{})
	if err != nil || len(items) != 1 {
		t.Fatalf("List(coord) = %+v, %v", items, err)
	}
	got, err := svc.Get(ctx, coord, created.ID)
	if err != nil || got.Title != "Prova" {
		t.Fatalf("Get(coord) = %+v, %v", got, err)
	}
	if _, err := svc.Create(ctx, coord, assessments.CreateInput{Title: "X", Items: []assessment.AssessmentItem{{Prompt: "Y", Type: "open", Points: 1}}}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Create(coord) = %v", err)
	}
}

func TestGeneratePreservaDificuldadeEBNCC(t *testing.T) {
	svc := assessments.New(memrepo.New(), questionAIStub{
		items: []question.Input{{
			Prompt: "Quanto é 2+2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4",
			Difficulty: question.DifficultyMedium, SkillCodes: []string{"EF01MA08"},
		}},
	}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	got, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{
		Theme: "Soma", Subject: "Matemática", Grade: "1º ano", Count: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items = %d", len(got.Items))
	}
	item := got.Items[0]
	if item.Difficulty != question.DifficultyMedium {
		t.Fatalf("Difficulty = %q", item.Difficulty)
	}
	// F1-17: código que a IA trouxe e o professor não pediu fica como sugestão.
	if len(item.SkillCodes) != 0 || len(item.SuggestedSkillCodes) != 1 || item.SuggestedSkillCodes[0] != "EF01MA08" {
		t.Fatalf("SkillCodes = %#v, SuggestedSkillCodes = %#v", item.SkillCodes, item.SuggestedSkillCodes)
	}
}

func TestGenerateDistribuiDificuldades(t *testing.T) {
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	got, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{
		Theme: "Soma", Subject: "Matemática", Grade: "1º ano", Count: 3,
		Difficulties: []question.Difficulty{
			question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []question.Difficulty{
		question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard,
	}
	if len(got.Items) != 3 {
		t.Fatalf("items = %d", len(got.Items))
	}
	for i, item := range got.Items {
		if item.Difficulty != want[i] {
			t.Fatalf("item %d difficulty = %q, want %q", i, item.Difficulty, want[i])
		}
	}
}

func TestCreateFromHandoffEIdempotentePorChave(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	seed := assessments.HandoffSeed{
		SourcePlanID: "p_1", Title: "Frações", Subject: "Matemática", Grade: "5º ano",
		Objectives: []string{"Comparar"}, Outline: []string{"Prática"},
		IdempotencyKey: "idem_1",
	}

	first, err := svc.CreateFromHandoff(ctx, actor, seed)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateFromHandoff(ctx, actor, seed)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID {
		t.Fatalf("esperava mesma avaliação, veio %q e %q", first.ID, second.ID)
	}
	items, err := svc.List(ctx, actor, assessments.ListFilter{})
	if err != nil || len(items) != 1 {
		t.Fatalf("List() = %+v, %v", items, err)
	}
}

func TestCreateFromHandoffPermiteNovoComOutraChave(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	first, err := svc.CreateFromHandoff(ctx, actor, assessments.HandoffSeed{
		SourcePlanID: "p_1", Title: "V1", Subject: "Matemática", Grade: "5º ano",
		Objectives: []string{"A"}, IdempotencyKey: "idem_a",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateFromHandoff(ctx, actor, assessments.HandoffSeed{
		SourcePlanID: "p_1", Title: "V2", Subject: "Matemática", Grade: "5º ano",
		Objectives: []string{"B"}, IdempotencyKey: "idem_b",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatal("chaves diferentes devem criar avaliações distintas")
	}
	if second.Title != "V2" {
		t.Fatalf("Title = %q, quer V2", second.Title)
	}
}

func TestPublishRejectsEmptyItems(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := assessments.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, actor, assessments.CreateInput{
		Title: "Vazia", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	created.Items = nil
	if err := repo.UpdateAssessment(ctx, created); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("Publish() = %v", err)
	}
}

func TestCoordinatorForbiddenMutations(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	ana := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	created, err := svc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	title := "X"
	if _, err := svc.Update(ctx, coord, created.ID, assessments.UpdateInput{Title: &title}); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Update(coord) = %v", err)
	}
	if err := svc.Delete(ctx, coord, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Delete(coord) = %v", err)
	}
}

func TestGetNotFoundForOtherOwner(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	ana := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	bruno := lessonplan.Actor{UserID: "usr_bruno", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, bruno, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() = %v", err)
	}
}

func TestGenerateRejectsInvalidBriefing(t *testing.T) {
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{Theme: "", Subject: "Mat", Grade: "5º ano", Count: 2})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestGenerateNilAI(t *testing.T) {
	svc := assessments.New(memrepo.New(), nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{Theme: "Frações", Subject: "Mat", Grade: "5º ano", Count: 2})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestPublishForbiddenForCoordinator(t *testing.T) {
	ctx := context.Background()
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	ana := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	coord := lessonplan.Actor{UserID: "usr_coord", Role: lessonplan.RoleCoordinator, TenantID: "sch_a"}
	created, err := svc.Create(ctx, ana, assessments.CreateInput{
		Title: "Prova", Items: []assessment.AssessmentItem{{Prompt: "Q", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, coord, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Publish(coord) = %v", err)
	}
}

func TestGenerateRejectsTypesSumMismatch(t *testing.T) {
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, assessments.GenerateInput{
		Theme: "Frações", Subject: "Mat", Grade: "5º ano", Count: 3,
		Types: []ports.QuestionTypeCount{{Type: question.TypeMCQ, Count: 1}},
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	svc := assessments.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{}, nil)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Create(context.Background(), actor, assessments.CreateInput{Title: "  "})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}

type questionAIStub struct {
	items []question.Input
}

func (s questionAIStub) GenerateQuestions(context.Context, ports.QuestionGeneration) ([]question.Input, error) {
	return s.items, nil
}

func TestStudentSeesPublishedAssessmentsForEnrolledClasses(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	svc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	classesSvc := classes.New(repo, clock, ids, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	class, err := classesSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classesSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID

	published, err := svc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova publicada", Subject: "Mat", Grade: "9º",
		ClassIDs: []string{class.ID},
		Items:    []assessment.AssessmentItem{{Prompt: "Q1", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, published.ID); err != nil {
		t.Fatal(err)
	}
	draft, err := svc.Create(ctx, prof, assessments.CreateInput{
		Title: "Rascunho", Subject: "Mat", Grade: "9º",
		ClassIDs: []string{class.ID},
		Items:    []assessment.AssessmentItem{{Prompt: "Q2", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	otherClass, err := svc.Create(ctx, prof, assessments.CreateInput{
		Title: "Outra turma", Subject: "Mat", Grade: "9º",
		ClassIDs: []string{"cls_other"},
		Items:    []assessment.AssessmentItem{{Prompt: "Q3", Type: "open", Points: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, otherClass.ID); err != nil {
		t.Fatal(err)
	}

	stu := lessonplan.Actor{UserID: stuID, Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	items, err := svc.List(ctx, stu, assessments.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != published.ID {
		t.Fatalf("List(aluno) = %+v, quer só publicada da turma", items)
	}
	if _, err := svc.Get(ctx, stu, published.ID); err != nil {
		t.Fatalf("Get publicada = %v", err)
	}
	if _, err := svc.Get(ctx, stu, draft.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get rascunho = %v, quer not_found", err)
	}
	if _, err := svc.Get(ctx, stu, otherClass.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get outra turma = %v, quer not_found", err)
	}
}

func TestStudentGetListHidesAnswers(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	svc := assessments.New(repo, &ai.Fake{}, clock, ids, repo)
	classesSvc := classes.New(repo, clock, ids, nil)

	prof := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	class, err := classesSvc.Create(ctx, classestest.Admin(prof), classes.CreateInput{TeacherID: prof.UserID, Name: "9º A"})
	if err != nil {
		t.Fatal(err)
	}
	class, err = classesSvc.AddStudent(ctx, classestest.Admin(prof), class.ID, classes.AddStudentInput{Name: "Maria"})
	if err != nil {
		t.Fatal(err)
	}
	stuID := class.Students[0].ID

	created, err := svc.Create(ctx, prof, assessments.CreateInput{
		Title: "Prova", Subject: "Mat", Grade: "9º", ClassIDs: []string{class.ID},
		Items: []assessment.AssessmentItem{{
			Prompt: "2+2?", Type: question.TypeMCQ, Choices: []string{"3", "4"}, Answer: "4", Points: 1,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Publish(ctx, prof, created.ID); err != nil {
		t.Fatal(err)
	}

	stu := lessonplan.Actor{UserID: stuID, Role: lessonplan.RoleStudent, TenantID: "sch_a"}
	got, err := svc.Get(ctx, stu, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Answer != "" {
		t.Fatalf("Get(aluno) answer = %q, quer vazio", got.Items[0].Answer)
	}
	if got.Items[0].Prompt != "2+2?" || len(got.Items[0].Choices) != 2 {
		t.Fatalf("Get(aluno) deveria manter enunciado e alternativas: %+v", got.Items[0])
	}

	listed, err := svc.List(ctx, stu, assessments.ListFilter{})
	if err != nil || len(listed) != 1 {
		t.Fatalf("List(aluno) = %+v, %v", listed, err)
	}
	if listed[0].Items[0].Answer != "" {
		t.Fatalf("List(aluno) answer = %q, quer vazio", listed[0].Items[0].Answer)
	}

	// Professor continua vendo o gabarito.
	asProf, err := svc.Get(ctx, prof, created.ID)
	if err != nil || asProf.Items[0].Answer != "4" {
		t.Fatalf("Get(professor) answer = %+v, %v", asProf, err)
	}
}
