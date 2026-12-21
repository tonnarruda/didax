package ai

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// BO-15: cada chamada real ao modelo é contada com a escola, o usuário e a
// funcionalidade marcados pela rota, com tokens e custo, inclusive as que falham.
func TestClaudeRecordsEachModelCall(t *testing.T) {
	t.Parallel()

	var fail atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail.Load() {
			streamTextOnly(w, "max_tokens")
			return
		}
		streamToolUse(w, "emitir_feedback", `{"feedback":"ok"}`, "tool_use")
	}))
	defer srv.Close()

	repo := memrepo.New()
	c := testClaude(t, srv.URL, 0).SetUsageRecorder(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	task := taskPrompt{name: "feedback", system: "s", model: "claude-haiku-5-5"}

	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", UserID: "usr_prof", Feature: usage.FeatureFeedback})
	if _, err := c.callTool(ctx, task, "u", "emitir_feedback", "d", feedbackInputSchema()); err != nil {
		t.Fatal(err)
	}
	fail.Store(true)
	if _, err := c.callTool(ctx, task, "u", "emitir_feedback", "d", feedbackInputSchema()); err == nil {
		t.Fatal("esperava erro de max_tokens")
	}
	// Sem marca de rota: conta como desconhecida, para aparecer no painel.
	fail.Store(false)
	if _, err := c.callTool(context.Background(), task, "u", "emitir_feedback", "d", feedbackInputSchema()); err != nil {
		t.Fatal(err)
	}

	got, _ := repo.AIUsageSince(context.Background(), "2000-01-01")
	if len(got) != 2 {
		t.Fatalf("registros = %+v", got)
	}
	byFeature := map[usage.Feature]int{}
	for _, g := range got {
		byFeature[g.Feature] = g.Count
		if g.Feature != usage.FeatureFeedback {
			continue
		}
		if g.TenantID != "sch_a" || g.UserID != "usr_prof" || g.Count != 2 || g.Errors != 1 || g.Model != "claude-haiku-5-5" {
			t.Fatalf("feedback = %+v", g)
		}
		// Sucesso: 10 de entrada + 50 de saída. Falha por max_tokens: 10 + 5,
		// cobrada mesmo sem resultado.
		if g.Tokens != (usage.Tokens{Input: 20, Output: 55}) {
			t.Fatalf("tokens = %+v", g.Tokens)
		}
		// Haiku 5.5: US$ 0,10 e 0,50 por MTok = 0,1 e 0,5 µUS$ por token.
		// 10*0,1 + 50*0,5 = 26; 10*0,1 + 5*0,5 = 3,5 -> 4 (arredonda por chamada).
		if g.CostMicroUSD != 30 || g.Unpriced != 0 {
			t.Fatalf("custo = %d, sem preço = %d", g.CostMicroUSD, g.Unpriced)
		}
	}
	if byFeature[usage.FeatureUnknown] != 1 {
		t.Fatalf("sem origem = %+v", got)
	}
}

// Modelo fora da tabela: a chamada é contada como sem preço, não como grátis.
func TestClaudeFlagsModelWithoutPrice(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streamToolUse(w, "emitir_feedback", `{"feedback":"ok"}`, "tool_use")
	}))
	defer srv.Close()

	repo := memrepo.New()
	c := testClaude(t, srv.URL, 0).SetUsageRecorder(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	task := taskPrompt{name: "feedback", system: "s", model: "modelo-sem-preco"}
	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", UserID: "usr_prof", Feature: usage.FeatureFeedback})
	if _, err := c.callTool(ctx, task, "u", "emitir_feedback", "d", feedbackInputSchema()); err != nil {
		t.Fatal(err)
	}

	got, _ := repo.AIUsageSince(context.Background(), "2000-01-01")
	if len(got) != 1 || got[0].Unpriced != 1 || got[0].CostMicroUSD != 0 || got[0].Tokens.Output != 50 {
		t.Fatalf("registros = %+v", got)
	}
}

