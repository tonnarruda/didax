package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestQuestionsHTTPPermissionsAndIsolation(t *testing.T) {
	h := testServer(t)
	teacher := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	director := loginAs(t, h, "diretor")
	bruno := loginCookie(t, h, "outra.localhost:5173", "bruno@outra.didax")

	rec := do(t, h, http.MethodPost, "/v1/questions", "demo.localhost:5173", map[string]any{
		"prompt": "Quanto é 1/2 de 8?", "type": "mcq", "difficulty": "easy",
		"choices": []string{"2", "4", "8"}, "answer": "4", "subject": "Matemática", "grade": "5º ano",
		"skill_codes": []string{"EF05MA03"},
	}, teacher)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id, _ := created["id"].(string)

	rec = do(t, h, http.MethodGet, "/v1/questions", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("listar = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodPost, "/v1/questions", "demo.localhost:5173", map[string]any{
		"prompt": "Não", "type": "open", "difficulty": "easy",
	}, director)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("diretor criar = %d", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/questions/"+id, "outra.localhost:5173", nil, bruno)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusUnauthorized {
		t.Fatalf("outra escola = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodPost, "/v1/questions/generate", "demo.localhost:5173", map[string]any{
		"subject": "Matemática", "grade": "5º ano", "theme": "Frações", "count": 1, "type": "true_false",
	}, teacher)
	if rec.Code != http.StatusCreated {
		t.Fatalf("gerar = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/questions", "demo.localhost:5173", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}
