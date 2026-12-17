package httpapi

import (
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// Revisão da página (17/12/2026): cada resposta leva number, o número que o
// aluno viu na folha (prova embaralhada); leitura antiga, sem o número, vale
// item_index+1.
func TestPageResponseAnswerNumber(t *testing.T) {
	p := &scan.Page{Answers: []scan.Answer{
		{ItemIndex: 4, Type: question.TypeMCQ, Choice: 1, Number: 1},
		{ItemIndex: 0, Type: question.TypeMCQ, Choice: -1},
	}}
	answers := pageResponse(p)["answers"].([]map[string]any)
	if answers[0]["number"] != 1 || answers[0]["item_index"] != 4 {
		t.Fatalf("resposta embaralhada: %v", answers[0])
	}
	if answers[1]["number"] != 1 || answers[1]["item_index"] != 0 {
		t.Fatalf("leitura antiga: %v", answers[1])
	}
}
