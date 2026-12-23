package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// COM-003 §6: franquia esgotada → 429 ai_budget_exhausted sem chamar a IA; a
// gestão vê percentual (nunca reais); o professor não vê a franquia.
func TestAIBudgetStopsAIWhenExhausted(t *testing.T) {
	c := newAIAPI(t, nil)
	ctx := context.Background()
	budget := aibudget.New(c.repo, sys.NewClock(), func(context.Context) (int64, error) { return 600, nil }, nil)
	c.srv.SetAIBudget(budget)
	if _, err := budget.SetMonthly(ctx, "sch_a", 15_000, "op"); err != nil { // R$ 150
		t.Fatal(err)
	}
	month := aibudget.Month(time.Now())

	// R$ 120 de R$ 150: 80%, ainda gera.
	_ = c.repo.AddAIBudgetSpend(ctx, "sch_a", month, 20_000_000)
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("com 80%% = %d %s", rec.Code, rec.Body)
	}
	rec := c.doAs(http.MethodGet, "/v1/ai-budget", nil, crCoord)
	got := decode(t, rec)
	if rec.Code != http.StatusOK || got["percent"] != float64(80) || got["level"] != "warn" || got["configured"] != true {
		t.Fatalf("gestão vê = %d %v", rec.Code, got)
	}
	if strings.Contains(rec.Body.String(), "cents") {
		t.Fatalf("a escola não pode ver reais: %s", rec.Body)
	}

	// Chega a R$ 150: para.
	_ = c.repo.AddAIBudgetSpend(ctx, "sch_a", month, 5_000_000)
	calls := c.fake.GenerateCalls
	rec = c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("esgotado = %d %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)["error"].(map[string]any)
	if body["code"] != "ai_budget_exhausted" || body["retryable"] != false || c.fake.GenerateCalls != calls {
		t.Fatalf("erro = %v, chamadas à IA %d → %d", body, calls, c.fake.GenerateCalls)
	}
	if !strings.Contains(body["message"].(string), "Entre em contato com a coordenação") {
		t.Fatalf("mensagem = %v", body["message"])
	}

	// Extra liberado no mês: volta a gerar.
	if _, err := budget.ReleaseExtra(ctx, "sch_a", 5_000); err != nil {
		t.Fatal(err)
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("com extra = %d %s", rec.Code, rec.Body)
	}
}

func TestAIBudgetHiddenFromTeacher(t *testing.T) {
	c := newAIAPI(t, nil)
	c.srv.SetAIBudget(aibudget.New(c.repo, sys.NewClock(), nil, nil))
	if rec := c.do(http.MethodGet, "/v1/ai-budget", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professora vê a franquia = %d %s", rec.Code, rec.Body)
	}
}

// Sem franquia configurada a IA não é limitada e a gestão recebe configured false.
func TestAIBudgetUnconfiguredDoesNotBlock(t *testing.T) {
	c := newAIAPI(t, nil)
	c.srv.SetAIBudget(aibudget.New(c.repo, sys.NewClock(), nil, nil))
	_ = c.repo.AddAIBudgetSpend(context.Background(), "sch_a", aibudget.Month(time.Now()), 999_000_000)
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("sem franquia = %d %s", rec.Code, rec.Body)
	}
	if got := decode(t, c.doAs(http.MethodGet, "/v1/ai-budget", nil, crCoord)); got["configured"] != false {
		t.Fatalf("gestão = %v", got)
	}
}