// Todo modelo escolhido no cabeçalho de um prompt, e o padrão de AI_MODEL,
// precisa estar na tabela de preços: senão o painel subestima o gasto.
func TestTaskModelsArePriced(t *testing.T) {
	t.Parallel()
	tasks := []taskPrompt{planGenerateTask, planTransformTask, planAnnualTask, planAnnualReview, planSequenceTask, planClarifyTask, chatTask, questionsTask, openGradeTask, materialsTask, feedbackTask}
	models := []string{"claude-sonnet-5"} // padrão de AI_MODEL em config.go
	for _, task := range tasks {
		if task.model != "" {
			models = append(models, task.model)
		}
	}
	for _, m := range models {
		if _, ok := usage.CostMicroUSD(m, usage.Tokens{Input: 1}); !ok {
			t.Errorf("modelo %q sem preço em domain/usage/pricing.go", m)
		}
	}
}

// Stream cortado antes do message_delta: a Anthropic cobra a saída já gerada,
// mas o uso que chegou só tem a do message_start. A chamada entra no saldo com
// a saída estimada pelos bytes recebidos e marcada como parcial.
func TestClaudeEstimatesOutputOfCutStream(t *testing.T) {
	t.Parallel()

	text := strings.Repeat("a", 300) // 300 bytes = 100 tokens estimados
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		writeSSE(w, "message_start", `{"type":"message_start","message":{"id":"msg_test","type":"message","role":"assistant","content":[],"model":"claude-haiku-5-5","stop_reason":null,"usage":{"input_tokens":10,"output_tokens":1}}}`)
		writeSSE(w, "content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
		writeSSE(w, "content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, text))
		w.(http.Flusher).Flush()
		// Corta a conexão no meio, sem message_delta nem message_stop.
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			conn.Close()
		}
	}))
	defer srv.Close()

	repo := memrepo.New()
	c := testClaude(t, srv.URL, 0).SetUsageRecorder(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	task := taskPrompt{name: "feedback", system: "s", model: "claude-haiku-5-5"}
	ctx := usage.WithOrigin(context.Background(), usage.Origin{TenantID: "sch_a", Feature: usage.FeatureFeedback})
	if _, err := c.callTool(ctx, task, "u", "emitir_feedback", "d", feedbackInputSchema()); err == nil {
		t.Fatal("esperava erro com o stream cortado")
	}

	got, _ := repo.AIUsageSince(context.Background(), "2000-01-01")
	if len(got) != 1 || got[0].Tokens != (usage.Tokens{Input: 10, Output: 100}) {
		t.Fatalf("registros = %+v", got)
	}
	cost, _ := repo.AICostSince(context.Background(), time.Time{})
	// Haiku 5.5: 10*0,1 + 100*0,5 = 51 µUS$.
	if cost.Calls != 1 || cost.Partial != 1 || cost.CostMicroUSD != 51 {
		t.Fatalf("custo = %+v", cost)
	}
}

// Chamada que terminou normalmente (com message_delta) não é estimada, mesmo
// que tenha falhado por max_tokens: o uso informado já é o final.
func TestClaudeDoesNotEstimateFinishedStream(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streamTextOnly(w, "max_tokens")
	}))
	defer srv.Close()

	repo := memrepo.New()
	c := testClaude(t, srv.URL, 0).SetUsageRecorder(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	task := taskPrompt{name: "feedback", system: "s", model: "claude-haiku-5-5"}
	if _, err := c.callTool(context.Background(), task, "u", "emitir_feedback", "d", feedbackInputSchema()); err == nil {
		t.Fatal("esperava erro de max_tokens")
	}
	cost, _ := repo.AICostSince(context.Background(), time.Time{})
	if cost.Calls != 1 || cost.Partial != 0 {
		t.Fatalf("custo = %+v", cost)
	}
}
