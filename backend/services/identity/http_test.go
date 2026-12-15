package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/token"
	"github.com/tonnarruda/didax/backend/shared/mongox/mongotest"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

const goodPw = "Senha-forte-1"

type server struct {
	t      *testing.T
	m      *Module
	srv    *httptest.Server
	client *http.Client
	logs   *bytes.Buffer
}

func newServer(t *testing.T, secure bool) *server {
	t.Helper()
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	m := New(mongotest.Database(t), sys.SystemClock{}, Config{
		Issuer: "didax", Audience: "didax-api", AccessTTL: 15 * time.Minute, RefreshTTL: 168 * time.Hour,
		InviteTTL: 336 * time.Hour, BcryptCost: 4, AppBaseURL: "https://app.didax.test", CookieSecure: secure,
	})
	if err := m.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	gw := gateway.New(gateway.Config{Auth: m.Authenticator(), Memberships: m.MembershipVerifier()}, m)
	srv := httptest.NewServer(gw)
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return &server{t: t, m: m, srv: srv, client: &http.Client{Jar: jar}, logs: &logs}
}

type resp struct {
	status int
	header http.Header
	body   map[string]any
	raw    string
}

func (s *server) do(method, path, body, access, school string) resp {
	s.t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, _ := http.NewRequest(method, s.srv.URL+path, r)
	if access != "" {
		req.Header.Set("Authorization", "Bearer "+access)
	}
	if school != "" {
		req.Header.Set(gateway.SchoolHeader, school)
	}
	res, err := s.client.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := resp{status: res.StatusCode, header: res.Header, raw: string(b)}
	_ = json.Unmarshal(b, &out.body)
	return out
}

// admin cria um platform admin com senha e devolve o access token.
func (s *server) admin(email, username string) string {
	s.t.Helper()
	ctx := context.Background()
	hash, _ := token.NewHasher(4).Hash(goodPw)
	u, err := s.m.repo.CreateUser(ctx, domain.User{Name: "Ops Didax", Email: email, Username: username, PasswordHash: hash, IsActive: true, IsPlatformAdmin: true, CreatedAt: time.Now()})
	if err != nil {
		s.t.Fatal(err)
	}
	_ = u
	r := s.do("POST", "/api/v1/auth/login", `{"login":"`+username+`","password":"`+goodPw+`"}`, "", "")
	if r.status != 200 {
		s.t.Fatalf("login do admin: %d %s", r.status, r.raw)
	}
	return r.body["token"].(string)
}

// inviteAndAccept: o backoffice convida, a pessoa aceita com senha; devolve o token dela.
func (s *server) inviteAndAccept(opsToken, school, email, name, role string) (string, map[string]any) {
	s.t.Helper()
	r := s.do("POST", "/api/v1/backoffice/schools/"+school+"/invites", `{"email":"`+email+`","name":"`+name+`","role":"`+role+`"}`, opsToken, "")
	if r.status != 201 {
		s.t.Fatalf("convite: %d %s", r.status, r.raw)
	}
	link := r.body["link"].(string)
	tok := link[strings.LastIndex(link, "/")+1:]
	a := s.do("POST", "/api/v1/auth/invites/"+tok+"/accept", `{"password":"`+goodPw+`"}`, "", "")
	if a.status != 200 {
		s.t.Fatalf("aceite: %d %s", a.status, a.raw)
	}
	return a.body["token"].(string), r.body
}

func (s *server) refreshCookie() *http.Cookie {
	for _, c := range s.client.Jar.Cookies(mustURL(s.srv.URL + "/api/v1/auth/refresh")) {
		if c.Name == "didax_refresh" {
			return c
		}
	}
	return nil
}

func setCookieHeader(r resp) string {
	for _, v := range r.header.Values("Set-Cookie") {
		if strings.HasPrefix(v, "didax_refresh=") {
			return v
		}
	}
	return ""
}

// BR-25: a lista exata de rotas públicas.
func TestIntegrationBR25PublicRoutes(t *testing.T) {
	s := newServer(t, false)
	gw := gateway.New(gateway.Config{Auth: s.m.Authenticator(), Memberships: s.m.MembershipVerifier()}, s.m)
	want := "GET /api/v1/auth/invites/{token},GET /api/v1/healthz,POST /api/v1/auth/invites/{token}/accept," +
		"POST /api/v1/auth/login,POST /api/v1/auth/logout,POST /api/v1/auth/refresh"
	if got := strings.Join(gw.PublicRoutes(), ","); got != want {
		t.Fatalf("rotas públicas:\n%s\nquero\n%s", got, want)
	}
	for _, r := range gw.Routes() {
		if strings.HasPrefix(r, "DELETE /api/v1/auth") {
			t.Errorf("rota de remoção em /auth: %s", r)
		}
	}
}

