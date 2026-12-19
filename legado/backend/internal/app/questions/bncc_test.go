package questions_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// F1-15: códigos BNCC das questões conferidos no catálogo.

// inventingAI devolve questões com um código real e um inventado.
type inventingAI struct{}

func (inventingAI) GenerateQuestions(_ context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	out := make([]question.Input, in.Count)
	for i := range out {
		out[i] = question.Input{Prompt: "Quanto é 1/2 + 1/4?", Type: question.TypeOpen, Answer: "3/4",
			SkillCodes: []string{"ef05ma03", "EF99XX99"}}
	}
	return out, nil
}

func bnccFixture(t *testing.T) (*questions.Service, *memrepo.Repo, lessonplan.Actor) {
	t.Helper()
	repo := memrepo.New()
	svc := questions.New(repo, inventingAI{}, &sys.FixedClock{T: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}).
		SetCatalog(bncc.New([]bncc.Skill{{Code: "EF05MA03"}, {Code: "EF05MA04"}}))
	return svc, repo, lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
}

func newQuestion(codes ...string) questions.CreateInput {
	return questions.CreateInput{Prompt: "Explique frações.", Type: question.TypeOpen, Difficulty: question.DifficultyMedium,
		Subject: "Matemática", Grade: "5º ano", SkillCodes: codes}
}

func TestCreateQuestionChecksSkillCodes(t *testing.T) {
	svc, _, actor := bnccFixture(t)
	ctx := context.Background()
	if _, err := svc.Create(ctx, actor, newQuestion("EF05MA99")); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código inexistente: err=%v, quer validation", err)
	}
	created, err := svc.Create(ctx, actor, newQuestion("ef05ma03", "EF05MA03"))
	if err != nil || !reflect.DeepEqual(created.SkillCodes, []string{"EF05MA03"}) {
		t.Fatalf("grafia oficial e sem repetição: %+v, %v", created, err)
	}
}

func TestUpdateQuestionToleratesStoredCodeButNotNewOne(t *testing.T) {
	svc, repo, actor := bnccFixture(t)
	ctx := context.Background()
	// Questão gravada antes da checagem, com um código que não existe.
	legacy, err := question.New("qst_legacy", actor.TenantID, actor.UserID, newQuestion("LEGADO01"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertQuestion(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	// A tela manda a lista inteira de códigos ao salvar outra mudança.
	prompt, same := "Compare frações.", []string{"LEGADO01"}
	if _, err := svc.Update(ctx, actor, legacy.ID, questions.UpdateInput{Prompt: &prompt, SkillCodes: &same}); err != nil {
		t.Fatalf("editar o enunciado foi bloqueado pelo código antigo: %v", err)
	}
	added := []string{"LEGADO01", "EF05MA99"}
	if _, err := svc.Update(ctx, actor, legacy.ID, questions.UpdateInput{SkillCodes: &added}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("código novo inexistente: err=%v, quer validation", err)
	}
}

func TestGenerateQuestionsDropsInventedCodes(t *testing.T) {
	svc, _, actor := bnccFixture(t)
	ctx := context.Background()
	if _, err := svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1,
		SkillCodes: []string{"EF05MA99"}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("briefing com código inexistente: err=%v, quer validation", err)
	}
	got, err := svc.Generate(ctx, actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range got {
		// F1-17: o código real vira sugestão; o inventado some.
		if len(q.SkillCodes) != 0 || !reflect.DeepEqual(q.SuggestedSkillCodes, []string{"EF05MA03"}) {
			t.Fatalf("confirmadas %v, sugeridas %v: quer só EF05MA03 sugerida", q.SkillCodes, q.SuggestedSkillCodes)
		}
	}
}

// F1-16: filtro "sem habilidade" no banco de questões.
func TestListMissingSkills(t *testing.T) {
	svc, _, actor := bnccFixture(t)
	ctx := context.Background()
	if _, err := svc.Create(ctx, actor, newQuestion("EF05MA03")); err != nil {
		t.Fatal(err)
	}
	sem, err := svc.Create(ctx, actor, newQuestion())
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.List(ctx, actor, questions.ListFilter{MissingSkills: true})
	if err != nil || len(got) != 1 || got[0].ID != sem.ID {
		t.Fatalf("List(sem habilidade) = %+v, %v", got, err)
	}
}
