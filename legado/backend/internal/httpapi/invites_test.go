package httpapi_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

type inviteHarness struct {
	handler http.Handler
	server  *httpapi.Server
	ids     *appidentity.Service
	repo    *memrepo.Repo
}

func newInviteHarness(t *testing.T) inviteHarness {
	t.Helper()
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	repo := memrepo.New()
	ids := appidentity.New(appidentity.Deps{
		Users: repo, Sessions: repo, Invites: repo, Schools: repo,
		Signer: appidentity.NewSigner(priv, "didax", "didax-api", 15*time.Minute, clock, &sys.SeqIDGen{}),
		Hasher: appidentity.NewHasher(appidentity.MinCost), Clock: clock, IDs: &sys.SeqIDGen{},
	})
	sc, _ := school.New("sch_a", "Escola A", clock.Now())
	_ = repo.InsertSchool(context.Background(), sc)
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, ids)
	srv := httpapi.NewServer(httpapi.Deps{Identity: ids}, auth, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	return inviteHarness{handler: srv.Handler(), server: srv, ids: ids, repo: repo}
}

func (h inviteHarness) invitedStudent(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	u, err := h.ids.CreatePendingUser(ctx, domainid.User{
		Username: "ana.souza.5a", Name: "Ana Souza", Role: lessonplan.RoleStudent, TenantID: "sch_a",
		ClassIDs: []string{"cls_5a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	inv, err := h.ids.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	return inv.Token
}

// IV-06, IV-07, LG-01, LG-02: convite → senha → login por usuário, sem Authorization.
func TestInviteHTTPFlow(t *testing.T) {
	h := newInviteHarness(t)
	token := h.invitedStudent(t)

	rec := doJSON(h.handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "ana.souza.5a", "password": "qualquer-1"}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login pendente = %d", rec.Code)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/invites/inspect", map[string]string{"token": token}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("inspect = %d %s", rec.Code, rec.Body)
	}
	body := decodeMap(t, rec)
	if body["name"] != "Ana Souza" || body["login"] != "ana.souza.5a" || body["school_name"] != "Escola A" {
		t.Fatalf("preview = %v", body)
	}
	if _, ok := body["expires_at"].(string); !ok {
		t.Fatalf("expires_at ausente: %v", body)
	}
	for _, leak := range []string{"password_hash", "id", "tenant_id", "token"} {
		if _, ok := body[leak]; ok {
			t.Errorf("preview expõe %q", leak)
		}
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/invites/accept", map[string]string{"token": token, "password": "curta"}, nil)
	if rec.Code < 400 || rec.Code >= 500 || errorCode(t, rec) != "validation_failed" {
		t.Fatalf("senha curta = %d %s", rec.Code, rec.Body)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/invites/accept", map[string]string{"token": token, "password": "senha-da-ana"}, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("accept = %d %s", rec.Code, rec.Body)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/invites/accept", map[string]string{"token": token, "password": "outra-senha-1"}, nil)
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Fatalf("reuso = %d %s", rec.Code, rec.Body)
	}

	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "Ana.Souza.5A", "password": "senha-da-ana"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login por usuário = %d %s", rec.Code, rec.Body)
	}
	user := decodeMap(t, rec)["user"].(map[string]any)
	if user["username"] != "ana.souza.5a" || user["role"] != "aluno" {
		t.Errorf("user = %v", user)
	}
	if _, ok := user["email"]; ok {
		t.Errorf("e-mail vazio não deveria aparecer: %v", user)
	}
}

// IV-06, IV-12: token inválido, vazio ou corpo ruim nunca revela o motivo.
func TestInviteHTTPInvalidToken(t *testing.T) {
	h := newInviteHarness(t)
	for _, tok := range []string{"", "nao-existe", strings.Repeat("a", 43)} {
		rec := doJSON(h.handler, http.MethodPost, "/v1/auth/invites/inspect", map[string]string{"token": tok}, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("inspect(%q) = %d", tok, rec.Code)
		}
		msg := rec.Body.String()
		if !strings.Contains(msg, "convite inválido ou expirado") {
			t.Errorf("mensagem = %s", msg)
		}
	}
	rec := doJSON(h.handler, http.MethodPost, "/v1/auth/invites/accept", map[string]string{"token": "x", "password": "senha-forte-1"}, nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("accept inválido = %d", rec.Code)
	}
}

// IV-09: as rotas só aceitam POST (token fora da URL).
func TestInviteHTTPRejectsGet(t *testing.T) {
	h := newInviteHarness(t)
	rec := doJSON(h.handler, http.MethodGet, "/v1/auth/invites/inspect?token=abc", nil, nil)
	if rec.Code == http.StatusOK {
		t.Fatalf("GET aceito = %d", rec.Code)
	}
}

// IV-10: limite por IP devolve 429.
func TestInviteHTTPRateLimitedByIP(t *testing.T) {
	h := newInviteHarness(t)
	h.server.SetInviteRateLimit(2, time.Minute)
	handler := h.server.Handler()
	for i := 0; i < 2; i++ {
		rec := doJSON(handler, http.MethodPost, "/v1/auth/invites/inspect", map[string]string{"token": "x"}, nil)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("chamada %d = %d", i+1, rec.Code)
		}
	}
	rec := doJSON(handler, http.MethodPost, "/v1/auth/invites/accept", map[string]string{"token": "x", "password": "senha-forte-1"}, nil)
	if rec.Code != http.StatusTooManyRequests || errorCode(t, rec) != "rate_limited" {
		t.Fatalf("terceira chamada = %d %s", rec.Code, rec.Body)
	}
	// O login não usa esse limite.
	rec = doJSON(handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "x@y.z", "password": "senha-forte-1"}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login afetado pelo limite de convite = %d", rec.Code)
	}
}