// AC-20 (HTTP) e BR-33: resposta do login e atributos do cookie.
func TestIntegrationHTTPLoginAndCookie(t *testing.T) {
	for _, secure := range []bool{false, true} {
		s := newServer(t, secure)
		ops := s.admin("ops@didax.com.br", "ops.didax")
		_ = ops
		r := s.do("POST", "/api/v1/auth/login", `{"login":"OPS@didax.com.br","password":"`+goodPw+`"}`, "", "")
		if r.status != 200 || r.body["expiresIn"] != float64(900) {
			t.Fatalf("login: %d %s", r.status, r.raw)
		}
		user := r.body["user"].(map[string]any)
		if user["username"] != "ops.didax" || user["isPlatformAdmin"] != true || user["passwordHash"] != nil {
			t.Fatalf("user: %v", user)
		}
		if _, ok := r.body["memberships"].([]any); !ok {
			t.Fatalf("memberships deveria ser lista: %s", r.raw)
		}
		c := setCookieHeader(r)
		for _, attr := range []string{"Path=/api/v1/auth", "Max-Age=604", "HttpOnly", "SameSite=Lax"} {
			if !strings.Contains(c, attr) {
				t.Errorf("secure=%v: cookie sem %q: %s", secure, attr, c)
			}
		}
		if strings.Contains(c, "Secure") != secure {
			t.Errorf("secure=%v: atributo Secure errado: %s", secure, c)
		}
		if strings.Contains(r.raw, s.refreshCookie().Value) {
			t.Error("o refresh token apareceu no corpo da resposta")
		}
	}
}

func TestIntegrationHTTPSessionFlow(t *testing.T) {
	s := newServer(t, false)
	ops := s.admin("ops@didax.com.br", "ops.didax")

	me := s.do("GET", "/api/v1/auth/me", "", ops, "")
	if me.status != 200 || me.body["user"].(map[string]any)["email"] != "ops@didax.com.br" {
		t.Fatalf("me: %d %s", me.status, me.raw)
	}
	if r := s.do("GET", "/api/v1/auth/me", "", "", ""); r.status != 401 {
		t.Fatalf("me sem token: %d", r.status)
	}
	before := s.refreshCookie().Value
	r := s.do("POST", "/api/v1/auth/refresh", "", "", "")
	if r.status != 200 || r.body["token"] == "" || s.refreshCookie().Value == before {
		t.Fatalf("refresh: %d %s", r.status, r.raw)
	}
	if r := s.do("POST", "/api/v1/auth/password", `{"currentPassword":"`+goodPw+`","newPassword":"Outra-senha-2"}`, ops, ""); r.status != 204 {
		t.Fatalf("troca de senha: %d %s", r.status, r.raw)
	}
	if r := s.do("POST", "/api/v1/auth/refresh", "", "", ""); r.status != 200 {
		t.Fatalf("a sessão atual deveria sobreviver à troca de senha: %d %s", r.status, r.raw)
	}
	lo := s.do("POST", "/api/v1/auth/logout", "", "", "")
	if lo.status != 204 || !strings.Contains(setCookieHeader(lo), "Max-Age=0") {
		t.Fatalf("logout: %d %q", lo.status, setCookieHeader(lo))
	}
	if r := s.do("POST", "/api/v1/auth/refresh", "", "", ""); r.status != 401 {
		t.Fatalf("refresh depois do logout: %d", r.status)
	}
	if r := s.do("POST", "/api/v1/auth/login", `{"login":"ops.didax","password":"`+goodPw+`"}`, "", ""); r.status != 401 || r.body["error"].(map[string]any)["message"] != "Login ou senha incorretos." {
		t.Fatalf("senha antiga: %d %s", r.status, r.raw)
	}
	if r := s.do("POST", "/api/v1/auth/login", `{"login":"ops.didax","senha":"x"}`, "", ""); r.status != 422 {
		t.Fatalf("campo desconhecido: %d", r.status)
	}
}

