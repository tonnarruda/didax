package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Consumo por escola: créditos cobrados no mês contra o custo real de cada
// escola, com o mês anterior lido da franquia gravada naquele mês.
func TestBackofficeCreditsConsumption(t *testing.T) {
	h := newBOCreditsHarness(t) // relógio em 20/11/2026
	auth := h.login(t)
	ctx := context.Background()
	for i, sc := range []struct{ id, name string }{{"sch_a", "Escola A"}, {"sch_b", "Escola B"}} {
		if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload(sc.id, sc.name, 20+i), nil, auth); rec.Code != http.StatusCreated {
			t.Fatalf("criar %s = %d %s", sc.id, rec.Code, rec.Body)
		}
		if err := h.repo.InsertUser(ctx, &domainid.User{ID: "usr_" + sc.id, Username: "p" + sc.id, Name: "Prof", Role: lessonplan.RoleProfessor, TenantID: sc.id, Status: domainid.StatusActive, CreatedAt: h.clock.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/credits", map[string]any{"credits_monthly": 100, "credits_mode": "ativo"}, nil, auth); rec.Code != http.StatusOK {
		t.Fatalf("configurar = %d %s", rec.Code, rec.Body)
	}
	call := func(tenant string, f usage.Feature, cost int64) {
		t.Helper()
		if err := h.repo.RecordAICall(ctx, ports.AICall{TenantID: tenant, UserID: "usr_" + tenant, Feature: f, Model: "claude-sonnet-5", OK: true, At: h.clock.Now(), CostMicroUSD: cost, Priced: true}); err != nil {
			t.Fatal(err)
		}
	}

	// Escola A: 10 planos (60 créditos), um devolvido: 54 cobrados.
	var last appcredits.Reservation
	for i := 0; i < 10; i++ {
		res, err := h.credits.Reserve(ctx, appcredits.ReserveInput{TenantID: "sch_a", UserID: "usr_sch_a", Feature: usage.FeaturePlanGenerate, Key: "a" + string(rune('a'+i))})
		if err != nil {
			t.Fatal(err)
		}
		last = res
		call("sch_a", usage.FeaturePlanGenerate, 45_000)
	}
	if err := h.credits.Refund(ctx, last, last.Credits, ""); err != nil {
		t.Fatal(err)
	}
	call("sch_a", usage.FeatureChat, 30_000)
	// Escola B: modo sombra sem franquia: 6 créditos de excedente, US$ 0,40.
	if _, err := h.credits.Reserve(ctx, appcredits.ReserveInput{TenantID: "sch_b", UserID: "usr_sch_b", Feature: usage.FeaturePlanGenerate, Key: "b1"}); err != nil {
		t.Fatal(err)
	}
	call("sch_b", usage.FeaturePlanGenerate, 400_000)
	// Escola A ganha um pacote depois do uso: não consome, só entra como extra.
	grant := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools/sch_a/credits/grants", map[string]any{"package": "m", "reason": "pacote_vendido"}, nil, auth)
	if grant.Code != http.StatusCreated {
		t.Fatalf("pacote = %d %s", grant.Code, grant.Body)
	}
	pkg := decodeMap(t, grant)["credits"].(float64)

	get := func(query string, want int) map[string]any {
		t.Helper()
		rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/consumption"+query, nil, nil, auth)
		if rec.Code != want {
			t.Fatalf("consumo%s = %d %s", query, rec.Code, rec.Body)
		}
		if want != http.StatusOK {
			return nil
		}
		return decodeMap(t, rec)
	}
	school := func(body map[string]any, id string) map[string]any {
		t.Helper()
		for _, s := range body["schools"].([]any) {
			if m := s.(map[string]any); m["school_id"] == id {
				return m
			}
		}
		t.Fatalf("escola %s ausente: %v", id, body["schools"])
		return nil
	}

	nov := get("", http.StatusOK)
	if nov["period"] != "2026-11" || nov["current"] != true || nov["cost_micro_usd"] != 880_000.0 || nov["credits"] != 60.0 || nov["spent_7d_micro_usd"] != 880_000.0 {
		t.Fatalf("totais de novembro = %v", nov)
	}
	if first := nov["schools"].([]any)[0].(map[string]any); first["school_id"] != "sch_a" {
		t.Fatalf("ordem (maior custo primeiro) = %v", nov["schools"])
	}
	// A: US$ 0,48 ÷ 54 = US$ 0,0089 por crédito (entre US$ 0,0045 e US$ 0,009: sem sinal); maior custo em planos.
	a := school(nov, "sch_a")
	if a["allowance"] != 100.0 || a["used"] != 54.0 || a["percent"] != 54.0 || a["available"] != 46+pkg || a["extra_credits"] != pkg || a["extra_remaining"] != pkg || a["credits"] != 54.0 || a["cost_micro_usd"] != 480_000.0 ||
		a["micro_usd_per_credit"] != 8888.0 || a["flag"] != "" || a["top_feature"] != "plano_gerar" || a["top_cost_micro_usd"] != 450_000.0 || a["mode"] != "ativo" {
		t.Fatalf("escola A = %v", a)
	}
	// B: US$ 0,40 ÷ 6 = US$ 0,067 por crédito (prejuízo), tudo excedente.
	b := school(nov, "sch_b")
	if b["allowance"] != 0.0 || b["credits"] != 6.0 || b["overage"] != 6.0 || b["micro_usd_per_credit"] != 66_666.0 || b["flag"] != "prejuizo" || b["mode"] != "sombra" {
		t.Fatalf("escola B = %v", b)
	}

	// Dezembro: só uma chamada sem crédito cobrado.
	h.clock.T = time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC)
	auth = h.login(t) // a sessão de novembro venceu
	call("sch_a", usage.FeatureChat, 100_000)
	dec := get("", http.StatusOK)
	if a := school(dec, "sch_a"); dec["period"] != "2026-12" || a["cost_micro_usd"] != 100_000.0 || a["credits"] != 0.0 || a["flag"] != "sem_cobranca" || a["used"] != 0.0 {
		t.Fatalf("dezembro = %v", a)
	}
	if p := dec["periods"].([]any); len(p) != 12 || p[0] != "2026-12" || p[1] != "2026-11" {
		t.Fatalf("meses = %v", p)
	}

	// Novembro depois de virar o mês: franquia gravada naquele mês, sem o gasto
	// de dezembro na escola; o ritmo de 7 dias continua sendo o de hoje.
	nov = get("?period=2026-11", http.StatusOK)
	if a := school(nov, "sch_a"); nov["current"] != false || a["allowance"] != 100.0 || a["used"] != 54.0 || a["available"] != 0.0 || a["extra_credits"] != 0.0 || a["cost_micro_usd"] != 480_000.0 || nov["spent_7d_micro_usd"] != 100_000.0 {
		t.Fatalf("novembro no histórico = %v / %v", nov, a)
	}

	// Falsificação: mês fora da janela, mês futuro e formato inválido.
	for _, q := range []string{"?period=2025-11", "?period=2027-01", "?period=novembro"} {
		get(q, http.StatusUnprocessableEntity)
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/consumption", nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de escola = %d", rec.Code)
	}
}
