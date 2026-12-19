package questions_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestCRUDListEGenerate(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	svc := questions.New(repo, &ai.Fake{}, &sys.FixedClock{T: time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}

	created, err := svc.Create(ctx, actor, questions.CreateInput{
		Prompt: "Explique frações.", Type: question.TypeOpen, Difficulty: question.DifficultyMedium,
		Subject: "Matemática", Grade: "5º ano", Tags: []string{"frações"},
	})
	if err != nil {
		t.Fatal(err)
	}
	prompt := "Compare duas frações."
	updated, err := svc.Update(ctx, actor, created.ID, questions.UpdateInput{Prompt: &prompt})
	if err != nil || updated.Prompt != prompt {
		t.Fatalf("Update() = %+v, %v", updated, err)
	}
	items, err := svc.List(ctx, actor, questions.ListFilter{Text: "compare", Subject: "matemática", Grade: "5º ano"})
	if err != nil || len(items) != 1 {
		t.Fatalf("List() = %+v, %v", items, err)
	}
	generated, err := svc.Generate(ctx, actor, questions.GenerateInput{
		Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 3, SkillCodes: []string{"EF05MA03"},
	})
	if err != nil || len(generated) != 3 {
		t.Fatalf("Generate() = %+v, %v", generated, err)
	}
	typed, err := svc.Generate(ctx, actor, questions.GenerateInput{
		Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 3,
		Difficulty: question.DifficultyHard,
		Types: []ports.QuestionTypeCount{
			{Type: question.TypeMCQ, Count: 2},
			{Type: question.TypeTrueFalse, Count: 1},
		},
	})
	if err != nil || len(typed) != 3 {
		t.Fatalf("Generate(types) = %+v, %v", typed, err)
	}
	counts := map[question.Type]int{}
	for _, item := range typed {
		counts[item.Type]++
		if item.Difficulty != question.DifficultyHard {
			t.Fatalf("Difficulty = %q", item.Difficulty)
		}
	}
	if counts[question.TypeMCQ] != 2 || counts[question.TypeTrueFalse] != 1 {
		t.Fatalf("tipos = %+v", counts)
	}
	if err := svc.Delete(ctx, actor, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, actor, created.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() após exclusão = %v", err)
	}
}

func TestGenerateRejeitaTiposDivergentesDoCount(t *testing.T) {
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, questions.GenerateInput{
		Theme: "X", Subject: "Y", Grade: "5º ano", Count: 5,
		Types: []ports.QuestionTypeCount{{Type: question.TypeMCQ, Count: 2}},
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestOutroDonoNaoAcessaQuestao(t *testing.T) {
	ctx := context.Background()
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ana := lessonplan.Actor{UserID: "ana", Role: lessonplan.RoleProfessor, TenantID: "sch"}
	q, err := svc.Create(ctx, ana, questions.CreateInput{Prompt: "Explique.", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	if err != nil {
		t.Fatal(err)
	}
	bruno := lessonplan.Actor{UserID: "bruno", Role: lessonplan.RoleProfessor, TenantID: "sch"}
	if _, err := svc.Get(ctx, bruno, q.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("Get() = %v", err)
	}
}

func TestCoordinatorCannotCreateQuestion(t *testing.T) {
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	coord := lessonplan.Actor{UserID: "coord", Role: lessonplan.RoleCoordinator, TenantID: "sch"}
	_, err := svc.Create(context.Background(), coord, questions.CreateInput{Prompt: "Q", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	if lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Create(coord) = %v", err)
	}
}

func TestDeleteForbiddenForCoordinator(t *testing.T) {
	ctx := context.Background()
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	ana := lessonplan.Actor{UserID: "ana", Role: lessonplan.RoleProfessor, TenantID: "sch"}
	coord := lessonplan.Actor{UserID: "coord", Role: lessonplan.RoleCoordinator, TenantID: "sch"}
	q, err := svc.Create(ctx, ana, questions.CreateInput{Prompt: "Explique.", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, coord, q.ID); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("Delete(coord) = %v", err)
	}
}

func TestGenerateRejectsInvalidBriefing(t *testing.T) {
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, questions.GenerateInput{Theme: "", Subject: "Mat", Grade: "5º ano", Count: 3})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestGenerateNilAI(t *testing.T) {
	svc := questions.New(memrepo.New(), nil, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, questions.GenerateInput{Theme: "X", Subject: "Mat", Grade: "5º ano", Count: 1})
	if lessonplan.CodeOf(err) != lessonplan.CodeAIUnavailable {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestUpdateRejectsInvalidPatch(t *testing.T) {
	ctx := context.Background()
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	created, err := svc.Create(ctx, actor, questions.CreateInput{Prompt: "Q", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := svc.Update(ctx, actor, created.ID, questions.UpdateInput{Prompt: &empty}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Update() = %v", err)
	}
}

func TestGenerateRejectsInvalidDifficulty(t *testing.T) {
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Generate(context.Background(), actor, questions.GenerateInput{
		Theme: "X", Subject: "Mat", Grade: "5º ano", Count: 1, Difficulty: question.Difficulty("extreme"),
	})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Generate() = %v", err)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	svc := questions.New(memrepo.New(), &ai.Fake{}, &sys.FixedClock{T: time.Now()}, &sys.SeqIDGen{})
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	_, err := svc.Create(context.Background(), actor, questions.CreateInput{Prompt: "  ", Type: question.TypeOpen, Difficulty: question.DifficultyEasy})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("Create() = %v", err)
	}
}
