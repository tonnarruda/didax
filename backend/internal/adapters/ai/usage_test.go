package ai

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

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
	tasks := []taskPrompt{planGenerateTask, planTransformTask, planAnnualTask, planAnnualReview, planSequenceTask, planClarifyTask, chatTask, questionsTask, scanGradeTask, materialsTask, feedbackTask}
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
