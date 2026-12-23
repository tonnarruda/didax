package httpapi_test

import (
	"net/http"
	"reflect"
	"testing"
)

// DIDAX-COM-004: o plano montado por recurso atravessa proposta e contrato
// e liga na escola nova só o que foi vendido; mudar o plano depois não
// muda o contrato fechado (R-03).
func TestPlanModulesReachSchoolThroughContract(t *testing.T) {
	h := newBOHarnessGated(t)
	op := h.login(t)

	// Combinação livre: correção sem avaliações salva (a tela avisa);
	// recurso desconhecido não.
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/plans", map[string]any{
		"name": "Livre", "modules": []string{"correcao"}, "pricing": "fixo", "fixed_cents": 50_000, "periodicity": "mensal", "status": "active",
	}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("combinação livre = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/plans", map[string]any{
		"name": "Errado", "modules": []string{"quiz"}, "pricing": "fixo", "fixed_cents": 50_000, "periodicity": "mensal", "status": "active",
	}, nil, op)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("recurso desconhecido = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/plans", map[string]any{
		"name": "Só Redação ENEM", "modules": []string{"redacao_enem"}, "pricing": "fixo", "fixed_cents": 50_000, "periodicity": "mensal", "status": "active",
	}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("plano = %d %s", rec.Code, rec.Body)
	}
	plan := decodeMap(t, rec)
	planID := plan["id"].(string)
	if !reflect.DeepEqual(listOf(plan["modules"]), strs("redacao_enem")) {
		t.Fatalf("recursos do plano = %v", plan["modules"])
	}

	body := map[string]any{
		"version":  0,
		"customer": map[string]any{"name": "Cursinho Redação", "city": "Fortaleza", "uf": "ce", "contact_email": "dir@cursinho.com.br"},
		"terms":    map[string]any{"mode": "valor_fechado", "plan_id": planID, "fixed_cents": 50_000, "fixed_period": "mes", "months": 12, "valid_until": "2027-01-15"},
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("proposta = %d %s", rec.Code, rec.Body)
	}
	p := decodeMap(t, rec)
	terms := p["terms"].(map[string]any)
	if terms["plan_name"] != "Só Redação ENEM" || !reflect.DeepEqual(listOf(terms["modules"]), strs("redacao_enem")) || terms["level_label"] != "Só Redação ENEM" {
		t.Fatalf("termos = %v", terms)
	}
	id := p["id"].(string)
	for i, st := range []string{"enviada", "aceita"} {
		if rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/status", map[string]any{"version": i + 1, "status": st}, nil, op); rec.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", st, rec.Code, rec.Body)
		}
	}

	// O plano muda depois da aceitação: a proposta e o contrato não mudam.
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/plans/"+planID, map[string]any{
		"name": "Só Redação ENEM", "modules": []string{"redacao_enem", "producao_textual"}, "pricing": "fixo", "fixed_cents": 50_000, "periodicity": "mensal", "status": "active",
	}, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("mudar plano = %d %s", rec.Code, rec.Body)
	}

	newSchool := schoolPayload("sch_cursinho", "Cursinho Redação", 7)
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/apply", map[string]any{"version": 3, "starts_on": "2027-01-01", "new_school": newSchool}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("aplicar = %d %s", rec.Code, rec.Body)
	}
	cur := decodeMap(t, rec)["current"].(map[string]any)
	if cur["plan_name"] != "Só Redação ENEM" || !reflect.DeepEqual(listOf(cur["modules"]), strs("redacao_enem")) {
		t.Fatalf("contrato = %v", cur)
	}
	mods := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_cursinho/modules", nil, nil, op))
	if !reflect.DeepEqual(listOf(mods["modules"]), strs("redacao_enem")) {
		t.Fatalf("escola = %v", mods["modules"])
	}
}

// Proposta com vários planos (2026-12-23): no máximo um principal; preços
// somam; implantação opcional.
func TestProposalWithManyPlans(t *testing.T) {
	h := newBOHarnessGated(t)
	op := h.login(t)
	mk := func(name, kind, pricing string, cents int, mods ...string) string {
		body := map[string]any{"name": name, "kind": kind, "modules": mods, "pricing": pricing, "periodicity": "mensal", "status": "active"}
		if pricing == "por_aluno" {
			body["price_per_student_cents"] = cents
		} else {
			body["fixed_cents"] = cents
		}
		rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/plans", body, nil, op)
		if rec.Code != http.StatusCreated {
			t.Fatalf("plano %s = %d %s", name, rec.Code, rec.Body)
		}
		return decodeMap(t, rec)["id"].(string)
	}
	core := mk("Core", "principal", "por_aluno", 490, "planejamento", "avaliacoes")
	gestao := mk("Gestão", "principal", "por_aluno", 790, "planejamento", "materiais")
	enem := mk("Redação ENEM", "adicional", "fixo", 50_000, "redacao_enem")

	body := func(ids []string, noSetup bool) map[string]any {
		return map[string]any{
			"version":  0,
			"customer": map[string]any{"name": "Colégio Multi", "city": "Recife", "uf": "pe"},
			"terms":    map[string]any{"mode": "por_aluno", "plan_ids": ids, "students": 400, "months": 12, "valid_until": "2027-01-15", "no_setup_fee": noSetup},
		}
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body([]string{core, gestao}, false), nil, op)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Core + Gestão = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body([]string{core, enem}, true), nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Core + ENEM = %d %s", rec.Code, rec.Body)
	}
	p := decodeMap(t, rec)
	terms, totals := p["terms"].(map[string]any), p["totals"].(map[string]any)
	// 400 × 4,90 = 1.960 + 500 fixo = R$ 2.460; sem implantação.
	if totals["monthly_cents"].(float64) != 246_000 || totals["setup_fee_cents"].(float64) != 0 || terms["no_setup_fee"] != true {
		t.Fatalf("totais = %v / %v", totals, terms)
	}
	if terms["plan_name"] != "Core + Redação ENEM" || len(listOf(terms["plans"])) != 2 || !reflect.DeepEqual(listOf(terms["modules"]), strs("planejamento", "avaliacoes", "redacao_enem")) {
		t.Fatalf("termos = %v", terms)
	}
}
