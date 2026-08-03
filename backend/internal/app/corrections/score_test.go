package corrections

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

func TestScoreByAnswerKeyMatchesAutoGradeFormula(t *testing.T) {
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Prompt: "Q1", Type: question.TypeMCQ, Answer: "4", Points: 2},
		{Prompt: "Q2", Type: question.TypeMCQ, Answer: "20 304", Points: 2},
		{Prompt: "Q3", Type: question.TypeTrueFalse, Answer: "true", Points: 6},
	}
	// 1 certa + 1 certa (com comentário da IA) + 1 errada = 2/10 pesos → 2.0
	score, detail := scoreByAnswerKey(items, []correction.Answer{
		{ItemIndex: 0, Text: "3"},
		{ItemIndex: 1, Text: "20 304 (correto)"},
		{ItemIndex: 2, Text: "false"},
	})
	if score != 2 {
		t.Fatalf("score = %v, quer 2; detail=%q", score, detail)
	}
	if detail == "" {
		t.Fatal("detail vazio")
	}
}

func TestScoreByAnswerKeySkipsOpenQuestions(t *testing.T) {
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Prompt: "Objetiva", Type: question.TypeMCQ, Answer: "1822", Points: 5},
		{Prompt: "Discursiva", Type: question.TypeOpen, Answer: "cafe", Points: 5},
	}
	score, detail := scoreByAnswerKey(items, []correction.Answer{
		{ItemIndex: 0, Text: "1822"},
		{ItemIndex: 1, Text: "errado"},
	})
	// Só a objetiva (5/5) → 10; discursiva ignorada mesmo errada.
	if score != 10 {
		t.Fatalf("score = %v, quer 10; detail=%q", score, detail)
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