// SC-03 pela borda HTTP: escola suspensa → 401 no login.
func TestLoginHTTPSuspendedSchool(t *testing.T) {
	h := newInviteHarness(t)
	ctx := context.Background()
	if err := h.ids.CreateUser(ctx, domainid.User{ID: "usr_p", Email: "p@escola.com", Name: "P", Role: lessonplan.RoleProfessor, TenantID: "sch_a"}, "senha-ppp-1"); err != nil {
		t.Fatal(err)
	}
	sc, _ := h.repo.FindSchool(ctx, "sch_a")
	_ = sc.SetStatus(school.StatusSuspended, time.Now())
	_ = h.repo.UpdateSchool(ctx, sc)
	rec := doJSON(h.handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "p@escola.com", "password": "senha-ppp-1"}, nil)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "school_suspended" || !strings.Contains(rec.Body.String(), "acesso da sua escola está desativado") {
		t.Fatalf("login com escola suspensa = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "p@escola.com", "password": "errada-123"}, nil)
	if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "unauthenticated" {
		t.Fatalf("senha errada com escola suspensa = %d, quer 401 genérico", rec.Code)
	}

	// Conta desativada: 403 com motivo próprio só com a senha certa.
	if _, err := h.ids.SetUserStatus(ctx, "usr_p", domainid.StatusDisabled); err != nil {
		t.Fatal(err)
	}
	_ = sc.SetStatus(school.StatusActive, time.Now())
	_ = h.repo.UpdateSchool(ctx, sc)
	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "p@escola.com", "password": "senha-ppp-1"}, nil)
	if rec.Code != http.StatusForbidden || errorCode(t, rec) != "account_disabled" || !strings.Contains(rec.Body.String(), "Sua conta está desativada") {
		t.Fatalf("conta desativada = %d %s", rec.Code, rec.Body)
	}
	rec = doJSON(h.handler, http.MethodPost, "/v1/auth/login", map[string]string{"login": "ninguem@escola.com", "password": "senha-ppp-1"}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login inexistente = %d, quer 401 genérico", rec.Code)
	}
}

func TestInviteHTTPWithoutIdentity(t *testing.T) {
	srv := httpapi.NewServer(httpapi.Deps{}, httpapi.NewDevAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	for _, path := range []string{"/v1/auth/invites/inspect", "/v1/auth/invites/accept"} {
		rec := doJSON(srv.Handler(), http.MethodPost, path, map[string]string{"token": "x"}, nil)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s sem identidade = %d", path, rec.Code)
		}
	}
}

// Regressão (auditoria #7, IV-10): atrás de proxy confiável o limite é por
// cliente (X-Forwarded-For); sem proxy configurado o cabeçalho é ignorado.
func TestInviteRateLimitBehindTrustedProxy(t *testing.T) {
	call := func(handler http.Handler, xff string) int {
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/invites/inspect", strings.NewReader(`{"token":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "10.0.0.5:4321"
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	h := newInviteHarness(t)
	proxies, err := httpapi.ParseTrustedProxies("10.0.0.0/8, 192.168.1.1")
	if err != nil {
		t.Fatal(err)
	}
	h.server.SetTrustedProxies(proxies).SetInviteRateLimit(1, time.Minute)
	handler := h.server.Handler()
	if call(handler, "203.0.113.1") != http.StatusNotFound || call(handler, "203.0.113.2, 10.0.0.9") != http.StatusNotFound {
		t.Fatal("clientes diferentes atrás do mesmo proxy foram limitados juntos")
	}
	if call(handler, "203.0.113.1") != http.StatusTooManyRequests {
		t.Fatal("o mesmo cliente deveria ser limitado")
	}

	// Sem proxy confiável, X-Forwarded-For forjado não escapa do limite.
	plain := newInviteHarness(t)
	plain.server.SetInviteRateLimit(1, time.Minute)
	ph := plain.server.Handler()
	call(ph, "1.1.1.1")
	if call(ph, "2.2.2.2") != http.StatusTooManyRequests {
		t.Fatal("X-Forwarded-For sem proxy confiável não pode mudar a chave")
	}

	if _, err := httpapi.ParseTrustedProxies("nao-e-ip"); err == nil {
		t.Fatal("CIDR inválido aceito")
	}
}
