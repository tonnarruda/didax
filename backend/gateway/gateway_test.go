package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// fakeAuth autentica quem manda X-Test-User; X-Test-Admin: true vira platform admin.
type fakeAuth struct{ err error }

func (f fakeAuth) Authenticate(r *http.Request) (reqctx.RequestContext, error) {
	if f.err != nil {
		return reqctx.RequestContext{}, f.err
	}
	user := r.Header.Get("X-Test-User")
	if user == "" {
		return reqctx.RequestContext{}, errs.NewUnauthenticated("")
	}
	return reqctx.RequestContext{UserID: user, IsPlatformAdmin: r.Header.Get("X-Test-Admin") == "true"}, nil
}

// moduleFunc adapta uma função a Module.
type moduleFunc func(r *Router)

func (f moduleFunc) Mount(r *Router) { f(r) }

// echo devolve o RequestContext visto pelo handler.
func echo(w http.ResponseWriter, r *http.Request) {
	rc, _ := reqctx.From(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"userId": rc.UserID, "requestId": rc.RequestID, "admin": rc.IsPlatformAdmin})
}

func testModule() Module {
	return moduleFunc(func(r *Router) {
		r.HandleFunc("GET /api/v1/curriculum/grade-levels", echo)
		r.HandleFunc("PUT /api/v1/backoffice/curriculum/subjects/{code}", echo)
		r.HandleFunc("GET /api/v1/backofficex", echo) // não é backoffice
		r.HandleFunc("GET /api/v1/boom", func(http.ResponseWriter, *http.Request) {
			panic("segredo interno: mongodb://user:pw@host")
		})
		r.HandleFunc("GET /api/v1/boom-after-write", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
			panic("tarde demais")
		})
		r.HandleFunc("GET /api/v1/abort", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	})
}

func newGateway(cfg Config) *Gateway {
	if cfg.Auth == nil {
		cfg.Auth = fakeAuth{}
	}
	if cfg.IDGen == nil {
		cfg.IDGen = sys.NewSequenceIDGen()
	}
	return New(cfg, testModule())
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

type call struct {
	method, path string
	headers      map[string]string
}

func do(g http.Handler, c call) *httptest.ResponseRecorder {
	req := httptest.NewRequest(c.method, c.path, nil)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body httpx.ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("corpo não é o envelope: %q", rec.Body.String())
	}
	return body.Error.Code
}

var user = map[string]string{"X-Test-User": "u1"}

// --- healthz (BR-11, §5.4) ---------------------------------------------------------

func TestHealthzIsPublicAndOK(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{Health: func(context.Context) error { return nil }})
	rec := do(g, call{method: "GET", path: HealthPath})
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz = %d %q", rec.Code, rec.Body.String())
	}
}

func TestHealthzUnavailable(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{Health: func(context.Context) error { return errors.New("mongo fora") }})
	rec := do(g, call{method: "GET", path: HealthPath})
	if rec.Code != 503 || strings.Contains(rec.Body.String(), "mongo") {
		t.Fatalf("healthz = %d %q", rec.Code, rec.Body.String())
	}
}

func TestHealthzTimeout(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{
		HealthTimeout: 50 * time.Millisecond,
		Health: func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		},
	})
	start := time.Now()
	rec := do(g, call{method: "GET", path: HealthPath})
	if rec.Code != 503 {
		t.Fatalf("status = %d, quero 503", rec.Code)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("healthz ignorou o prazo: %v", d)
	}
}

// --- autenticação (AC-10, BR-11) -------------------------------------------------------

