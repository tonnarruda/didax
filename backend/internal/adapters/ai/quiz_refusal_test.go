package ai

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai/llm"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// streamRefusal é a recusa dos classificadores: HTTP 200, stop_reason
// "refusal" e a categoria em stop_details, no meio da emissão.
func streamRefusal(w http.ResponseWriter, toolName, category string) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	writeSSE(w, "message_start", `{"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","content":[],"model":"claude-haiku-5-5","stop_reason":null,"usage":{"input_tokens":10,"output_tokens":0}}}`)
	writeSSE(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_test","name":"`+toolName+`","input":{}}}`)
	writeSSE(w, "content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"respostas\":["}}`)
	writeSSE(w, "content_block_stop", `{"type":"content_block_stop","index":0}`)
	writeSSE(w, "message_delta", `{"type":"message_delta","delta":{"stop_reason":"refusal","stop_sequence":null,"stop_details":{"type":"refusal","category":"`+category+`","explanation":null}},"usage":{"output_tokens":195}}`)
	writeSSE(w, "message_stop", `{"type":"message_stop"}`)
}

func reviewOK(w http.ResponseWriter) {
	streamToolUse(w, "revisar_respostas", `{"respostas":[{"n":1,"conta":"-2 × (-5) = 10","resposta":"10"}]}`, "tool_use")
}

func wrongInteger() map[string]any {
	return map[string]any{"type": "quiz", "prompt": "Qual é o valor de -2 × (3 − 8)?", "choices": []string{"-10", "-11", "10", "-5"}, "correct": 0, "skill_codes": []string{}}
}

// A revisão do gabarito recusada uma vez é repetida; a segunda conferência
// corrige a alternativa. A recusa fica no registro com a categoria.
func TestClaudeHTTP_GenerateQuizReviewRetriesRefusal(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(wrongInteger()), "tool_use") },
		func(w http.ResponseWriter) { streamRefusal(w, "revisar_respostas", "general_harms") },
		reviewOK,
	)
	rec := &callLog{}
	c := testClaude(t, srv.URL, 0).SetUsageRecorder(rec, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", Feature: usage.FeatureQuiz})
	got, err := c.GenerateQuiz(ctx, ports.QuizGeneration{Theme: "Inteiros", Grade: "7º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 3 || got.Questions[0].Correct != 2 {
		t.Fatalf("chamadas %d (quer 3), correta %d (quer 2)", len(*reqs), got.Questions[0].Correct)
	}
	if len(rec.calls) != 3 {
		t.Fatalf("registros %d", len(rec.calls))
	}
	refused := rec.calls[1]
	if refused.OK || refused.StopReason != "refusal" || refused.RefusalCategory != "general_harms" {
		t.Fatalf("recusa registrada = %+v", refused)
	}
	if ok := rec.calls[2]; !ok.OK || ok.StopReason != "tool_use" || ok.RefusalCategory != "" {
		t.Fatalf("2ª revisão registrada = %+v", ok)
	}
}

// Recusada duas vezes, a revisão desiste: o quiz segue como veio, sem
// terceira tentativa.
func TestClaudeHTTP_GenerateQuizReviewRefusedTwice(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(wrongInteger()), "tool_use") },
		func(w http.ResponseWriter) { streamRefusal(w, "revisar_respostas", "general_harms") },
		func(w http.ResponseWriter) { streamRefusal(w, "revisar_respostas", "general_harms") },
		reviewOK,
	)
	got, err := testClaude(t, srv.URL, 0).GenerateQuiz(context.Background(), ports.QuizGeneration{Theme: "Inteiros", Grade: "7º ano", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 3 || got.Questions[0].Correct != 0 {
		t.Fatalf("chamadas %d (quer 3), correta %d (quer 0, como veio)", len(*reqs), got.Questions[0].Correct)
	}
}

// Outra falha da revisão (aqui, truncamento) não ganha nova tentativa: só a
// recusa é repetida.
func TestClaudeHTTP_GenerateQuizReviewNoRetryOnOtherFailure(t *testing.T) {
	t.Parallel()
	srv, reqs := scriptedServer(t,
		func(w http.ResponseWriter) { streamToolUse(w, quizToolName, quizJSON(wrongInteger()), "tool_use") },
		func(w http.ResponseWriter) {
			streamToolUse(w, "revisar_respostas", `{"respostas":[]}`, "max_tokens")
		},
		reviewOK,
	)
	if _, err := testClaude(t, srv.URL, 0).GenerateQuiz(context.Background(), ports.QuizGeneration{Theme: "Inteiros", Grade: "7º ano", Count: 1}); err != nil {
		t.Fatal(err)
	}
	if len(*reqs) != 2 {
		t.Fatalf("chamadas %d (quer 2)", len(*reqs))
	}
}

// A recusa sai do provedor como ErrRefused, com a categoria na resposta e na
// mensagem do erro (é o que aparece no log).
func TestAnthropicRefusalCarriesCategory(t *testing.T) {
	t.Parallel()
	srv, _ := scriptedServer(t, func(w http.ResponseWriter) { streamRefusal(w, "revisar_respostas", "cyber") })
	c := testClaude(t, srv.URL, 0)
	_, err := c.callTool(context.Background(), quizAnswersTask, "x", "revisar_respostas", "d", quizAnswersInputSchema())
	if !errors.Is(err, llm.ErrRefused) {
		t.Fatalf("erro = %v, queria ErrRefused", err)
	}
	if want := "categoria cyber"; !strings.Contains(err.Error(), want) {
		t.Fatalf("erro = %q, sem %q", err, want)
	}
}
