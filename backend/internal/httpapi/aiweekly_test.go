package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// D-21: ações de IA por turma por semana × turmas do professor (mínimo 1).
// Passou do limite, 429 ai_weekly_limit sem chamar a IA; ação que falhou
// não conta.
func TestWeeklyAILimit(t *testing.T) {
	c := newAIAPI(t, nil)
	c.srv.SetWeeklyAIActions(c.repo, func(context.Context) int { return 2 })

	// Professora sem turma: piso de 1 turma = 2 ações.
	for i := 0; i < 2; i++ {
		if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
			t.Fatalf("geração %d = %d %s", i+1, rec.Code, rec.Body)
		}
	}
	rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3ª geração = %d %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)["error"].(map[string]any)
	if body["code"] != "ai_weekly_limit" || body["retryable"] != false || c.fake.GenerateCalls != 2 {
		t.Fatalf("erro = %v, chamadas à IA %d", body, c.fake.GenerateCalls)
	}
}

func TestWeeklyAILimitUndoesFailedAction(t *testing.T) {
	c := newAIAPI(t, nil)
	c.srv.SetWeeklyAIActions(c.repo, func(context.Context) int { return 1 })
	c.fake.Err = errors.New("anthropic fora")
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code < 500 {
		t.Fatalf("falha da IA = %d", rec.Code)
	}
	c.fake.Err = nil
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
		t.Fatalf("depois da falha devolvida = %d %s", rec.Code, rec.Body)
	}
}

// Cada turma do professor soma o mesmo número de ações.
func TestWeeklyAILimitScalesWithClasses(t *testing.T) {
	c := newAIAPI(t, func(repo *memrepo.Repo, _ *sys.FixedClock, _ *httpapi.Deps) {})
	c.srv.SetWeeklyAIActions(c.repo, func(context.Context) int { return 1 })
	for _, name := range []string{"7º A", "7º B"} {
		if rec := c.do(http.MethodPost, "/v1/classes", map[string]any{"name": name, "grade": "7º ano"}); rec.Code != http.StatusCreated {
			t.Fatalf("turma = %d %s", rec.Code, rec.Body)
		}
	}
	for i := 0; i < 2; i++ {
		if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusCreated {
			t.Fatalf("geração %d com 2 turmas = %d %s", i+1, rec.Code, rec.Body)
		}
	}
	if rec := c.do(http.MethodPost, "/v1/lesson-plans/generate", planBody); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("3ª geração com 2 turmas × 1 = %d", rec.Code)
	}
}
