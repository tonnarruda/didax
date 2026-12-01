package httpapi_test

import (
	"net/http"
	"testing"
)

// Materiais de um plano: o handoff e a associação feita em Materiais aparecem
// no filtro ?source_plan_id; plano inexistente é recusado com 4xx.
func TestMaterialPlanLinkRoutes(t *testing.T) {
	a := newAPI(t)
	plan := a.createPlan()
	planID := plan["id"].(string)

	rec := a.do(http.MethodPost, "/v1/materials/from-handoff", map[string]any{
		"source_plan_id": planID, "title": "Slides do plano", "type": "slides", "body": "Conteúdo",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("from-handoff = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodPost, "/v1/materials", materialPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST material = %d, corpo: %s", rec.Code, rec.Body)
	}
	manualID := decode(t, rec)["id"].(string)

	count := func() int {
		rec := a.do(http.MethodGet, "/v1/materials?source_plan_id="+planID, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET ?source_plan_id = %d, corpo: %s", rec.Code, rec.Body)
		}
		return len(decode(t, rec)["items"].([]any))
	}
	if n := count(); n != 1 {
		t.Fatalf("antes de associar: %d materiais no plano, quero 1", n)
	}

	rec = a.do(http.MethodPatch, "/v1/materials/"+manualID, map[string]any{"source_plan_id": planID})
	if rec.Code != http.StatusOK || decode(t, rec)["source_plan_id"] != planID {
		t.Fatalf("PATCH associar = %d, corpo: %s", rec.Code, rec.Body)
	}
	if n := count(); n != 2 {
		t.Fatalf("depois de associar: %d materiais no plano, quero 2", n)
	}

	rec = a.do(http.MethodPatch, "/v1/materials/"+manualID, map[string]any{"source_plan_id": "00000000-0000-4000-8000-000000009999"})
	if rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("PATCH plano inexistente = %d, quero 4xx", rec.Code)
	}

	rec = a.do(http.MethodPatch, "/v1/materials/"+manualID, map[string]any{"source_plan_id": ""})
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH desassociar = %d, corpo: %s", rec.Code, rec.Body)
	}
	if n := count(); n != 1 {
		t.Fatalf("depois de desassociar: %d materiais no plano, quero 1", n)
	}
}
