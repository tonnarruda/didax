package httpapi_test

import (
	"bytes"
	"net/http"
	"testing"
)

func proposalBody(version int) map[string]any {
	return map[string]any{
		"version":  version,
		"customer": map[string]any{"name": "Colégio Exemplo", "city": "Fortaleza", "uf": "ce", "contact_email": "dir@exemplo.com.br", "contact_phone": "(85) 99999-0000"},
		"terms": map[string]any{
			"mode": "por_aluno", "package": "gestao", "students": 400, "months": 12, "valid_until": "2027-01-15",
			"notes": "Pagamento mensal por boleto.",
		},
	}
}

// gestaoPlan cria o plano Gestão por aluno (R$ 7,90, mínimo R$ 1.490).
func gestaoPlan(t *testing.T, h *boHarness, op string) string {
	t.Helper()
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/plans", map[string]any{
		"name": "Gestão", "package": "gestao", "pricing": "por_aluno", "price_per_student_cents": 790,
		"minimum_cents": 149_000, "periodicity": "mensal", "status": "active",
	}, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("plano = %d %s", rec.Code, rec.Body)
	}
	return decodeMap(t, rec)["id"].(string)
}

// Condições comerciais, proposta por aluno com o preço do plano, envio, PDF,
// edição bloqueada depois do envio, duplicar e auditoria.
func TestProposalsFlow(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)

	// Sem plano por aluno do nível, o rascunho grava sem preço, mas não envia.
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", proposalBody(0), nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	p := decodeMap(t, rec)
	id := p["id"].(string)
	if p["number"].(float64) != 1 || p["status"] != "rascunho" {
		t.Fatalf("proposta = %v", p)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/status", map[string]any{"version": 1, "status": "enviada"}, nil, op)
	if rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest {
		t.Fatalf("enviar sem preço = %d %s", rec.Code, rec.Body)
	}

	planID := gestaoPlan(t, h, op)
	// Condições: implantação de R$ 1.200 (padrão é R$ 1.500).
	conds := map[string]any{"version": 0, "setup_fee_cents": 120_000, "upfront_discount_pct": 8, "pilot_months": 3, "pilot_discount_pct": 50}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/prices", conds, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("condições = %d %s", rec.Code, rec.Body)
	}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/prices", conds, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("condições com versão velha = %d", rec.Code)
	}

	// Salvar o rascunho pega o plano: 400 × 7,90 = R$ 3.160 por mês, mais R$ 1.200.
	rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/"+id, proposalBody(1), nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("salvar = %d %s", rec.Code, rec.Body)
	}
	saved := decodeMap(t, rec)
	totals, terms := saved["totals"].(map[string]any), saved["terms"].(map[string]any)
	if totals["monthly_cents"].(float64) != 316_000 || totals["total_cents"].(float64) != 316_000*12+120_000 || totals["setup_fee_cents"].(float64) != 120_000 {
		t.Fatalf("totais = %v", totals)
	}
	if terms["plan_id"] != planID || terms["student_price_cents"].(float64) != 790 || totals["monthly_credits"] != nil {
		t.Fatalf("termos = %v", terms)
	}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/"+id, proposalBody(1), nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("salvar com versão velha = %d", rec.Code)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/status", map[string]any{"version": 2, "status": "enviada"}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("enviar = %d %s", rec.Code, rec.Body)
	}

	// Depois de enviada: o plano muda de preço, mas a proposta guarda o da época.
	plan := map[string]any{"name": "Gestão", "package": "gestao", "pricing": "por_aluno", "price_per_student_cents": 990,
		"minimum_cents": 149_000, "periodicity": "mensal", "status": "active"}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/plans/"+planID, plan, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("plano 2 = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/proposals/"+id, nil, nil, op)
	if got := decodeMap(t, rec)["totals"].(map[string]any)["monthly_cents"].(float64); got != 316_000 {
		t.Fatalf("proposta enviada mudou de valor: %v", got)
	}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/"+id, proposalBody(3), nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("editar enviada = %d", rec.Code)
	}
	if rec = doJSON(h.handler, http.MethodDelete, "/v1/backoffice/proposals/"+id, nil, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("excluir enviada = %d", rec.Code)
	}

	// PDF: arquivo com o nome da escola.
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/proposals/"+id+"/pdf", nil, nil, op)
	if rec.Code != http.StatusOK || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF")) {
		t.Fatalf("pdf = %d", rec.Code)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="proposta-didax-0001-colegio-exemplo.pdf"` {
		t.Fatalf("Content-Disposition = %q", cd)
	}

	// Duplicar: rascunho nº 2 com o preço novo, 400 × 9,90.
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/duplicate", nil, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicar = %d %s", rec.Code, rec.Body)
	}
	dup := decodeMap(t, rec)
	if dup["number"].(float64) != 2 || dup["status"] != "rascunho" || dup["totals"].(map[string]any)["monthly_cents"].(float64) != 396_000 {
		t.Fatalf("duplicada = %v", dup)
	}
	if rec = doJSON(h.handler, http.MethodDelete, "/v1/backoffice/proposals/"+dup["id"].(string), nil, nil, op); rec.Code != http.StatusNoContent {
		t.Fatalf("excluir rascunho = %d", rec.Code)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/status", map[string]any{"version": 3, "status": "aceita"}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("aceitar = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/proposals", nil, nil, op)
	list := decodeMap(t, rec)["proposals"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["status"] != "aceita" {
		t.Fatalf("lista = %v", list)
	}

	// Auditoria: condições (1), criar, editar, situação (2), duplicar (criar), excluir.
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, op)
	seen := map[string]int{}
	for _, e := range decodeMap(t, rec)["items"].([]any) {
		seen[e.(map[string]any)["action"].(string)]++
	}
	want := map[string]int{"propostas.precos": 1, "proposta.criar": 2, "proposta.editar": 1, "proposta.situacao": 2, "proposta.excluir": 1}
	for k, n := range want {
		if seen[k] != n {
			t.Errorf("auditoria %s = %d, quer %d (%v)", k, seen[k], n, seen)
		}
	}
}

// Proposta para escola cadastrada que não existe é recusada; token de escola
// não entra nas rotas; campos da cobrança antiga são recusados.
func TestProposalsGuards(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	body := proposalBody(0)
	body["customer"].(map[string]any)["school_id"] = "sch_nao_existe"
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op); rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest {
		t.Fatalf("escola inexistente = %d %s", rec.Code, rec.Body)
	}
	old := proposalBody(0)
	old["terms"].(map[string]any)["credits_per_teacher"] = 100
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", old, nil, op); rec.Code == http.StatusCreated {
		t.Fatal("proposta com créditos por professor aceita")
	}
	for _, path := range []string{"/v1/backoffice/proposals", "/v1/backoffice/proposals/prices"} {
		if rec := doJSON(h.handler, http.MethodGet, path, nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s com token de escola = %d", path, rec.Code)
		}
	}
}

// Valor fechado anual (rede pública): o total do contrato sai do valor anual,
// mais a implantação padrão.
func TestProposalsFixedAnnual(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	body := proposalBody(0)
	terms := body["terms"].(map[string]any)
	terms["mode"], terms["fixed_cents"], terms["fixed_period"] = "valor_fechado", 6_500_000, "ano"
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	p := decodeMap(t, rec)
	totals := p["totals"].(map[string]any)
	if totals["annual_cents"].(float64) != 6_500_000 || totals["total_cents"].(float64) != 6_500_000+150_000 || totals["monthly_cents"].(float64) != 541_667 {
		t.Fatalf("totais = %v", totals)
	}
	if got := p["terms"].(map[string]any)["fixed_period"]; got != "ano" {
		t.Fatalf("fixed_period = %v", got)
	}
	// Sem plano por aluno, valor fechado já pode ser enviado.
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+p["id"].(string)+"/status", map[string]any{"version": 1, "status": "enviada"}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("enviar = %d %s", rec.Code, rec.Body)
	}
}

// Escola-piloto: implantação isenta e 3 meses com 50%; piloto com pagamento
// à vista é recusado.
func TestProposalsPilot(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	gestaoPlan(t, h, op)
	body := proposalBody(0)
	body["terms"].(map[string]any)["pilot"] = true
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	totals := decodeMap(t, rec)["totals"].(map[string]any)
	if totals["setup_fee_cents"].(float64) != 0 || totals["pilot_months"].(float64) != 3 || totals["pilot_discount_cents"].(float64) != 3*158_000 {
		t.Fatalf("totais = %v", totals)
	}
	body["terms"].(map[string]any)["upfront"] = true
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op); rec.Code == http.StatusCreated {
		t.Fatal("piloto à vista aceito")
	}
}
