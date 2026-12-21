package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func aiConfigHarness(t *testing.T) (*boHarness, string) {
	t.Helper()
	h := newBOHarness(t)
	if err := h.svc.EnsureModelPriceSeed(context.Background()); err != nil {
		t.Fatal(err)
	}
	h.svc.SetAIOptions([]string{"feedback", "chat-tuco"}, []string{"anthropic", "outro"})
	h.server.SetAICatalog(httpapi.AICatalogInfo{
		DefaultProvider: "anthropic", DefaultModel: "claude-sonnet-5",
		Tasks: []httpapi.AITaskModelInfo{{Task: "feedback", Model: "claude-haiku-5-5"}, {Task: "chat-tuco", Model: "claude-sonnet-5", Default: true}},
	})
	return h, h.login(t)
}

func brToday(h *boHarness) string {
	return h.clock.T.In(time.FixedZone("BRT", -3*3600)).Format("2006-01-02")
}

// DIDAX-RF-001: preços por provedor e modelo, com vigência, só para provedor configurado.
func TestBackofficeModelPrices(t *testing.T) {
	h, super := aiConfigHarness(t)
	m := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/prices", nil, nil, super))
	if len(m["current"].([]any)) < 10 {
		t.Fatalf("semente do código não carregou: %v", m["current"])
	}
	body := map[string]any{"provider": "outro", "model": "modelo-x", "rates": map[string]any{"input": 1, "output": 4, "cache_read": 0.1, "cache_write": 1.25}, "valid_from": brToday(h), "note": "lista oficial"}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/ai/prices", body, nil, super); rec.Code != http.StatusCreated {
		t.Fatalf("cadastrar preço = %d %s", rec.Code, rec.Body)
	}
	unknown := map[string]any{"provider": "nao-configurado", "model": "m", "rates": map[string]any{"input": 1, "output": 1}, "valid_from": brToday(h)}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/ai/prices", unknown, nil, super); rec.Code == http.StatusCreated {
		t.Fatal("aceitou provedor não configurado")
	}
	past := map[string]any{"provider": "outro", "model": "m", "rates": map[string]any{"input": 1, "output": 1}, "valid_from": "2020-01-01"}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/ai/prices", past, nil, super); rec.Code == http.StatusCreated {
		t.Fatal("aceitou vigência no passado")
	}
	list, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Action: operator.ActionModelPrice})
	if len(list) != 1 || list[0].Target != "outro/modelo-x" {
		t.Fatalf("auditoria do preço = %+v", list)
	}
}

// DIDAX-RF-001: provedor e modelo por funcionalidade, versionado, com trava de versão.
func TestBackofficeAIRoutes(t *testing.T) {
	h, super := aiConfigHarness(t)
	put := func(base int, task, provider, model, note string) (int, map[string]any) {
		rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/ai/routes", map[string]any{
			"base_version": base, "note": note,
			"routes": []map[string]string{{"task": task, "provider": provider, "model": model}},
		}, nil, super)
		var m map[string]any
		if rec.Code == http.StatusOK {
			m = decodeMap(t, rec)
		}
		return rec.Code, m
	}
	if code, _ := put(0, "inexistente", "anthropic", "claude-haiku-5-5", "x"); code == http.StatusOK {
		t.Fatal("aceitou tarefa desconhecida")
	}
	if code, _ := put(0, "feedback", "anthropic", "modelo-sem-preco", "x"); code == http.StatusOK {
		t.Fatal("aceitou modelo sem preço")
	}
	if code, _ := put(0, "feedback", "anthropic", "claude-haiku-5-5", ""); code == http.StatusOK {
		t.Fatal("aceitou sem motivo")
	}
	code, m := put(0, "feedback", "anthropic", "claude-sonnet-5-5", "testar qualidade")
	if code != http.StatusOK || m["version"].(float64) != 1 {
		t.Fatalf("salvar = %d %v", code, m)
	}
	if code, _ := put(0, "feedback", "anthropic", "claude-haiku-5-5", "versão velha"); code != http.StatusConflict {
		t.Fatalf("versão desatualizada = %d, queria 409", code)
	}

	got := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/routes", nil, nil, super))
	cur := got["current"].(map[string]any)
	if cur["version"].(float64) != 1 || len(got["history"].([]any)) != 1 {
		t.Fatalf("rotas = %v", got)
	}
	cat := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/catalog", nil, nil, super))
	for _, x := range cat["tasks"].([]any) {
		task := x.(map[string]any)
		if task["task"] == "feedback" && (task["model"] != "claude-sonnet-5-5" || task["routed"] != true) {
			t.Fatalf("catálogo não mostra a rota: %v", task)
		}
	}
	audit, _ := h.repo.ListAudit(context.Background(), ports.AuditFilter{Action: operator.ActionAIRoutes})
	if len(audit) != 1 || audit[0].Detail != "feedback: padrão → anthropic/claude-sonnet-5-5" {
		t.Fatalf("auditoria = %+v", audit)
	}
	fin := h.loginAs(t, "fin@didax.com.br", operator.RoleFinance)
	// §3.2: Financeiro consulta provedores, mas não altera rotas.
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/ai/routes", nil, nil, fin); rec.Code != http.StatusOK {
		t.Fatalf("financeiro consultando rotas = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/ai/routes", map[string]any{}, nil, fin); rec.Code != http.StatusForbidden {
		t.Fatalf("financeiro alterando rotas = %d", rec.Code)
	}
}
