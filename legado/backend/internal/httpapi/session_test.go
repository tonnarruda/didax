package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func TestSessionLoginRefreshLogout(t *testing.T) {
	handler, _ := newSessionHandler(t)

	rec := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	access, _ := body["access_token"].(string)
	if access == "" || body["token_type"] != "Bearer" {
		t.Fatalf("login body = %v", body)
	}
	user, _ := body["user"].(map[string]any)
	if user["role"] != "professor" || user["id"] != "usr_ana" {
		t.Errorf("user = %v", user)
	}
	if rec.Result().Header.Get("Set-Cookie") == "" {
		t.Fatal("login deveria gravar cookie HttpOnly do refresh")
	}

	cookie := rec.Result().Cookies()[0]
	rec = doJSON(handler, http.MethodPost, "/v1/auth/refresh", nil, []*http.Cookie{cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh = %d %s", rec.Code, rec.Body)
	}
	next := decodeMap(t, rec)
	if next["access_token"] == access {
		t.Fatal("access deveria rotacionar")
	}
	newCookie := rec.Result().Cookies()[0]

	rec = doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+next["access_token"].(string))
	if rec.Code != http.StatusOK {
		t.Fatalf("me = %d %s", rec.Code, rec.Body)
	}

	rec = doJSON(handler, http.MethodPost, "/v1/auth/logout", nil, []*http.Cookie{newCookie}, "Bearer "+next["access_token"].(string))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout = %d %s", rec.Code, rec.Body)
	}

	rec = doJSON(handler, http.MethodPost, "/v1/auth/refresh", nil, []*http.Cookie{newCookie})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh após logout = %d", rec.Code)
	}

	rec = doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+next["access_token"].(string))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me após logout = %d, quer 401", rec.Code)
	}
}

func TestSessionLoginRejectsBadPasswordAndRoleFromDirectory(t *testing.T) {
	handler, _ := newSessionHandler(t)
	rec := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "celia@escola.didax", "password": "errada",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("senha errada = %d", rec.Code)
	}

	rec = doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "celia@escola.didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login coord = %d %s", rec.Code, rec.Body)
	}
	user := decodeMap(t, rec)["user"].(map[string]any)
	if user["role"] != "coordenador" {
		t.Errorf("role = %v, quer coordenador do diretório", user["role"])
	}
}

func TestSessionLoginRateLimitedAfterRepeatedFailures(t *testing.T) {
	handler, _ := newSessionHandler(t)
	login := func(email, password string) *httptest.ResponseRecorder {
		return doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{
			"email": email, "password": password,
		}, nil)
	}

	// Logins certos não contam: quem entra várias vezes não é bloqueado.
	for i := 0; i < 12; i++ {
		if rec := login("ana@escola.didax", "Didax!demo"); rec.Code != http.StatusOK {
			t.Fatalf("login certo %d = %d", i+1, rec.Code)
		}
	}

	// 10 falhas passam como 401; a 11ª é barrada com 429, mesmo com a senha
	// certa e com o e-mail em outra caixa.
	for i := 0; i < 10; i++ {
		if rec := login("celia@escola.didax", "errada"); rec.Code != http.StatusUnauthorized {
			t.Fatalf("falha %d = %d; queria 401", i+1, rec.Code)
		}
	}
	rec := login(" CELIA@escola.didax ", "Didax!demo")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("depois de 10 falhas = %d; queria 429", rec.Code)
	}
	body := decodeMap(t, rec)["error"].(map[string]any)
	if body["code"] != "rate_limited" {
		t.Errorf("code = %v; queria rate_limited", body["code"])
	}

	// O bloqueio é por conta: outra pessoa da mesma escola continua entrando.
	if rec := login("ana@escola.didax", "Didax!demo"); rec.Code != http.StatusOK {
		t.Errorf("outra conta bloqueada junto: %d", rec.Code)
	}
}

func TestSessionBearerRequiredOnAuthedRoutes(t *testing.T) {
	handler, _ := newSessionHandler(t)
	rec := doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me sem token = %d", rec.Code)
	}

	rec = doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	token := decodeMap(t, rec)["access_token"].(string)
	rec = doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, "Bearer "+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("me com bearer = %d %s", rec.Code, rec.Body)
	}
}

func newSessionHandler(t *testing.T) (http.Handler, *sys.FixedClock) {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo,
		Signer:     appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{}),
		Hasher:     appidentity.NewHasher(appidentity.MinCost),
		Clock:      clock,
		IDs:        &sys.SeqIDGen{},
		RefreshTTL: 7 * 24 * time.Hour,
	})
	if _, err := idsvc.SeedDemoUsers(t.Context(), "Didax!demo"); err != nil {
		t.Fatal(err)
	}
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc)
	srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc}, auth, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	return srv.Handler(), clock
}

func doJSON(h http.Handler, method, path string, body any, cookies []*http.Cookie, auth ...string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		req.ContentLength = int64(len(mustMarshal(body)))
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if len(auth) > 0 {
		req.Header.Set("Authorization", auth[0])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func decodeMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("json: %v (%s)", err, rec.Body)
	}
	return m
}

func TestLogoutWithBearerRevokesAccessToken(t *testing.T) {
	// B1: o front fazia logout sem Authorization; o jti não era revogado e o
	// access token seguia valendo por até 15 min depois de "Sair".
	handler, _ := newSessionHandler(t)
	rec := doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{
		"email": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	bearer := "Bearer " + decodeMap(t, rec)["access_token"].(string)
	cookies := rec.Result().Cookies()

	if rec := doJSON(handler, http.MethodPost, "/v1/auth/logout", nil, cookies, bearer); rec.Code != http.StatusNoContent {
		t.Fatalf("logout = %d %s", rec.Code, rec.Body)
	}
	if rec := doJSON(handler, http.MethodGet, "/v1/auth/me", nil, nil, bearer); rec.Code != http.StatusUnauthorized {
		t.Fatalf("access token depois do logout = %d, quer 401", rec.Code)
	}
}

func TestRefreshCookieIsSecureInProduction(t *testing.T) {
	// B1: o cookie de refresh (7 dias) saía sem Secure.
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 9, 8, 15, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	idsvc := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{}),
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: &sys.SeqIDGen{},
	})
	if _, err := idsvc.SeedDemoUsers(t.Context(), "Didax!demo"); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, prod := range []bool{false, true} {
		srv := httpapi.NewServer(httpapi.Deps{Identity: idsvc}, httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, idsvc), log, nil)
		srv.ConfigureSecurity(!prod, prod)
		rec := doJSON(srv.Handler(), http.MethodPost, "/v1/auth/login", map[string]string{
			"email": "ana@escola.didax", "password": "Didax!demo",
		}, nil)
		var refresh *http.Cookie
		for _, c := range rec.Result().Cookies() {
			if c.Name == "didax_refresh" {
				refresh = c
			}
		}
		if refresh == nil {
			t.Fatal("login sem cookie de refresh")
		}
		if refresh.Secure != prod {
			t.Errorf("produção=%v: cookie Secure=%v", prod, refresh.Secure)
		}
	}
}