func TestAC10EveryRouteButHealthzRequiresAuth(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	for _, c := range []call{
		{method: "GET", path: "/api/v1/curriculum/grade-levels"},
		{method: "PUT", path: "/api/v1/backoffice/curriculum/subjects/MAT"},
		{method: "GET", path: "/api/v1/nao-existe"},
		{method: "POST", path: HealthPath + "/x"},
		{method: "GET", path: "/"},
	} {
		rec := do(g, c)
		if rec.Code != 401 || errorCode(t, rec) != "UNAUTHENTICATED" {
			t.Errorf("%s %s = %d %q, quero 401", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}

func TestAuthenticatedRequestSeesContext(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: map[string]string{"X-Test-User": "u1", RequestIDHeader: "abc-123"}})
	if rec.Code != 200 {
		t.Fatalf("status = %d %q", rec.Code, rec.Body.String())
	}
	var got map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got["userId"] != "u1" || got["requestId"] != "abc-123" {
		t.Fatalf("contexto no handler = %v", got)
	}
}

func TestAuthenticatorWithoutUserIsUnauthenticated(t *testing.T) {
	captureLogs(t)
	g := New(Config{Auth: authFunc(func(*http.Request) (reqctx.RequestContext, error) {
		return reqctx.RequestContext{}, nil // sem erro, mas sem usuário
	})}, testModule())
	if rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels"}); rec.Code != 401 {
		t.Fatalf("status = %d, quero 401", rec.Code)
	}
}

func TestAuthenticatorInternalErrorIs500(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{Auth: fakeAuth{err: errors.New("cache de sessão fora")}})
	rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: user})
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "sessão") {
		t.Fatalf("status = %d %q", rec.Code, rec.Body.String())
	}
}

type authFunc func(*http.Request) (reqctx.RequestContext, error)

func (f authFunc) Authenticate(r *http.Request) (reqctx.RequestContext, error) { return f(r) }

// --- backoffice (BR-12) ---------------------------------------------------------------

func TestBackofficeRequiresPlatformAdmin(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	path := "/api/v1/backoffice/curriculum/subjects/MAT"

	rec := do(g, call{method: "PUT", path: path, headers: user})
	if rec.Code != 403 || errorCode(t, rec) != "FORBIDDEN" {
		t.Fatalf("não admin: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(g, call{method: "PUT", path: path, headers: map[string]string{"X-Test-User": "ops", "X-Test-Admin": "true"}})
	if rec.Code != 200 {
		t.Fatalf("admin: %d %q", rec.Code, rec.Body.String())
	}
	// Rota inexistente sob backoffice também é 403 para não admin: não revela o que existe.
	if rec := do(g, call{method: "GET", path: "/api/v1/backoffice/qualquer", headers: user}); rec.Code != 403 {
		t.Fatalf("rota inexistente no backoffice: %d", rec.Code)
	}
	// Prefixo parecido não é backoffice.
	if rec := do(g, call{method: "GET", path: "/api/v1/backofficex", headers: user}); rec.Code != 200 {
		t.Fatalf("/backofficex: %d", rec.Code)
	}
}

// --- pânico (AC-12, BR-04) -----------------------------------------------------------

func TestAC12PanicBecomes500WithoutStack(t *testing.T) {
	logs := captureLogs(t)
	g := newGateway(Config{})
	rec := do(g, call{method: "GET", path: "/api/v1/boom", headers: user})

	if rec.Code != 500 || errorCode(t, rec) != "INTERNAL" {
		t.Fatalf("status = %d %q", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, leak := range []string{"segredo", "mongodb", "goroutine", ".go:"} {
		if strings.Contains(body, leak) {
			t.Fatalf("resposta vazou %q: %s", leak, body)
		}
	}
	id := rec.Header().Get(RequestIDHeader)
	if id == "" {
		t.Fatal("sem X-Request-Id")
	}
	l := logs.String()
	if !strings.Contains(l, "pânico em handler") || !strings.Contains(l, "goroutine") || !strings.Contains(l, id) {
		t.Fatalf("log do pânico sem stack ou request id: %s", l)
	}
	if !strings.Contains(l, `"status":500`) {
		t.Fatalf("log de acesso sem status 500: %s", l)
	}
}

func TestPanicAfterWriteKeepsStatus(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	rec := do(g, call{method: "GET", path: "/api/v1/boom-after-write", headers: user})
	if rec.Code != http.StatusAccepted || rec.Body.Len() != 0 {
		t.Fatalf("status = %d %q: não pode escrever envelope depois do cabeçalho", rec.Code, rec.Body.String())
	}
}

func TestAbortHandlerIsRepanicked(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	defer func() {
		if r := recover(); r != http.ErrAbortHandler {
			t.Fatalf("recover = %v, quero http.ErrAbortHandler", r)
		}
	}()
	do(g, call{method: "GET", path: "/api/v1/abort", headers: user})
}

// --- request id (BR-13) ------------------------------------------------------------

func TestRequestID(t *testing.T) {
	logs := captureLogs(t)
	g := newGateway(Config{})
	cases := []struct {
		name, in string
		keep     bool
	}{
		{"ausente", "", false},
		{"válido", "req-7.a_B", true},
		{"longo demais", strings.Repeat("a", 65), false},
		{"caractere inválido", "a b\"c", false},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		h := map[string]string{"X-Test-User": "u1"}
		if c.in != "" {
			h[RequestIDHeader] = c.in
		}
		rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: h})
		got := rec.Header().Get(RequestIDHeader)
		if c.keep && got != c.in {
			t.Errorf("%s: id = %q, quero %q", c.name, got, c.in)
		}
		if !c.keep && (got == "" || got == c.in) {
			t.Errorf("%s: id = %q, quero um gerado", c.name, got)
		}
		if seen[got] {
			t.Errorf("%s: id %q repetido", c.name, got)
		}
		seen[got] = true
		if !strings.Contains(logs.String(), `"request_id":"`+got+`"`) {
			t.Errorf("%s: log de acesso sem request id %q", c.name, got)
		}
	}
	// Até o 401 sai com request id.
	if rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels"}); rec.Header().Get(RequestIDHeader) == "" {
		t.Error("401 sem X-Request-Id")
	}
}

func TestAccessLogHasUser(t *testing.T) {
	logs := captureLogs(t)
	g := newGateway(Config{})
	do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: map[string]string{"X-Test-User": "prof-9"}})
	l := logs.String()
	if !strings.Contains(l, `"user_id":"prof-9"`) || !strings.Contains(l, `"status":200`) || !strings.Contains(l, `"route":"GET /api/v1/curriculum/grade-levels"`) {
		t.Fatalf("log de acesso incompleto: %s", l)
	}
}

