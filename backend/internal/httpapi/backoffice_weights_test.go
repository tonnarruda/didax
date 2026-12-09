package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	appcredits "github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/domain/credits"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CR-21: calibração com peso sugerido e gravação versionada da tabela de pesos.
func TestBackofficeCreditWeights(t *testing.T) {
	h := newBOCreditsHarness(t) // 20/11/2026
	auth := h.login(t)
	ctx := context.Background()
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_w", "Escola W", 40), nil, auth); rec.Code != http.StatusCreated {
		t.Fatalf("criar escola = %d %s", rec.Code, rec.Body)
	}
	if err := h.repo.InsertUser(ctx, &domainid.User{ID: "usr_w", Username: "w", Name: "Prof W", Role: lessonplan.RoleProfessor, TenantID: "sch_w", Status: domainid.StatusActive, CreatedAt: h.clock.Now()}); err != nil {
		t.Fatal(err)
	}
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_w/credits", map[string]any{"credits_monthly": 100, "credits_mode": "ativo"}, nil, auth); rec.Code != http.StatusOK {
		t.Fatalf("configurar = %d", rec.Code)
	}
	call := func(f usage.Feature, cost int64) {
		_ = h.repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_w", UserID: "usr_w", Feature: f, Model: "claude-sonnet-5", OK: true, At: h.clock.Now(), CostMicroUSD: cost, Priced: true})
	}
	// 5 provas de até 10 questões (peso 4 = 20 créditos) custando US$ 0,45: US$ 0,0225 por crédito.
	for i := 0; i < 5; i++ {
		if _, err := h.credits.Reserve(ctx, appcredits.ReserveInput{TenantID: "sch_w", UserID: "usr_w", Feature: usage.FeatureAssessment, Key: "p" + string(rune('a'+i))}); err != nil {
			t.Fatal(err)
		}
		call(usage.FeatureAssessment, 90_000)
	}
	// Chat com custo e sem crédito cobrado: 2 chamadas, US$ 0,05.
	call(usage.FeatureChat, 30_000)
	call(usage.FeatureChat, 20_000)

	feature := func(body map[string]any, f string) map[string]any {
		t.Helper()
		for _, it := range body["features"].([]any) {
			if m := it.(map[string]any); m["feature"] == f {
				return m
			}
		}
		t.Fatalf("funcionalidade %s ausente: %v", f, body["features"])
		return nil
	}
	cal := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/calibration?months=1", nil, nil, auth))
	if len(cal["features"].([]any)) != len(credits.Features()) || cal["weights"].(map[string]any)["version"] != credits.WeightsVersion {
		t.Fatalf("calibração: todas as funcionalidades e a tabela do código = %v", cal)
	}
	// 5 usos; ⌈0,45 ÷ 5 ÷ 0,02⌉ = ⌈4,5⌉ = 5.
	if p := feature(cal, "prova"); p["weight"] != 4.0 || p["credits"] != 20.0 || p["uses"] != 5.0 || p["micro_usd_per_credit"] != 22_500.0 || p["flag"] != "prejuizo" || p["suggested"] != 5.0 || p["basis"] != "custo_por_uso" {
		t.Fatalf("prova = %v", p)
	}
	// Falha estornada: o custo aparece à parte e não mexe na sugestão nem no
	// custo por crédito (US$ 0,20 de uma chamada que falhou).
	_ = h.repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_w", UserID: "usr_w", Feature: usage.FeatureAssessment, Model: "claude-sonnet-5", OK: false, At: h.clock.Now(), CostMicroUSD: 200_000, Priced: true})
	cal = decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/calibration?months=1", nil, nil, auth))
	if p := feature(cal, "prova"); p["cost_micro_usd"] != 650_000.0 || p["error_cost_micro_usd"] != 200_000.0 || p["micro_usd_per_credit"] != 22_500.0 || p["suggested"] != 5.0 {
		t.Fatalf("prova com falha = %v", p)
	}
	// Sem crédito: ⌈0,05 ÷ 2 ÷ 0,02⌉ = 2, pelo custo por chamada.
	if c := feature(cal, "chat"); c["flag"] != "sem_cobranca" || c["suggested"] != 2.0 || c["basis"] != "custo_por_chamada" {
		t.Fatalf("chat = %v", c)
	}
	if a := feature(cal, "plano_anual"); a["suggested"] != 7.0 || a["basis"] != "sem_uso" || a["calls"] != 0.0 {
		t.Fatalf("sem uso fica o peso atual = %v", a)
	}

	cur := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/weights", nil, nil, auth))
	if c := cur["current"].(map[string]any); c["default"] != true || c["version"] != credits.WeightsVersion || len(cur["history"].([]any)) != 1 {
		t.Fatalf("pesos iniciais = %v", cur)
	}

	next := map[string]int{}
	for f, w := range credits.Weights() {
		next[string(f)] = w
	}
	next["prova"] = 8
	post := func(body map[string]any) (int, map[string]any) {
		rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/weights", body, nil, auth)
		if rec.Code == http.StatusCreated {
			return rec.Code, decodeMap(t, rec)
		}
		return rec.Code, nil
	}
	incomplete := map[string]int{"prova": 5}
	for name, tc := range map[string]struct {
		body map[string]any
		want int
	}{
		"sem motivo":   {map[string]any{"base_version": credits.WeightsVersion, "weights": next}, http.StatusUnprocessableEntity},
		"incompleta":   {map[string]any{"base_version": credits.WeightsVersion, "weights": incomplete, "note": "x"}, http.StatusUnprocessableEntity},
		"versão velha": {map[string]any{"base_version": "2026-10-v1", "weights": next, "note": "x"}, http.StatusConflict},
	} {
		if code, _ := post(tc.body); code != tc.want {
			t.Errorf("%s = %d, quer %d", name, code, tc.want)
		}
	}
	code, saved := post(map[string]any{"base_version": credits.WeightsVersion, "weights": next, "note": "prova custa US$ 0,03 por crédito"})
	if code != http.StatusCreated || saved["version"] != "2026-11-v1" || saved["default"] != false || saved["weights"].(map[string]any)["prova"] != 8.0 {
		t.Fatalf("salvar = %d %v", code, saved)
	}
	// Quem abriu a tela antes da gravação não sobrescreve.
	if code, _ := post(map[string]any{"base_version": credits.WeightsVersion, "weights": next, "note": "x"}); code != http.StatusConflict {
		t.Fatalf("segunda gravação sobre a versão velha = %d", code)
	}
	cal = decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/calibration?months=1", nil, nil, auth))
	// Subir o peso não sobe a sugestão: os usos foram cobrados a 4.
	if p := feature(cal, "prova"); p["weight"] != 8.0 || p["uses"] != 5.0 || p["suggested"] != 5.0 || cal["weights"].(map[string]any)["version"] != "2026-11-v1" {
		t.Fatalf("calibração depois de salvar = %v", p)
	}
	audit := doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, auth).Body.String()
	for _, want := range []string{"creditos.pesos", "versão " + credits.WeightsVersion + " → 2026-11-v1", "prova 4 → 8", "prova custa US$ 0,03 por crédito"} {
		if !strings.Contains(audit, want) {
			t.Errorf("auditoria sem %q", want)
		}
	}
	if rec := doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/weights", nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token de escola = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/credits/weights", map[string]any{"base_version": "2026-11-v1", "weights": next, "note": "x"}, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("escola tentando salvar pesos = %d", rec.Code)
	}
}

