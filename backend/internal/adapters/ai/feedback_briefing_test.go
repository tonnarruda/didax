package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// QA HAIKU-PROMPTS R1/R2: com ItemIndex base 0, o feedback citava "questão 16"
// para a Questão 17 da tela. O modelo agora recebe o número da tela.
func TestSuggestFeedbackSendsScreenNumbering(t *testing.T) {
	srv, reqs := scriptedServer(t, func(w http.ResponseWriter) {
		streamToolUse(w, "emitir_feedback", `{"feedback":"ok"}`, "tool_use")
	})
	c := testClaude(t, srv.URL, 0)
	_, err := c.SuggestFeedback(context.Background(), ports.FeedbackInput{
		StudentName: "Aluno",
		Answers: []correction.Answer{
			{ItemIndex: 19, Text: ""},
			{ItemIndex: 16, Text: "3 x 12,50 = 37,50"},
			{ItemIndex: 0, Text: "623"},
		},
	})
	if err != nil {
		t.Fatalf("SuggestFeedback: %v", err)
	}
	var block struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal((*reqs)[0].Messages[0].Content[0], &block); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`{"questao":1,"resposta":"623"}`,
		`{"questao":17,"resposta":"3 x 12,50 = 37,50"}`,
		`{"questao":20,"resposta":""}`,
	} {
		if !strings.Contains(block.Text, want) {
			t.Errorf("briefing sem %s:\n%s", want, block.Text)
		}
	}
	for _, banned := range []string{"ItemIndex", "StudentName", "Aluno"} {
		if strings.Contains(block.Text, banned) {
			t.Errorf("briefing ainda leva %q:\n%s", banned, block.Text)
		}
	}
	// Em ordem de questão, como o aluno vê a prova.
	if i1, i17 := strings.Index(block.Text, `"questao":1,`), strings.Index(block.Text, `"questao":17,`); i1 > i17 {
		t.Errorf("respostas fora de ordem:\n%s", block.Text)
	}
}
