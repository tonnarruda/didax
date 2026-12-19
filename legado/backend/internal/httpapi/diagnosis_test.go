package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F2-02: a rota responde no contrato do OpenAPI e segue o acesso dos
// indicadores (aluno recebe 403).
func TestDiagnosisHTTP(t *testing.T) {
	a := newAPI(t)
	got := decode(t, a.do(http.MethodGet, "/v1/diagnosis", nil))
	for _, k := range []string{"criteria", "skills", "classes", "students", "assessments", "period", "periods"} {
		if _, ok := got[k]; !ok {
			t.Fatalf("resposta sem %q: %v", k, got)
		}
	}
	if got["period"].(map[string]any)["name"] != "Ano todo" {
		t.Fatalf("período padrão = %v", got["period"])
	}
	if c := got["criteria"].(map[string]any); c["min_questions"] != 3.0 || c["difficulty_below"] != 50.0 {
		t.Fatalf("critérios = %v", c)
	}
	if rec := a.doAs(http.MethodGet, "/v1/diagnosis", nil, map[string]string{
		httpapi.HeaderUser: "stu_1", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno = %d, quer 403", rec.Code)
	}
	if rec := a.do(http.MethodGet, "/v1/diagnosis?period=2026-9", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("período inexistente = %d, quer 422", rec.Code)
	}
}

func TestDiagnosisAttentionHTTP(t *testing.T) {
	a := newAPI(t)
	got := decode(t, a.do(http.MethodGet, "/v1/diagnosis/attention", nil))
	for _, k := range []string{"groups", "students", "criteria", "period", "options", "students_considered"} {
		if _, ok := got[k]; !ok {
			t.Fatalf("resposta sem %q: %v", k, got)
		}
	}
	if rec := a.do(http.MethodGet, "/v1/diagnosis/attention?status=difficulty", nil); rec.Code != http.StatusOK {
		t.Fatalf("status=difficulty = %d", rec.Code)
	}
	if rec := a.do(http.MethodGet, "/v1/diagnosis/attention?status=hypothesis", nil); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status inválido = %d, quer 422", rec.Code)
	}
	if rec := a.doAs(http.MethodGet, "/v1/diagnosis/attention", nil, map[string]string{
		httpapi.HeaderUser: "stu_1", httpapi.HeaderName: "Aluno", httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno = %d, quer 403", rec.Code)
	}
}
