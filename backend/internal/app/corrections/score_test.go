package corrections

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestGradeByAnswerKeyObjectiveOnlyIsFinal(t *testing.T) {
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Prompt: "Q1", Type: question.TypeMCQ, Answer: "4", Points: 2},
		{Prompt: "Q2", Type: question.TypeMCQ, Answer: "20 304", Points: 2},
		{Prompt: "Q3", Type: question.TypeTrueFalse, Answer: "true", Points: 6},
	}
	// 1 errada + 1 certa (com comentário da IA) + 1 errada = 2/10 pesos → 2.0
	got, err := gradeByAnswerKey(items, []correction.Answer{
		{ItemIndex: 0, Text: "3"},
		{ItemIndex: 1, Text: "20 304 (correto)"},
		{ItemIndex: 2, Text: "false"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.score != 2 || !got.complete {
		t.Fatalf("score=%v complete=%v, quer 2 e final; detail=%q", got.score, got.complete, got.detail)
	}
}

func TestGradeByAnswerKeyMixedIsPartialOverWholeTest(t *testing.T) {
	// C3: prova mista com a objetiva certa saía 10/10 e "corrigida". Agora a
	// objetiva soma sobre o total da prova e a correção continua pendente.
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Prompt: "Objetiva", Type: question.TypeMCQ, Answer: "1822", Points: 1},
		{Prompt: "Discursiva", Type: question.TypeOpen, Answer: "", Points: 9},
	}
	got, err := gradeByAnswerKey(items, []correction.Answer{
		{ItemIndex: 0, Text: "1822"},
		{ItemIndex: 1, Text: "qualquer texto"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.complete {
		t.Fatal("prova mista não pode sair como correção final")
	}
	if got.score != 1 {
		t.Fatalf("score = %v, quer 1 (1 de 10 pontos); detail=%q", got.score, got.detail)
	}
	if !strings.Contains(got.detail, "1 discursiva") {
		t.Errorf("detail não avisa da discursiva pendente: %q", got.detail)
	}
}

func TestGradeByAnswerKeyRejectsOpenOnly(t *testing.T) {
	// C3: prova só discursiva gravava nota 0 como final.
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Prompt: "Discursiva", Type: question.TypeOpen, Points: 10},
	}
	_, err := gradeByAnswerKey(items, []correction.Answer{{ItemIndex: 0, Text: "x"}})
	if lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("err = %v, quer validation_failed", err)
	}
}

func TestMergeGradeFeedback(t *testing.T) {
	t.Parallel()

	if got := mergeGradeFeedback("", "auto"); got != "auto" {
		t.Fatalf("empty existing = %q", got)
	}
	if got := mergeGradeFeedback("  ia  ", "auto"); got != "ia\n\nauto" {
		t.Fatalf("with existing = %q", got)
	}
}

func TestMergeGradeFeedbackReplacesPreviousSummary(t *testing.T) {
	// B5: cada clique em "Corrigir pelo gabarito" anexava o resumo de novo.
	t.Parallel()

	first := mergeGradeFeedback("Bom trabalho.", correction.AutoPrefix+": 1/2 certas. Nota 5.0/10.")
	second := mergeGradeFeedback(first, correction.AutoPrefix+": 2/2 certas. Nota 10.0/10.")
	want := "Bom trabalho.\n\n" + correction.AutoPrefix + ": 2/2 certas. Nota 10.0/10."
	if second != want {
		t.Fatalf("got %q\nwant %q", second, want)
	}
}
