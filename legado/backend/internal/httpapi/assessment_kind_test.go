package httpapi_test

import (
	"net/http"
	"testing"
)

func TestAssessmentKindECountsForGradeHTTP(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Simulado do bimestre", "subject": "Matemática", "grade": "9º ano", "kind": "simulado",
		"items": []map[string]any{{"prompt": "2+2?", "type": "mcq", "choices": []string{"3", "4"}, "answer": "4", "points": 1}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST = %d, %s", rec.Code, rec.Body)
	}
	got := decode(t, rec)
	id := got["id"].(string)
	if got["kind"] != "simulado" || got["counts_for_grade"] != false || got["counts_for_grade_default"] != true {
		t.Fatalf("criado = kind %v counts %v default %v", got["kind"], got["counts_for_grade"], got["counts_for_grade_default"])
	}

	// Professor decide pontuar.
	got = decode(t, a.do(http.MethodPatch, "/v1/assessments/"+id, map[string]any{"counts_for_grade": true}))
	if got["counts_for_grade"] != true || got["counts_for_grade_default"] != false {
		t.Fatalf("pontuar = %v / %v", got["counts_for_grade"], got["counts_for_grade_default"])
	}
	// PATCH sem o campo não mexe na escolha.
	got = decode(t, a.do(http.MethodPatch, "/v1/assessments/"+id, map[string]any{"title": "Simulado 1"}))
	if got["counts_for_grade"] != true {
		t.Fatalf("PATCH sem o campo apagou a escolha: %v", got["counts_for_grade"])
	}
	// null volta ao padrão do tipo.
	got = decode(t, a.do(http.MethodPatch, "/v1/assessments/"+id, map[string]any{"counts_for_grade": nil}))
	if got["counts_for_grade"] != false || got["counts_for_grade_default"] != true {
		t.Fatalf("null = %v / %v", got["counts_for_grade"], got["counts_for_grade_default"])
	}
	if rec := a.do(http.MethodPatch, "/v1/assessments/"+id, map[string]any{"kind": "recuperacao"}); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("tipo inválido = %d", rec.Code)
	}

	// Avaliação antiga, sem tipo: aparece como prova e conta.
	rec = a.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "Matemática", "grade": "9º ano",
		"items": []map[string]any{{"prompt": "x", "type": "open", "points": 1}},
	})
	got = decode(t, rec)
	if got["kind"] != "prova" || got["counts_for_grade"] != true {
		t.Fatalf("sem tipo = %v / %v", got["kind"], got["counts_for_grade"])
	}
}
