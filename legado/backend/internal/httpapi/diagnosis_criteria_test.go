package httpapi_test

import (
	"net/http"
	"reflect"
	"testing"
)

// F2-02: os critérios do diagnóstico ficam no ano letivo. A tela atual do ano
// letivo não os envia: salvar o ano sem eles não pode zerar o que a escola
// ajustou.
func TestTermDiagnosisCriteriaHTTP(t *testing.T) {
	a := newAPI(t)
	defaults := map[string]any{"min_questions": 3.0, "min_assessments": 2.0, "difficulty_below": 50.0,
		"hypothesis_below": 70.0, "high_questions": 6.0, "high_assessments": 3.0}
	got := decode(t, a.do(http.MethodGet, "/v1/terms", nil))
	if !reflect.DeepEqual(got["diagnosis"], defaults) {
		t.Fatalf("critérios padrão = %v", got["diagnosis"])
	}
	periods := []map[string]any{
		{"name": "1º semestre", "start": "2026-02-01", "end": "2026-06-30"},
		{"name": "2º semestre", "start": "2026-07-01", "end": "2026-12-15"},
	}
	put := func(body map[string]any) (int, map[string]any) {
		t.Helper()
		rec := a.doAs(http.MethodPut, "/v1/terms/2026", body, coordHeaders())
		if rec.Code != http.StatusOK {
			return rec.Code, nil
		}
		return rec.Code, decode(t, rec)
	}
	custom := map[string]any{"min_questions": 4.0, "min_assessments": 2.0, "difficulty_below": 40.0,
		"hypothesis_below": 60.0, "high_questions": 8.0, "high_assessments": 4.0}
	if code, got := put(map[string]any{"min_grade": 6, "min_attendance": 75, "periods": periods, "diagnosis": custom}); code != http.StatusOK || !reflect.DeepEqual(got["diagnosis"], custom) {
		t.Fatalf("salvar critérios = %d, %v", code, got)
	}
	// A tela do ano letivo salva sem os critérios: eles ficam como estavam.
	if code, got := put(map[string]any{"min_grade": 7, "min_attendance": 75, "periods": periods}); code != http.StatusOK || !reflect.DeepEqual(got["diagnosis"], custom) || got["min_grade"] != 7.0 {
		t.Fatalf("salvar o ano sem critérios = %d, %v", code, got)
	}
	if got := decode(t, a.do(http.MethodGet, "/v1/terms", nil)); !reflect.DeepEqual(got["diagnosis"], custom) {
		t.Fatalf("critérios relidos = %v", got["diagnosis"])
	}
	// Critério que deixaria uma resposta isolada sinalizar o aluno é recusado.
	bad := map[string]any{"min_questions": 1, "min_assessments": 1, "difficulty_below": 50, "hypothesis_below": 70, "high_questions": 6, "high_assessments": 3}
	if code, _ := put(map[string]any{"min_grade": 7, "min_attendance": 75, "periods": periods, "diagnosis": bad}); code != http.StatusUnprocessableEntity {
		t.Fatalf("critério inválido = %d, quer 422", code)
	}
}