// AC-22 (HTTP): 429 com Retry-After.
func TestIntegrationHTTPLockout(t *testing.T) {
	s := newServer(t, false)
	s.admin("ops@didax.com.br", "ops.didax")
	for range 10 {
		s.do("POST", "/api/v1/auth/login", `{"login":"ops.didax","password":"errada-errada"}`, "", "")
	}
	r := s.do("POST", "/api/v1/auth/login", `{"login":"ops.didax","password":"`+goodPw+`"}`, "", "")
	if r.status != 429 || r.header.Get("Retry-After") == "" || r.body["error"].(map[string]any)["code"] != "RATE_LIMITED" {
		t.Fatalf("bloqueio: %d %q %s", r.status, r.header.Get("Retry-After"), r.raw)
	}
}

// Fluxo de convites e membros pela API, inclusive o AC-39 do lado do gateway.
func TestIntegrationHTTPInvitesAndMembers(t *testing.T) {
	s := newServer(t, false)
	ops := s.admin("ops@didax.com.br", "ops.didax")
	school := bson.NewObjectID().Hex()

	admin, _ := s.inviteAndAccept(ops, school, "diretora@escola.com", "Ana Lima", "SCHOOL_ADMIN")
	coord, _ := s.inviteAndAccept(ops, school, "coord@escola.com", "Bia Souza", "COORDINATOR")

	// AC-39: admin da escola na rota do backoffice → 403.
	if r := s.do("POST", "/api/v1/backoffice/schools/"+school+"/invites", `{"email":"x@x.io","name":"X Y","role":"TEACHER"}`, admin, ""); r.status != 403 {
		t.Fatalf("admin de escola no backoffice: %d", r.status)
	}
	// Coordenador convida professor pela rota da escola.
	inv := s.do("POST", "/api/v1/schools/current/invites", `{"email":"prof@escola.com","name":"Cid Melo","role":"TEACHER"}`, coord, school)
	if inv.status != 201 || inv.body["member"].(map[string]any)["username"] != "cid.melo" {
		t.Fatalf("convite do coordenador: %d %s", inv.status, inv.raw)
	}
	link := inv.body["link"].(string)
	tok := link[strings.LastIndex(link, "/")+1:]
	p := s.do("GET", "/api/v1/auth/invites/"+tok, "", "", "")
	if p.status != 200 || p.body["needsPassword"] != true || p.body["username"] != "cid.melo" {
		t.Fatalf("preview: %d %s", p.status, p.raw)
	}
	if r := s.do("POST", "/api/v1/schools/current/invites", `{"email":"c2@escola.com","name":"Coord Dois","role":"COORDINATOR"}`, admin, school); r.status != 403 {
		t.Fatalf("admin convida coordenador: %d", r.status)
	}

	list := s.do("GET", "/api/v1/schools/current/invites", "", admin, school)
	if list.status != 200 || len(list.body["items"].([]any)) != 1 {
		t.Fatalf("convites pendentes: %d %s", list.status, list.raw)
	}
	inviteID := inv.body["inviteId"].(string)
	if r := s.do("DELETE", "/api/v1/schools/current/invites/"+inviteID, "", admin, school); r.status != 204 {
		t.Fatalf("revogar: %d %s", r.status, r.raw)
	}
	if r := s.do("GET", "/api/v1/auth/invites/"+tok, "", "", ""); r.status != 404 {
		t.Fatalf("convite revogado: %d", r.status)
	}

	members := s.do("GET", "/api/v1/schools/current/members?status=ACTIVE", "", coord, school)
	if members.status != 200 || len(members.body["items"].([]any)) != 2 {
		t.Fatalf("membros ativos: %d %s", members.status, members.raw)
	}
	coordID := ""
	for _, it := range members.body["items"].([]any) {
		m := it.(map[string]any)
		if m["role"] == "COORDINATOR" {
			coordID = m["userId"].(string)
		}
	}
	if r := s.do("PATCH", "/api/v1/schools/current/members/"+coordID, `{"status":"SUSPENDED"}`, admin, school); r.status != 200 || r.body["status"] != "SUSPENDED" {
		t.Fatalf("admin suspende coordenador: %d %s", r.status, r.raw)
	}
	if r := s.do("GET", "/api/v1/schools/current/members", "", coord, school); r.status != 403 {
		t.Fatalf("coordenador suspenso: %d", r.status)
	}
	if r := s.do("PATCH", "/api/v1/backoffice/schools/"+school+"/members/"+coordID, `{"status":"ACTIVE"}`, ops, ""); r.status != 200 {
		t.Fatalf("backoffice reativa: %d %s", r.status, r.raw)
	}
	if r := s.do("GET", "/api/v1/backoffice/schools/"+school+"/members", "", ops, ""); r.status != 200 || len(r.body["items"].([]any)) != 3 {
		t.Fatalf("membros pelo backoffice: %d %s", r.status, r.raw)
	}
	sel := s.do("POST", "/api/v1/auth/select-school", `{"schoolId":"`+school+`"}`, admin, "")
	if sel.status != 200 || sel.body["role"] != "SCHOOL_ADMIN" {
		t.Fatalf("select-school: %d %s", sel.status, sel.raw)
	}
	if r := s.do("POST", "/api/v1/auth/select-school", `{"schoolId":"`+bson.NewObjectID().Hex()+`"}`, admin, ""); r.status != 403 {
		t.Fatalf("select-school sem vínculo: %d", r.status)
	}
}

