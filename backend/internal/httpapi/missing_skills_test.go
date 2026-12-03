package httpapi_test

import (
	"net/http"
	"testing"
)

// F1-16: GET /v1/questions?missing_skills=1 devolve só as questões sem
// habilidade BNCC.
func TestListQuestionsMissingSkillsHTTP(t *testing.T) {
	a := newAPI(t)
	with := questionPayload()
	with["skill_codes"] = []string{"EF05MA03"}
	if rec := a.do(http.MethodPost, "/v1/questions", with); rec.Code != http.StatusCreated {
		t.Fatalf("criar com habilidade = %d, %s", rec.Code, rec.Body)
	}
	rec := a.do(http.MethodPost, "/v1/questions", questionPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar sem habilidade = %d, %s", rec.Code, rec.Body)
	}
	semID := decode(t, rec)["id"]

	for _, param := range []string{"1", "true"} {
		got := decode(t, a.do(http.MethodGet, "/v1/questions?missing_skills="+param, nil))
		items := got["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != semID {
			t.Fatalf("missing_skills=%s devolveu %v", param, items)
		}
	}
	if items := decode(t, a.do(http.MethodGet, "/v1/questions", nil))["items"].([]any); len(items) != 2 {
		t.Fatalf("sem filtro devolveu %d, quer 2", len(items))
	}
}
