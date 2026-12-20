package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHomeNotificationsTipAndSearchHTTP(t *testing.T) {
	h := testServer(t)
	teacher := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	director := loginAs(t, h, "diretor")
	admin := loginAs(t, h, "admin")

	rec := do(t, h, http.MethodGet, "/v1/home", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("home professor = %d %s", rec.Code, rec.Body.String())
	}
	var home map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &home); err != nil {
		t.Fatal(err)
	}
	if home["role"] != "professor" {
		t.Fatalf("papel = %v", home["role"])
	}

	rec = do(t, h, http.MethodGet, "/v1/notifications", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("avisos = %d %s", rec.Code, rec.Body.String())
	}
	var notices map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &notices); err != nil {
		t.Fatal(err)
	}
	items, _ := notices["items"].([]any)
	if len(items) == 0 {
		t.Fatal("o primeiro acesso gera um aviso")
	}
	first, _ := items[0].(map[string]any)
	id, _ := first["id"].(string)
	rec = do(t, h, http.MethodPatch, "/v1/notifications/"+id+"/read", "demo.localhost:5173", map[string]any{}, teacher)
	if rec.Code != http.StatusOK && rec.Code != http.StatusNoContent {
		t.Fatalf("marcar lida = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/tip", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("dica = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/tip", "demo.localhost:5173", nil, director)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("diretor dica = %d, quer 403", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/search?q=frações", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("busca professor = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/search?q=frações", "demo.localhost:5173", nil, director)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("diretor busca = %d, quer 403", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/home", "demo.localhost:5173", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("home sem sessão = %d, quer 401", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/home", "outra.localhost:5173", nil, teacher)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("home em outro host = %d, quer 401", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/notifications", "demo.localhost:5173", nil, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin avisos = %d %s", rec.Code, rec.Body.String())
	}
}
