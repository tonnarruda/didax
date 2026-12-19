package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-022 UJ-02, UJ-03: custo real do mês por pessoa e por escola, alerta
// acima do limite (padrão US$ 15, configurável e auditado) e CSV.
func TestFairUse(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_f", "Escola F", 31), nil, op)
	// Professor entra pelo convite da escola (SPEC-025 PF).
	adm := lessonplan.Actor{UserID: "usr_adm_f", Name: "Adm", Role: lessonplan.RoleAdmin, TenantID: "sch_f"}
	for _, u := range [][2]string{{"Prof Caro", "prof.caro@escola.com.br"}, {"Prof Leve", "prof.leve@escola.com.br"}} {
		if _, err := h.svc.InviteTeacher(t.Context(), adm, u[0], u[1]); err != nil {
			t.Fatalf("convite %s: %v", u[0], err)
		}
	}
	ids := map[string]string{}
	users, _ := h.repo.ListUsersByTenant(t.Context(), "sch_f")
	for _, u := range users {
		ids[u.Name] = u.ID
	}
	now := time.Now().UTC()
	record := func(user string, f usage.Feature, micro int64) {
		t.Helper()
		if err := h.repo.RecordAICall(t.Context(), ports.AICall{TenantID: "sch_f", UserID: user, Feature: f, Model: "claude-sonnet-5-5",
			OK: true, At: now, CostMicroUSD: micro, Priced: true}); err != nil {
			t.Fatal(err)
		}
	}
	record(ids["Prof Caro"], usage.FeaturePlanGenerate, 12_000_000)
	record(ids["Prof Caro"], usage.FeatureQuestions, 4_500_000)
	record(ids["Prof Leve"], usage.FeaturePlanGenerate, 2_000_000)

	rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/fair-use", nil, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("uso justo = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	if body["threshold_micro_usd"] != float64(15_000_000) {
		t.Fatalf("limite padrão = %v", body["threshold_micro_usd"])
	}
	people := fairUseList(body["people"])
	if len(people) != 2 {
		t.Fatalf("pessoas = %v", people)
	}
	top := people[0].(map[string]any)
	if top["name"] != "Prof Caro" || top["over"] != true || top["cost_micro_usd"] != float64(16_500_000) || top["role"] != "professor" {
		t.Fatalf("mais caro = %v", top)
	}
	feats := fairUseList(top["features"])
	if len(feats) != 2 || feats[0].(map[string]any)["feature"] != string(usage.FeaturePlanGenerate) {
		t.Fatalf("custo por funcionalidade = %v", feats)
	}
	if people[1].(map[string]any)["over"] != false {
		t.Fatalf("Prof Leve acima do limite: %v", people[1])
	}
	sc := fairUseList(body["schools"])[0].(map[string]any)
	if sc["school_name"] != "Escola F" || sc["cost_micro_usd"] != float64(18_500_000) || sc["over"] != float64(1) {
		t.Fatalf("escola = %v", sc)
	}

	// Limite configurável, com auditoria; inválido é 422.
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/fair-use/threshold", map[string]any{"threshold_usd": 0.5}, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("limite abaixo de US$ 1 = %d", rec.Code)
	}
	rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/fair-use/threshold", map[string]any{"threshold_usd": 20}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("limite 20 = %d %s", rec.Code, rec.Body)
	}
	if p := fairUseList(decodeMap(t, rec)["people"])[0].(map[string]any); p["over"] != false {
		t.Fatalf("com limite 20, ainda acima: %v", p)
	}
	entries, _ := h.repo.ListAudit(t.Context(), ports.AuditFilter{})
	found := false
	for _, e := range entries {
		found = found || (e.Action == operator.ActionFairUseLimit && e.Detail == "alerta de uso justo: US$ 15,00 → US$ 20,00 por mês")
	}
	if !found {
		t.Fatal("troca do limite sem auditoria")
	}

	// CSV do mês (UJ-03): escola e pessoa, `;`, decimal com vírgula.
	csv := doJSON(h.handler, http.MethodGet, "/v1/backoffice/fair-use.csv", nil, nil, op)
	if csv.Code != http.StatusOK || !strings.HasPrefix(csv.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("csv = %d %s", csv.Code, csv.Header().Get("Content-Type"))
	}
	text := csv.Body.String()
	for _, want := range []string{"escola;", ";Escola F;", "pessoa;", ";Prof Caro;professor;2;16,5000;não;plano_gerar", ";18,5000;0;"} {
		if !strings.Contains(text, want) {
			t.Errorf("csv sem %q:\n%s", want, text)
		}
	}
	// Mês fora da janela: 422.
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/fair-use?period=2001-01", nil, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("mês inválido = %d", rec.Code)
	}
	// Só operador (token do app da escola não serve).
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/fair-use", nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("professora no uso justo = %d", rec.Code)
	}
}

func fairUseList(v any) []any {
	l, _ := v.([]any)
	return l
}
