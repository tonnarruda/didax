package httpapi_test

import (
	"net/http"
	"testing"
)

// F1-17: suggested_skill_codes na API de questões; aceitar e descartar pelo PATCH.
func TestQuestionSuggestionsHTTP(t *testing.T) {
	a := newAPI(t)
	body := questionPayload()
	body["suggested_skill_codes"] = []string{"EF05MA03", "EF05MA04"}
	rec := a.do(http.MethodPost, "/v1/questions", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d, %s", rec.Code, rec.Body)
	}
	created := decode(t, rec)
	id := created["id"].(string)
	if s := created["suggested_skill_codes"].([]any); len(s) != 2 || len(created["skill_codes"].([]any)) != 0 {
		t.Fatalf("criada: %v / %v", created["skill_codes"], created["suggested_skill_codes"])
	}

	// Aceita EF05MA03 e mantém EF05MA04 como sugestão.
	rec = a.do(http.MethodPatch, "/v1/questions/"+id, map[string]any{"skill_codes": []string{"EF05MA03"}, "suggested_skill_codes": []string{"EF05MA04"}})
	got := decode(t, rec)
	if rec.Code != http.StatusOK || len(got["skill_codes"].([]any)) != 1 || got["suggested_skill_codes"].([]any)[0] != "EF05MA04" {
		t.Fatalf("aceitar = %d, %v / %v", rec.Code, got["skill_codes"], got["suggested_skill_codes"])
	}
	// Descarta a que sobrou.
	got = decode(t, a.do(http.MethodPatch, "/v1/questions/"+id, map[string]any{"suggested_skill_codes": []string{}}))
	if len(got["suggested_skill_codes"].([]any)) != 0 || got["skill_codes"].([]any)[0] != "EF05MA03" {
		t.Fatalf("descartar: %v / %v", got["skill_codes"], got["suggested_skill_codes"])
	}
}