// --- roteador ------------------------------------------------------------------------

func TestUnknownRouteIs404Envelope(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	rec := do(g, call{method: "GET", path: "/api/v1/nao-existe", headers: user})
	if rec.Code != 404 || errorCode(t, rec) != "NOT_FOUND" {
		t.Fatalf("status = %d %q", rec.Code, rec.Body.String())
	}
}

func TestWrongMethodIs405Envelope(t *testing.T) {
	captureLogs(t)
	g := newGateway(Config{})
	rec := do(g, call{method: "DELETE", path: "/api/v1/curriculum/grade-levels", headers: user})
	if rec.Code != 405 || errorCode(t, rec) != "METHOD_NOT_ALLOWED" {
		t.Fatalf("status = %d %q", rec.Code, rec.Body.String())
	}
	if allow := rec.Header().Get("Allow"); allow != "GET" {
		t.Fatalf("Allow = %q, quero GET", allow)
	}
}

func TestRoutes(t *testing.T) {
	g := newGateway(Config{})
	got := strings.Join(g.Routes(), "\n")
	want := strings.Join([]string{
		"GET /api/v1/abort",
		"GET /api/v1/backofficex",
		"GET /api/v1/boom",
		"GET /api/v1/boom-after-write",
		"GET /api/v1/curriculum/grade-levels",
		"GET /api/v1/healthz",
		"PUT /api/v1/backoffice/curriculum/subjects/{code}",
	}, "\n")
	if got != want {
		t.Fatalf("Routes():\n%s\nquero:\n%s", got, want)
	}
}

func TestRouterRejectsBadPatterns(t *testing.T) {
	for _, p := range []string{
		"/api/v1/x",           // sem método
		"GET /v1/x",           // fora do prefixo
		"FETCH /api/v1/x",     // método desconhecido
		"GET /api/v1/healthz", // repetido (o gateway já registra)
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("padrão %q deveria entrar em pânico", p)
				}
			}()
			New(Config{Auth: fakeAuth{}}, moduleFunc(func(r *Router) { r.HandleFunc(p, echo) }))
		}()
	}
}

func TestNewRequiresAuth(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("New sem Auth deveria entrar em pânico")
		}
	}()
	New(Config{})
}
