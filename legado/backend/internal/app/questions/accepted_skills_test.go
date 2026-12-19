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

// gradeMixAI devolve um código da série pedida (5º ano) e um de outra série.
type gradeMixAI struct{}

func (gradeMixAI) GenerateQuestions(_ context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	out := make([]question.Input, in.Count)
	for i := range out {
		out[i] = question.Input{Prompt: "Quanto é 1/2 + 1/4?", Type: question.TypeOpen, Answer: "3/4",
			SkillCodes: []string{"EF05MA03", "EF06MA07"}}
	}
	return out, nil
}

// QA IA-PROFESSOR A-19 (decisão do Ton, 2026-12-16): a questão que pode ter
// BNCC sai com BNCC. Código da lista oficial da disciplina e da série entra
// confirmado; código válido de outra série fica como sugestão.
func TestGeneratedQuestionConfirmsSkillFromOfficialList(t *testing.T) {
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	repo := memrepo.New()
	svc := questions.New(repo, gradeMixAI{}, &sys.FixedClock{T: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}).
		SetCatalog(cat)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	got, err := svc.Generate(context.Background(), actor, questions.GenerateInput{Theme: "Frações", Subject: "Matemática", Grade: "5º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got[0].SkillCodes, []string{"EF05MA03"}) {
		t.Errorf("confirmadas = %v, quer [EF05MA03] (da lista do 5º ano)", got[0].SkillCodes)
	}
	if !reflect.DeepEqual(got[0].SuggestedSkillCodes, []string{"EF06MA07"}) {
		t.Errorf("sugeridas = %v, quer [EF06MA07] (6º ano, fora da lista)", got[0].SuggestedSkillCodes)
	}
}

// offTopicAI marca a questão com EF06CI01 (misturas), como a IA real fez
// numa questão de ciclo da água.
type offTopicAI struct{}

func (offTopicAI) GenerateQuestions(_ context.Context, in ports.QuestionGeneration) ([]question.Input, error) {
	out := make([]question.Input, in.Count)
	for i := range out {
		out[i] = question.Input{Prompt: "Por que se formam gotas na parede de um copo gelado?", Type: question.TypeOpen,
			Answer: "Condensação do vapor de água do ar.", SkillCodes: []string{"EF06CI01"}}
	}
	return out, nil
}

// A série não trata do assunto (nenhuma habilidade de Ciências do 6º ano cita
// "ciclo"): o código que a IA achou é palpite e fica como sugestão.
func TestGeneratedQuestionOffTopicSkillStaysSuggestion(t *testing.T) {
	cat, err := bncc.Load("../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	repo := memrepo.New()
	svc := questions.New(repo, offTopicAI{}, &sys.FixedClock{T: time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)}, &sys.SeqIDGen{}).
		SetCatalog(cat)
	actor := lessonplan.Actor{UserID: "usr_ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}
	got, err := svc.Generate(context.Background(), actor, questions.GenerateInput{Theme: "Ciclo da água", Subject: "Ciências", Grade: "6º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(got[0].SkillCodes) != 0 || !reflect.DeepEqual(got[0].SuggestedSkillCodes, []string{"EF06CI01"}) {
		t.Fatalf("confirmadas %v, sugeridas %v; quer EF06CI01 só como sugestão", got[0].SkillCodes, got[0].SuggestedSkillCodes)
	}
}
