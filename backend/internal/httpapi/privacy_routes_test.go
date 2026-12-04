package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

// F4-03: só a administração da escola chega às rotas de dados de alunos.
func TestPrivacyRoutesAccess(t *testing.T) {
	a := newAPI(t)
	adminHeaders := map[string]string{httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir. Davi", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a"}
	got := decode(t, a.doAs(http.MethodGet, "/v1/privacy/catalog", nil, adminHeaders))
	if got["legal_review_pending"] != true || len(got["categories"].([]any)) < 6 {
		t.Fatalf("catálogo = %v", got)
	}
	body := map[string]any{"confirm": "Ana"}
	for name, headers := range map[string]map[string]string{
		"professor":   nil,
		"coordenação": coordHeaders(),
		"direção":     {httpapi.HeaderUser: "usr_diretora", httpapi.HeaderName: "Dir.", httpapi.HeaderRole: "diretor", httpapi.HeaderTenant: "sch_a"},
	} {
		for _, rt := range []struct{ method, path string }{
			{http.MethodGet, "/v1/privacy/catalog"},
			{http.MethodGet, "/v1/privacy/students/stu_1/export"},
			{http.MethodPost, "/v1/privacy/students/stu_1/anonymize"},
			{http.MethodPost, "/v1/privacy/students/stu_1/delete"},
		} {
			var b any
			if rt.method == http.MethodPost {
				b = body
			}
			rec := a.do(rt.method, rt.path, b)
			if headers != nil {
				rec = a.doAs(rt.method, rt.path, b, headers)
			}
			if rec.Code != http.StatusForbidden {
				t.Errorf("%s %s %s = %d, quer 403", name, rt.method, rt.path, rec.Code)
			}
		}
	}
	if rec := a.doAs(http.MethodPost, "/v1/privacy/students/stu_1/anonymize", map[string]any{"confirm": 1}, adminHeaders); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("corpo inválido = %d", rec.Code)
	}
}
