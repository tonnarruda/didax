package httpapi_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func listOf(v any) []any {
	l, _ := v.([]any)
	return l
}

func strs(v ...string) []any {
	out := make([]any, len(v))
	for i, x := range v {
		out[i] = x
	}
	return out
}

var (
	coreJSON       = strs("planejamento", "avaliacoes", "correcao", "paineis")
	gestaoJSON     = strs("diagnostico", "intervencoes", "materiais", "quiz_ao_vivo", "familia_boletim")
	letramentoJSON = strs("producao_textual", "redacao_enem", "fluencia_leitora")
)

func concatJSON(parts ...[]any) []any {
	out := []any{}
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// SPEC-022 MD-05, MD-40 a MD-44, DIDAX-COM-004: escola nova por nível antigo
// ou por lista de recursos, leitura da aba com o catálogo, troca com versão,
// 409 com versão velha, 422 com recurso desconhecido ou dependência faltando,
// auditoria e efeito imediato na API da escola.
func TestBackofficeSchoolModules(t *testing.T) {
	h := newBOHarnessGated(t)
	op := h.login(t)

	payload := schoolPayload("sch_a", "Escola A", 1)
	payload["package"] = "gestao"
	rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", payload, nil, op)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body)
	}
	if got := listOf(decodeMap(t, rec)["modules"]); !reflect.DeepEqual(got, concatJSON(coreJSON, gestaoJSON)) {
		t.Fatalf("nível gestão = %v", got)
	}
	bad := schoolPayload("sch_b", "Escola B", 2)
	bad["package"] = "premium"
	// O Engajamento sozinho era nível da escada antiga: não vale mais.
	old := schoolPayload("sch_old", "Escola Antiga", 5)
	old["package"] = "engajamento"
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", old, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("nível antigo = %d", rec.Code)
	}
	if rec := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", bad, nil, op); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("pacote desconhecido = %d", rec.Code)
	}
	// Letramento à parte soma-se ao Core.
	solo := schoolPayload("sch_f", "Escola F", 4)
	solo["fluency"] = true
	if got := listOf(decodeMap(t, doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", solo, nil, op))["modules"]); !reflect.DeepEqual(got, concatJSON(coreJSON, letramentoJSON)) {
		t.Fatalf("Core + Letramento = %v", got)
	}
	plain := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_c", "Escola C", 3), nil, op)
	if got := listOf(decodeMap(t, plain)["modules"]); !reflect.DeepEqual(got, coreJSON) {
		t.Fatalf("sem pacote = %v, quer o Core", got)
	}
	// Plano avulso: só Redação ENEM (R-02).
	enem := schoolPayload("sch_e", "Cursinho E", 6)
	enem["modules"] = []string{"redacao_enem"}
	if got := listOf(decodeMap(t, doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", enem, nil, op))["modules"]); !reflect.DeepEqual(got, strs("redacao_enem")) {
		t.Fatalf("só ENEM = %v", got)
	}

	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_a/modules", nil, nil, op)
	view := decodeMap(t, rec)
	if rec.Code != http.StatusOK || view["version"] != float64(0) || view["cache_seconds"] != float64(60) {
		t.Fatalf("aba = %d %v", rec.Code, view)
	}
	if pk, _ := view["packages"].(map[string]any); len(pk) != 2 || len(listOf(pk["gestao"])) != 9 || len(listOf(pk["core"])) != 4 {
		t.Fatalf("pacotes = %v", view["packages"])
	}
	if len(listOf(view["catalog"])) != 12 {
		t.Fatalf("catálogo = %v", view["catalog"])
	}
	cat := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/module-catalog", nil, nil, op))
	if len(listOf(cat["catalog"])) != 12 || len(listOf(cat["groups"])) != 3 {
		t.Fatalf("catálogo avulso = %v", cat)
	}

	// A professora usa Materiais: o recurso está ligado.
	teacher := "Bearer " + h.teacherToken
	if code, _ := errCode(t, decodeLoose(doJSON(h.handler, http.MethodGet, "/v1/materials", nil, nil, teacher).Body.Bytes())); code == "module_disabled" {
		t.Fatal("Materiais bloqueado com o recurso ligado")
	}

	// Fica só com o Letramento: vale na requisição seguinte (Invalidate).
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"fluencia_leitora", "producao_textual"}, "version": 0}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", rec.Code, rec.Body)
	}
	if got := decodeMap(t, rec); got["version"] != float64(1) || !reflect.DeepEqual(listOf(got["modules"]), strs("producao_textual", "fluencia_leitora")) {
		t.Fatalf("depois do PATCH = %v", got)
	}
	if code, module := errCode(t, decodeLoose(doJSON(h.handler, http.MethodGet, "/v1/materials", nil, nil, teacher).Body.Bytes())); code != "module_disabled" || module != "materiais" {
		t.Fatalf("Materiais depois de desligar = %s %s", code, module)
	}

	// Versão velha: 409, nada muda.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"planejamento"}, "version": 0}, nil, op)
	if rec.Code != http.StatusConflict {
		t.Fatalf("versão velha = %d", rec.Code)
	}
	// Aba aberta antes da troca manda os nomes antigos: viram os recursos.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"planejamento", "avaliacoes", "correcao", "paineis", "engajamento", "fluencia"}, "version": 1}, nil, op)
	if got := decodeMap(t, rec); rec.Code != http.StatusOK || !reflect.DeepEqual(listOf(got["modules"]), concatJSON(coreJSON, gestaoJSON, letramentoJSON)) {
		t.Fatalf("nomes antigos = %d %v", rec.Code, got)
	}
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"redacao_enem"}, "version": 2}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("só ENEM = %d %s", rec.Code, rec.Body)
	}
	// Recurso desconhecido e lista vazia: 422 (a combinação é livre).
	for _, mods := range [][]string{{"quiz"}, {}} {
		rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": mods, "version": 3}, nil, op)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%v = %d", mods, rec.Code)
		}
	}
	// Sem versão: 422.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"planejamento"}}, nil, op)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem versão = %d", rec.Code)
	}
	// A professora não alcança a rota do operador.
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"planejamento"}, "version": 3}, nil, teacher); rec.Code != http.StatusUnauthorized {
		t.Fatalf("professora no backoffice = %d", rec.Code)
	}

	// Auditoria (MD-43): uma linha por troca, com antes e depois.
	entries, err := h.repo.ListAudit(t.Context(), ports.AuditFilter{SchoolID: "sch_a"})
	if err != nil {
		t.Fatal(err)
	}
	var details []string
	for _, e := range entries {
		if e.Action == operator.ActionModulesSet {
			details = append(details, e.Detail)
		}
	}
	// A auditoria vem da mais recente para a mais antiga.
	if len(details) != 3 || details[2] != "módulos: Planos de aula, Questões e avaliações, Correção de provas, Painéis e relatórios, Diagnóstico BNCC, Intervenções e recuperação, Materiais, Quiz ao vivo, Família e boletim → Produção textual, Fluência leitora" {
		t.Fatalf("auditoria = %v", details)
	}

	// Lista de escolas com os recursos (MD-44).
	list := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools", nil, nil, op))
	for _, it := range listOf(list["items"]) {
		item, _ := it.(map[string]any)
		if item["id"] == "sch_a" && !reflect.DeepEqual(listOf(item["modules"]), strs("redacao_enem")) {
			t.Fatalf("lista = %v", item["modules"])
		}
	}
}