// AC-29 (HTTP): quem já tem senha aceita logado, pela credencial opcional da rota pública.
func TestIntegrationHTTPAcceptLoggedIn(t *testing.T) {
	s := newServer(t, false)
	ops := s.admin("ops@didax.com.br", "ops.didax")
	schoolA, schoolB := bson.NewObjectID().Hex(), bson.NewObjectID().Hex()
	prof, _ := s.inviteAndAccept(ops, schoolA, "prof@escola.com", "Cid Melo", "TEACHER")
	inv := s.do("POST", "/api/v1/backoffice/schools/"+schoolB+"/invites", `{"email":"prof@escola.com","name":"Cid Melo","role":"TEACHER"}`, ops, "")
	link := inv.body["link"].(string)
	tok := link[strings.LastIndex(link, "/")+1:]
	if r := s.do("POST", "/api/v1/auth/invites/"+tok+"/accept", "", "", ""); r.status != 403 {
		t.Fatalf("sem login: %d %s", r.status, r.raw)
	}
	r := s.do("POST", "/api/v1/auth/invites/"+tok+"/accept", "", prof, "")
	if r.status != 200 || r.body["membership"].(map[string]any)["status"] != "ACTIVE" {
		t.Fatalf("logado: %d %s", r.status, r.raw)
	}
}

// AC-34 (HTTP): nenhum log do fluxo inteiro tem senha, token, cookie ou e-mail completo.
func TestIntegrationAC34HTTPLogs(t *testing.T) {
	s := newServer(t, false)
	ops := s.admin("tonarruda@didax.com.br", "ops.didax")
	school := bson.NewObjectID().Hex()
	inv := s.do("POST", "/api/v1/backoffice/schools/"+school+"/invites", `{"email":"prof.secreta@escola.com","name":"Cid Melo","role":"TEACHER"}`, ops, "")
	link := inv.body["link"].(string)
	inviteTok := link[strings.LastIndex(link, "/")+1:]
	s.do("GET", "/api/v1/auth/invites/"+inviteTok, "", "", "")
	acc := s.do("POST", "/api/v1/auth/invites/"+inviteTok+"/accept", `{"password":"`+goodPw+`"}`, "", "")
	refresh := s.refreshCookie().Value
	s.do("POST", "/api/v1/auth/login", `{"login":"prof.secreta@escola.com","password":"errada-errada"}`, "", "")
	s.do("POST", "/api/v1/auth/refresh", "", "", "")
	s.do("POST", "/api/v1/auth/password", `{"currentPassword":"`+goodPw+`","newPassword":"Outra-senha-2"}`, acc.body["token"].(string), "")
	s.do("GET", "/api/v1/auth/invites/"+inviteTok+"/inexistente", "", "", "")

	logs := s.logs.String()
	if !strings.Contains(logs, `"route":"GET /api/v1/auth/invites/{token}"`) {
		t.Fatalf("o log de acesso deveria registrar a rota, não o caminho:\n%s", logs)
	}
	for _, secret := range []string{goodPw, "errada-errada", "Outra-senha-2", inviteTok, refresh, ops, acc.body["token"].(string),
		"tonarruda@didax.com.br", "prof.secreta@escola.com"} {
		if strings.Contains(logs, secret) {
			t.Errorf("log vazou %q", secret)
		}
	}
}

func mustURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}
