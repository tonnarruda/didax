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
			"mode": "por_professor", "package": "engajamento", "fluency": true, "teachers": 30, "letramento_teachers": 30,
			"discount_pct": 10, "credits_per_teacher": 100, "months": 12, "valid_until": "2027-01-15",
			"notes": "Pagamento mensal por boleto.",
		},
	}
}

// Tabela de preços, proposta por professor, envio, PDF, edição bloqueada
// depois do envio, duplicar e auditoria.
func TestProposalsFlow(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)

	// Sem tabela, o rascunho grava com preço zero, mas não envia.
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

	// Tabela: Engajamento R$ 80, Letramento R$ 20.
	prices := map[string]any{"version": 0, "levels": map[string]int{"essencial": 6000, "engajamento": 8000, "vida_escolar": 9500},
		"letramento": 2000, "credits_per_teacher": 100, "brl_per_usd_cents": 600}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/prices", prices, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("tabela = %d %s", rec.Code, rec.Body)
	}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/prices", prices, nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("tabela com versão velha = %d", rec.Code)
	}

	// Salvar o rascunho pega o preço novo: (80 + 20) × 30 − 10% = R$ 2.700.
	rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/"+id, proposalBody(1), nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("salvar = %d %s", rec.Code, rec.Body)
	}
	totals := decodeMap(t, rec)["totals"].(map[string]any)
	if totals["monthly_cents"].(float64) != 270_000 || totals["total_cents"].(float64) != 3_240_000 || totals["monthly_credits"].(float64) != 3000 {
		t.Fatalf("totais = %v", totals)
	}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/"+id, proposalBody(1), nil, op); rec.Code != http.StatusConflict {
		t.Fatalf("salvar com versão velha = %d", rec.Code)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/status", map[string]any{"version": 2, "status": "enviada"}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("enviar = %d %s", rec.Code, rec.Body)
	}

	// Depois de enviada: a tabela muda, mas a proposta guarda o preço da época.
	prices["version"] = 1
	prices["levels"] = map[string]int{"engajamento": 12000}
	if rec = doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/prices", prices, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("tabela 2 = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/proposals/"+id, nil, nil, op)
	if got := decodeMap(t, rec)["totals"].(map[string]any)["monthly_cents"].(float64); got != 270_000 {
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

	// Duplicar: rascunho nº 2 com o preço novo (120 + 20) × 30 − 10%.
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+id+"/duplicate", nil, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicar = %d %s", rec.Code, rec.Body)
	}
	dup := decodeMap(t, rec)
	if dup["number"].(float64) != 2 || dup["status"] != "rascunho" || dup["totals"].(map[string]any)["monthly_cents"].(float64) != 378_000 {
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

	// Auditoria: tabela (2), criar, editar, situação (2), duplicar (criar), excluir.
	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/audit", nil, nil, op)
	seen := map[string]int{}
	for _, e := range decodeMap(t, rec)["items"].([]any) {
		seen[e.(map[string]any)["action"].(string)]++
	}
	want := map[string]int{"propostas.precos": 2, "proposta.criar": 2, "proposta.editar": 1, "proposta.situacao": 2, "proposta.excluir": 1}
	for k, n := range want {
		if seen[k] != n {
			t.Errorf("auditoria %s = %d, quer %d (%v)", k, seen[k], n, seen)
		}
	}
}

// Proposta para escola cadastrada que não existe é recusada; token de escola
// não entra nas rotas.
func TestProposalsGuards(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	body := proposalBody(0)
	body["customer"].(map[string]any)["school_id"] = "sch_nao_existe"
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op); rec.Code != http.StatusUnprocessableEntity && rec.Code != http.StatusBadRequest {
		t.Fatalf("escola inexistente = %d %s", rec.Code, rec.Body)
	}
	for _, path := range []string{"/v1/backoffice/proposals", "/v1/backoffice/proposals/prices"} {
		if rec := doJSON(h.handler, http.MethodGet, path, nil, nil, "Bearer "+h.appToken); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s com token de escola = %d", path, rec.Code)
		}
	}
}

// Valor fechado anual (prefeitura): a API guarda o período e o total do
// contrato sai do valor anual.
func TestProposalsFixedAnnual(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	body := proposalBody(0)
	terms := body["terms"].(map[string]any)
	terms["mode"], terms["fixed_cents"], terms["fixed_period"], terms["teachers"] = "valor_fechado", 6_500_000, "ano", 120
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	p := decodeMap(t, rec)
	totals := p["totals"].(map[string]any)
	if totals["annual_cents"].(float64) != 6_500_000 || totals["total_cents"].(float64) != 6_500_000 || totals["monthly_cents"].(float64) != 541_667 {
		t.Fatalf("totais = %v", totals)
	}
	if got := p["terms"].(map[string]any)["fixed_period"]; got != "ano" {
		t.Fatalf("fixed_period = %v", got)
	}
	// Sem tabela de preços, valor fechado já pode ser enviado.
	rec = doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals/"+p["id"].(string)+"/status", map[string]any{"version": 1, "status": "enviada"}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("enviar = %d %s", rec.Code, rec.Body)
	}
}

// Letramento só para os professores de Português: cobra só esses, e não
// aceita mais professores com Letramento do que na escola.
func TestProposalsLetramentoTeachers(t *testing.T) {
	h := newBOHarness(t)
	op := h.login(t)
	prices := map[string]any{"version": 0, "levels": map[string]int{"engajamento": 8000}, "letramento": 2000, "credits_per_teacher": 100, "brl_per_usd_cents": 600}
	if rec := doJSON(h.handler, http.MethodPut, "/v1/backoffice/proposals/prices", prices, nil, op); rec.Code != http.StatusOK {
		t.Fatalf("tabela = %d %s", rec.Code, rec.Body)
	}
	body := proposalBody(0)
	body["terms"].(map[string]any)["letramento_teachers"] = 31
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op); rec.Code == http.StatusCreated {
		t.Fatal("31 professores com Letramento numa escola de 30 aceito")
	}
	body["terms"].(map[string]any)["letramento_teachers"] = 8
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/proposals", body, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	p := decodeMap(t, rec)
	if got := p["terms"].(map[string]any)["letramento_teachers"].(float64); got != 8 {
		t.Fatalf("letramento_teachers = %v", got)
	}
	// 80 × 30 + 20 × 8 = 2.560; 10% = 256 → 2.304.
	totals := p["totals"].(map[string]any)
	if totals["letramento_cents"].(float64) != 16_000 || totals["monthly_cents"].(float64) != 230_400 {
		t.Fatalf("totais = %v", totals)
	}
}
