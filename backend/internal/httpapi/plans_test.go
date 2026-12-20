package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestLessonPlansHTTPPermissionsAndIsolation(t *testing.T) {
	h := testServer(t)
	teacher := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	director := loginAs(t, h, "diretor")
	bruno := loginCookie(t, h, "outra.localhost:5173", "bruno@outra.didax")

	rec := do(t, h, http.MethodPost, "/v1/lesson-plans", "demo.localhost:5173", map[string]any{
		"title": "Frações na pizza", "subject": "Matemática", "grade": "5º ano",
	}, teacher)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id, _ := created["id"].(string)

	rec = do(t, h, http.MethodGet, "/v1/lesson-plans", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("listar = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodPost, "/v1/lesson-plans", "demo.localhost:5173", map[string]any{"title": "Não"}, director)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("diretor criar = %d", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/lesson-plans/"+id, "outra.localhost:5173", nil, bruno)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusUnauthorized {
		t.Fatalf("outra escola = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/bncc/skills?q=fracao", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("bncc = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/lesson-plans/onboarding", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("onboarding = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/lesson-plans", "demo.localhost:5173", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}
