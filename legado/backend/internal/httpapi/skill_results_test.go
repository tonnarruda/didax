package httpapi_test

import (
	"net/http"
	"testing"
)

// F1-14: GET /v1/assessments/{id}/skill-results.
func TestAssessmentSkillResultsHTTP(t *testing.T) {
	a := newAPI(t)
	asm := decode(t, a.do(http.MethodPost, "/v1/assessments", assessmentPayload()))
	id := asm["id"].(string)

	rec := a.do(http.MethodGet, "/v1/assessments/"+id+"/skill-results", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("skill-results = %d, %s", rec.Code, rec.Body)
	}
	got := decode(t, rec)
	if got["assessment_id"] != id || got["counted"].(float64) != 0 {
		t.Fatalf("corpo = %v", got)
	}
	if _, ok := got["skills"].([]any); !ok {
		t.Fatalf("skills tem que ser lista, veio %#v", got["skills"])
	}
	if rec := a.doAs(http.MethodGet, "/v1/assessments/"+id+"/skill-results", nil, coordHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("coordenação = %d", rec.Code)
	}
	if rec := a.do(http.MethodGet, "/v1/assessments/nao-existe/skill-results", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("avaliação inexistente = %d, quer 404", rec.Code)
	}
}
