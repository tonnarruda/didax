package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCampusHTTPPermissionsAndIsolation(t *testing.T) {
	h := testServer(t)
	admin := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	_ = admin

	diretor := loginAs(t, h, "diretor")
	rec := do(t, h, http.MethodPost, "/v1/classes", "demo.localhost:5173", map[string]any{"name": "5º A", "grade": "5º ano", "year": 2026}, diretor)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("diretor criar turma = %d %s", rec.Code, rec.Body.String())
	}

	adminCookie := loginAs(t, h, "admin")
	rec = do(t, h, http.MethodPost, "/v1/classes", "demo.localhost:5173", map[string]any{"name": "5º A", "grade": "5º ano", "year": 2026}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("admin criar turma = %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	classID, _ := created["id"].(string)

	rec = do(t, h, http.MethodGet, "/v1/classes/"+classID, "outra.localhost:5173", nil, loginCookie(t, h, "outra.localhost:5173", "bruno@outra.didax"))
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusUnauthorized {
		t.Fatalf("outra escola viu a turma = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/classes", "demo.localhost:5173", nil, diretor)
	if rec.Code != http.StatusOK {
		t.Fatalf("diretor lista turmas = %d %s", rec.Code, rec.Body.String())
	}
}

func loginCookie(t *testing.T, h http.Handler, host, email string) *http.Cookie {
	t.Helper()
	rec := do(t, h, http.MethodPost, "/v1/auth/login", host, map[string]string{"login": email, "password": "Didax!demo"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s = %d %s", email, rec.Code, rec.Body.String())
	}
	return cookieFrom(t, rec)
}

func loginAs(t *testing.T, h http.Handler, who string) *http.Cookie {
	t.Helper()
	email := map[string]string{"diretor": "diretor@escola.didax", "admin": "admin@escola.didax"}[who]
	return loginCookie(t, h, "demo.localhost:5173", email)
}
