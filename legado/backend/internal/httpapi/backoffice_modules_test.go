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

// SPEC-022 MD-05, MD-40 a MD-44: escola nova com pacote, leitura da aba,
// troca com versão, 409 com versão velha, 422 com módulo desconhecido,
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
	if got := listOf(decodeMap(t, rec)["modules"]); !reflect.DeepEqual(got, []any{"gestao"}) {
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
	// Fluência Leitora é vendida à parte: soma-se ao Essencial.
	solo := schoolPayload("sch_f", "Escola F", 4)
	solo["fluency"] = true
	if got := listOf(decodeMap(t, doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", solo, nil, op))["modules"]); !reflect.DeepEqual(got, []any{"fluencia"}) {
		t.Fatalf("Essencial + Fluência = %v", got)
	}
	plain := doJSON(h.handler, http.MethodPost, "/v1/backoffice/schools", schoolPayload("sch_c", "Escola C", 3), nil, op)
	if got := listOf(decodeMap(t, plain)["modules"]); got == nil || len(got) != 0 {
		t.Fatalf("sem pacote = %v, quer Core []", got)
	}

	rec = doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools/sch_a/modules", nil, nil, op)
	view := decodeMap(t, rec)
	if rec.Code != http.StatusOK || view["version"] != float64(0) || view["cache_seconds"] != float64(60) {
		t.Fatalf("aba = %d %v", rec.Code, view)
	}
	if pk, _ := view["packages"].(map[string]any); len(pk) != 2 || len(listOf(pk["gestao"])) != 1 || len(listOf(pk["core"])) != 0 {
		t.Fatalf("pacotes = %v", view["packages"])
	}

	// A professora usa Materiais: o módulo está ligado.
	teacher := "Bearer " + h.teacherToken
	if code, _ := errCode(t, decodeLoose(doJSON(h.handler, http.MethodGet, "/v1/materials", nil, nil, teacher).Body.Bytes())); code == "module_disabled" {
		t.Fatal("Materiais bloqueado com o Gestão ligado")
	}

	// Desliga o Gestão: vale na requisição seguinte (Invalidate).
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"fluencia"}, "version": 0}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", rec.Code, rec.Body)
	}
	if got := decodeMap(t, rec); got["version"] != float64(1) || !reflect.DeepEqual(listOf(got["modules"]), []any{"fluencia"}) {
		t.Fatalf("depois do PATCH = %v", got)
	}
	if code, module := errCode(t, decodeLoose(doJSON(h.handler, http.MethodGet, "/v1/materials", nil, nil, teacher).Body.Bytes())); code != "module_disabled" || module != "gestao" {
		t.Fatalf("Materiais depois de desligar = %s %s", code, module)
	}

	// Versão velha: 409, nada muda.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{}, "version": 0}, nil, op)
	if rec.Code != http.StatusConflict {
		t.Fatalf("versão velha = %d", rec.Code)
	}
	// Aba aberta antes da unificação manda os nomes antigos: vira o Gestão.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"engajamento", "familia", "vida_escolar", "fluencia"}, "version": 1}, nil, op)
	if got := decodeMap(t, rec); rec.Code != http.StatusOK || !reflect.DeepEqual(listOf(got["modules"]), []any{"gestao", "fluencia"}) {
		t.Fatalf("nomes antigos = %d %v", rec.Code, got)
	}
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"fluencia"}, "version": 2}, nil, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("volta para fluência = %d %s", rec.Code, rec.Body)
	}
	// Módulo desconhecido: 422.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{"quiz"}, "version": 3}, nil, op)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("módulo desconhecido = %d", rec.Code)
	}
	// Sem versão: 422.
	rec = doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{}}, nil, op)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem versão = %d", rec.Code)
	}
	// A professora não alcança a rota do operador.
	if rec := doJSON(h.handler, http.MethodPatch, "/v1/backoffice/schools/sch_a/modules", map[string]any{"modules": []string{}, "version": 3}, nil, teacher); rec.Code != http.StatusUnauthorized {
		t.Fatalf("professora no backoffice = %d", rec.Code)
	}

	// Auditoria (MD-43): uma linha, com antes e depois.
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
	if len(details) != 3 || details[2] != "módulos: gestao → fluencia" || details[1] != "módulos: fluencia → gestao, fluencia" {
		t.Fatalf("auditoria = %v", details)
	}

	// Lista de escolas com os módulos (MD-44).
	list := decodeMap(t, doJSON(h.handler, http.MethodGet, "/v1/backoffice/schools", nil, nil, op))
	for _, it := range listOf(list["items"]) {
		item, _ := it.(map[string]any)
		if item["id"] == "sch_a" && !reflect.DeepEqual(listOf(item["modules"]), []any{"fluencia"}) {
			t.Fatalf("lista = %v", item["modules"])
		}
	}
}
