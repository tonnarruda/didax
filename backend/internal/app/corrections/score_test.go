package corrections

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func TestOpenItemsToGradeSkipsBlankAndObjective(t *testing.T) {
	// Só discursiva respondida vai para a IA: em branco vale 0 sem chamada e
	// sem cobrança.
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Prompt: "Objetiva", Type: question.TypeMCQ, Answer: "a", Points: 2},
		{Prompt: "Explique", Type: question.TypeOpen, Answer: "fotossíntese", Points: 4},
		{Prompt: "Cite", Type: question.TypeOpen, Answer: "x", Points: 4},
		{Prompt: "Sem peso", Type: question.TypeOpen, Answer: "y"},
	}
	got := openItemsToGrade(items, []correction.Answer{
		{ItemIndex: 0, Text: "a"},
		{ItemIndex: 1, Text: "  a planta faz o próprio alimento  "},
		{ItemIndex: 2, Text: "   "},
		{ItemIndex: 3, Text: "algo"},
	})
	if len(got) != 2 || got[0].ItemIndex != 1 || got[0].StudentAnswer != "a planta faz o próprio alimento" ||
		got[0].Answer != "fotossíntese" || got[0].Points != 4 || got[1].ItemIndex != 3 || got[1].Points != 1 {
		t.Fatalf("openItemsToGrade = %+v", got)
	}
}

func TestOpenPointsForDropsUnknownIndexAndZeroesBlank(t *testing.T) {
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Type: question.TypeMCQ, Answer: "a", Points: 2},
		{Type: question.TypeOpen, Points: 4},
		{Type: question.TypeOpen, Points: 4},
		{Type: question.TypeOpen, Points: 2},
	}
	sent := []ports.OpenGradeItem{{ItemIndex: 1}, {ItemIndex: 3}}
	// A IA pontuou a 1, esqueceu a 3 e inventou a 0 (objetiva) e a 2 (em branco).
	got := openPointsFor(items, sent, map[int]float64{0: 2, 1: 3, 2: 4})
	if len(got) != 2 || got[1] != 3 || got[2] != 0 {
		t.Fatalf("openPointsFor = %v, quer {1:3, 2:0} (3 sem pontuação, 0 e 2 descartados da IA)", got)
	}
	if _, ok := got[3]; ok {
		t.Fatal("discursiva respondida sem pontuação da IA não pode virar 0 silencioso")
	}
}

func TestHasAutoSummary(t *testing.T) {
	t.Parallel()

	if !hasAutoSummary("Muito bem!\n\nCorreção automática: objetivas 1/1. Nota 10/10.") {
		t.Fatal("parágrafo automático não reconhecido")
	}
	if hasAutoSummary("Muito bem! A correção automática ajudou.") {
		t.Fatal("texto livre do professor confundido com o resumo")
	}
}

func TestValidateOpenPoints(t *testing.T) {
	t.Parallel()

	items := []assessment.AssessmentItem{
		{Type: question.TypeTrueFalse, Answer: "true", Points: 1},
		{Type: question.TypeOpen, Points: 2},
		{Type: question.TypeOpen}, // peso 0 conta como 1
	}
	cases := []struct {
		name string
		open map[int]float64
		ok   bool
	}{
		{"todas as discursivas dentro do peso", map[int]float64{1: 2, 2: 0.5}, true},
		{"falta uma discursiva", map[int]float64{1: 2}, false},
		{"acima do peso", map[int]float64{1: 2.5, 2: 0}, false},
		{"negativo", map[int]float64{1: -0.1, 2: 0}, false},
		{"peso 0 aceita até 1", map[int]float64{1: 0, 2: 1.5}, false},
		{"pontos para objetiva", map[int]float64{0: 1, 1: 1, 2: 1}, false},
		{"índice fora da prova", map[int]float64{1: 1, 2: 1, 9: 1}, false},
	}
	for _, tc := range cases {
		err := validateOpenPoints(items, tc.open)
		if (err == nil) != tc.ok {
			t.Errorf("%s: err = %v, quer ok=%v", tc.name, err, tc.ok)
		}
	}
}

func TestAutoGradeBlock(t *testing.T) {
	t.Parallel()

	mcq := assessment.AssessmentItem{Prompt: "O", Type: question.TypeMCQ, Answer: "a", Points: 5}
	tf := assessment.AssessmentItem{Prompt: "V", Type: question.TypeTrueFalse, Answer: "true", Points: 5}
	open := assessment.AssessmentItem{Prompt: "D", Type: question.TypeOpen, Points: 5}
	cases := []struct {
		name   string
		items  []assessment.AssessmentItem
		status correction.Status
		want   lessonplan.Code // "" = liberado
	}{
		{"mista pendente: primeira correção, nota parcial", []assessment.AssessmentItem{mcq, open}, correction.StatusPending, ""},
		{"mista corrigida (REG-02)", []assessment.AssessmentItem{mcq, tf, open}, correction.StatusGraded, lessonplan.CodeConflict},
		{"só objetiva corrigida: pode refazer", []assessment.AssessmentItem{mcq, tf}, correction.StatusGraded, ""},
		{"só discursiva pendente: a IA pontua", []assessment.AssessmentItem{open}, correction.StatusPending, ""},
		{"só discursiva corrigida (REG-02)", []assessment.AssessmentItem{open}, correction.StatusGraded, lessonplan.CodeConflict},
		{"prova sem questão", nil, correction.StatusPending, lessonplan.CodeValidation},
	}
	for _, tc := range cases {
		err := autoGradeBlock(tc.items, tc.status)
		got := lessonplan.Code("")
		if err != nil {
			got = lessonplan.CodeOf(err)
		}
		if got != tc.want {
			t.Errorf("%s: code=%q, quer %q (err=%v)", tc.name, got, tc.want, err)
		}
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
