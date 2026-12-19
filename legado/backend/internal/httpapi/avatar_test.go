package httpapi_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/httpapi"
)

func (a *api) raw(method, path string, body []byte, ct string, headers map[string]string) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func anaHeaders() map[string]string {
	return map[string]string{
		httpapi.HeaderUser: "usr_ana", httpapi.HeaderName: "Prof. Ana",
		httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_a",
	}
}

func TestAvatarHTTP(t *testing.T) {
	a := newAPI(t)
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F'}

	if rec := a.raw(http.MethodGet, "/v1/me/avatar", nil, "", anaHeaders()); rec.Code != http.StatusNotFound {
		t.Fatalf("sem foto: GET = %d, %s", rec.Code, rec.Body)
	}
	if rec := a.raw(http.MethodPut, "/v1/me/avatar", jpeg, "image/jpeg", anaHeaders()); rec.Code != http.StatusNoContent {
		t.Fatalf("PUT = %d, %s", rec.Code, rec.Body)
	}
	rec := a.raw(http.MethodGet, "/v1/me/avatar", nil, "", anaHeaders())
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" || !bytes.Equal(rec.Body.Bytes(), jpeg) {
		t.Fatalf("GET = %d %q, corpo %v", rec.Code, rec.Header().Get("Content-Type"), rec.Body.Bytes())
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("nosniff ausente: %q", got)
	}
	if rec := a.raw(http.MethodDelete, "/v1/me/avatar", nil, "", anaHeaders()); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d, %s", rec.Code, rec.Body)
	}
	if rec := a.raw(http.MethodGet, "/v1/me/avatar", nil, "", anaHeaders()); rec.Code != http.StatusNotFound {
		t.Fatalf("depois do DELETE: GET = %d", rec.Code)
	}
}

func TestAvatarHTTPRecusa(t *testing.T) {
	a := newAPI(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)
	// Cabeçalho mentindo não engana: o tipo vem dos bytes.
	if rec := a.raw(http.MethodPut, "/v1/me/avatar", svg, "image/jpeg", anaHeaders()); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("svg: PUT = %d, %s", rec.Code, rec.Body)
	}
	big := append([]byte{0xFF, 0xD8, 0xFF}, make([]byte, 600<<10)...)
	if rec := a.raw(http.MethodPut, "/v1/me/avatar", big, "image/jpeg", anaHeaders()); rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("grande: PUT = %d", rec.Code)
	}
	aluno := map[string]string{
		httpapi.HeaderUser: "stu_1", httpapi.HeaderName: "Maria",
		httpapi.HeaderRole: "aluno", httpapi.HeaderTenant: "sch_a",
	}
	if rec := a.raw(http.MethodPut, "/v1/me/avatar", []byte{0xFF, 0xD8, 0xFF}, "image/jpeg", aluno); rec.Code != http.StatusForbidden {
		t.Fatalf("aluno: PUT = %d, %s", rec.Code, rec.Body)
	}
}
