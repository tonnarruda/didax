package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// appJSON é doJSON com a origem e a identificação do app nativo.
func appJSON(h http.Handler, method, path, origin string, body any, auth string) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", origin)
	req.Header.Set("X-Didax-Client", "app")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// App do professor (Capacitor): o preflight passa só para as origens do app,
// sem cookie; login e refresh devolvem o refresh no corpo só para o app.
func TestAppClientCORSAndBodyRefresh(t *testing.T) {
	handler, _ := newSessionHandler(t)

	for _, origin := range []string{"capacitor://localhost", "https://localhost"} {
		req := httptest.NewRequest(http.MethodOptions, "/v1/lesson-plans", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "authorization, content-type")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		h := rec.Result().Header
		if rec.Code != http.StatusNoContent || h.Get("Access-Control-Allow-Origin") != origin || h.Get("Access-Control-Allow-Credentials") != "" {
			t.Fatalf("preflight %s = %d %v", origin, rec.Code, h)
		}
	}
	// Origem fora da lista: nenhum cabeçalho de CORS (o navegador bloqueia).
	req := httptest.NewRequest(http.MethodOptions, "/v1/lesson-plans", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("origem desconhecida liberada: %q", got)
	}

	// Navegador: login sem refresh no corpo, como antes.
	web := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{"email": "ana@escola.didax", "password": "Didax!demo"}, nil)
	if _, has := decodeMap(t, web)["refresh_token"]; has {
		t.Fatal("navegador recebeu o refresh no corpo")
	}

	// App: refresh no corpo, e o refresh pelo corpo gira o token.
	login := appJSON(handler, http.MethodPost, "/v1/auth/login", "capacitor://localhost", map[string]string{"email": "ana@escola.didax", "password": "Didax!demo"}, "")
	body := decodeMap(t, login)
	refresh, _ := body["refresh_token"].(string)
	if login.Code != http.StatusOK || refresh == "" || login.Result().Header.Get("Access-Control-Allow-Origin") != "capacitor://localhost" {
		t.Fatalf("login do app = %d %v", login.Code, body)
	}
	next := appJSON(handler, http.MethodPost, "/v1/auth/refresh", "capacitor://localhost", map[string]string{"refresh_token": refresh}, "")
	nb := decodeMap(t, next)
	rotated, _ := nb["refresh_token"].(string)
	if next.Code != http.StatusOK || rotated == "" || rotated == refresh {
		t.Fatalf("refresh do app = %d %v", next.Code, nb)
	}
	// Logout pelo corpo encerra a sessão do app.
	if out := appJSON(handler, http.MethodPost, "/v1/auth/logout", "capacitor://localhost", map[string]string{"refresh_token": rotated}, "Bearer "+nb["access_token"].(string)); out.Code != http.StatusNoContent {
		t.Fatalf("logout do app = %d %s", out.Code, out.Body)
	}
	if after := appJSON(handler, http.MethodPost, "/v1/auth/refresh", "capacitor://localhost", map[string]string{"refresh_token": rotated}, ""); after.Code == http.StatusOK {
		t.Fatal("refresh depois do logout aceito")
	}
}