// Cobrança antiga, de uma versão que só existiu no código (nunca gravada no
// banco), conta os usos com o peso daquela época: prova a 3 em 2026-12-v1.
func TestCalibrationUsesWeightOfOldCodeVersion(t *testing.T) {
	h := newBOCreditsHarness(t)
	auth := h.login(t)
	ctx := context.Background()
	period := credits.Period(h.clock.Now())
	for i, k := range []string{"old1", "old2"} {
		if err := h.repo.InsertCreditEntry(ctx, credits.Entry{
			ID: k, TenantID: "sch_cred", UserID: "usr_p", Period: period, Kind: credits.KindDebit,
			Feature: usage.FeatureAssessment, Credits: 3, Source: credits.SourceAllowance, WeightsVersion: "2026-12-v1", At: h.clock.Now(),
		}); err != nil {
			t.Fatalf("lançamento %d: %v", i, err)
		}
		_ = h.repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_cred", UserID: "usr_p", Feature: usage.FeatureAssessment, Model: "claude-sonnet-5", OK: true, At: h.clock.Now(), CostMicroUSD: 60_000, Priced: true})
	}
	cal := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/calibration?months=1", nil, nil, auth))
	for _, it := range cal["features"].([]any) {
		if p := it.(map[string]any); p["feature"] == "prova" {
			// 6 créditos a 3 = 2 usos; ⌈0,12 ÷ 2 ÷ 0,02⌉ = 3. Com o peso de hoje (4)
			// seriam 1,5 uso e a sugestão subiria para 4.
			if p["uses"] != 2.0 || p["suggested"] != 3.0 {
				t.Fatalf("prova = %v", p)
			}
			return
		}
	}
	t.Fatal("prova ausente da calibração")
}

// Tabela gravada antes de a funcionalidade existir: a cobrança herdou o peso
// do código daquela data (quiz a 5 em 07/12), não o de hoje.
func TestCalibrationUsesInheritedWeight(t *testing.T) {
	h := newBOCreditsHarness(t)
	auth := h.login(t)
	ctx := context.Background()
	old := credits.Weights()
	delete(old, usage.FeatureQuiz)
	if err := h.repo.InsertCreditWeights(ctx, credits.WeightTable{Version: "2026-12-v4", Weights: old, At: time.Date(2026, 12, 3, 11, 49, 0, 0, time.UTC), Note: "antes do quiz"}); err != nil {
		t.Fatal(err)
	}
	if err := h.repo.InsertCreditEntry(ctx, credits.Entry{
		ID: "q1", TenantID: "sch_cred", UserID: "usr_p", Period: credits.Period(h.clock.Now()), Kind: credits.KindDebit,
		Feature: usage.FeatureQuiz, Credits: 5, Source: credits.SourceAllowance, WeightsVersion: "2026-12-v4",
		At: time.Date(2026, 12, 7, 20, 12, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	_ = h.repo.RecordAICall(ctx, ports.AICall{TenantID: "sch_cred", UserID: "usr_p", Feature: usage.FeatureQuiz, Model: "claude-sonnet-5", OK: true, At: h.clock.Now(), CostMicroUSD: 16_000, Priced: true})
	cal := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/credits/calibration?months=1", nil, nil, auth))
	for _, it := range cal["features"].([]any) {
		if p := it.(map[string]any); p["feature"] == "quiz" {
			if p["uses"] != 1.0 {
				t.Fatalf("quiz = %v (5 créditos a 5 = 1 uso)", p)
			}
			return
		}
	}
	t.Fatal("quiz ausente da calibração")
}
