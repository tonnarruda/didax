package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

const (
	schoolA = "507f1f77bcf86cd799439011"
	schoolB = "507f1f77bcf86cd799439022"
)

// fakeVerifier: u1 é TEACHER ativo na escola A; o resto não tem vínculo.
type fakeVerifier struct{ calls int }

func (f *fakeVerifier) ActiveRole(_ context.Context, userID, schoolID string) (reqctx.Role, error) {
	f.calls++
	if userID == "u1" && schoolID == schoolA {
		return reqctx.RoleTeacher, nil
	}
	return "", errs.NewForbidden("sem acesso a esta escola")
}

func schoolModule() Module {
	return moduleFunc(func(r *Router) {
		for _, p := range []string{
			"GET /api/v1/schools/current/members", "GET /api/v1/ai/lesson-plans", "GET /api/v1/curriculum/grade-levels",
			"GET /api/v1/backoffice/schools",
		} {
			r.HandleFunc(p, echoSchool)
		}
		r.HandlePublic("POST /api/v1/auth/login", echoSchool)
		r.HandlePublic("GET /api/v1/auth/invites/{token}", echoSchool)
	})
}

func echoSchool(w http.ResponseWriter, r *http.Request) {
	rc, _ := reqctx.From(r.Context())
	httpx.WriteJSON(w, 200, map[string]any{"userId": rc.UserID, "school": rc.ActiveSchoolID, "role": rc.Role})
}

func seen(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("corpo: %s", body)
	}
	return m
}

func jwtGateway(t *testing.T, v MembershipVerifier) *Gateway {
	t.Helper()
	captureLogs(t)
	return New(Config{Auth: fakeAuth{}, Memberships: v}, schoolModule())
}

func with(h map[string]string, kv ...string) map[string]string {
	out := map[string]string{}
	for k, v := range h {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

// BR-26: escola obrigatória e conferida nas rotas da escola.
func TestSchoolRoutesRequireActiveMembership(t *testing.T) {
	v := &fakeVerifier{}
	g := jwtGateway(t, v)
	u1 := map[string]string{"X-Test-User": "u1"}
	for _, path := range []string{"/api/v1/schools/current/members", "/api/v1/ai/lesson-plans"} {
		cases := []struct {
			name   string
			h      map[string]string
			status int
			code   string
		}{
			{"sem X-School-Id", u1, 422, "UNPROCESSABLE"},
			{"mal formado", with(u1, SchoolHeader, "escola-a"), 422, "UNPROCESSABLE"},
			{"sem vínculo", with(u1, SchoolHeader, schoolB), 403, "FORBIDDEN"},
			{"outro usuário", map[string]string{"X-Test-User": "u2", SchoolHeader: schoolA}, 403, "FORBIDDEN"},
		}
		for _, c := range cases {
			rec := do(g, call{method: "GET", path: path, headers: c.h})
			if rec.Code != c.status || errorCode(t, rec) != c.code {
				t.Errorf("%s %s: %d %s", path, c.name, rec.Code, rec.Body.String())
			}
		}
		rec := do(g, call{method: "GET", path: path, headers: with(u1, SchoolHeader, schoolA)})
		got := seen(t, rec.Body.Bytes())
		if rec.Code != 200 || got["school"] != schoolA || got["role"] != "TEACHER" {
			t.Errorf("%s com vínculo: %d %v", path, rec.Code, got)
		}
	}
	rec := do(g, call{method: "GET", path: "/api/v1/schools/current/members", headers: map[string]string{"X-Test-User": "u1"}})
	var b httpx.ErrorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	if len(b.Error.Details) != 1 || b.Error.Details[0].Field != "schoolId" || b.Error.Details[0].Reason != "required" {
		t.Errorf("details do 422: %+v", b.Error.Details)
	}
}

// BR-27: fora das rotas da escola, o cabeçalho é opcional, mas conferido se vier.
func TestSchoolHeaderOnOtherRoutes(t *testing.T) {
	g := jwtGateway(t, &fakeVerifier{})
	u1 := map[string]string{"X-Test-User": "u1"}
	rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: u1})
	if got := seen(t, rec.Body.Bytes()); rec.Code != 200 || got["school"] != "" || got["role"] != "" {
		t.Errorf("sem cabeçalho: %d %v", rec.Code, got)
	}
	rec = do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: with(u1, SchoolHeader, schoolA)})
	if got := seen(t, rec.Body.Bytes()); rec.Code != 200 || got["school"] != schoolA || got["role"] != "TEACHER" {
		t.Errorf("com vínculo: %d %v", rec.Code, got)
	}
	if rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: with(u1, SchoolHeader, schoolB)}); rec.Code != 403 {
		t.Errorf("com escola sem vínculo: %d", rec.Code)
	}
}

// BR-28: platform admin sem vínculo não entra na escola; o backoffice continua aberto.
func TestPlatformAdminHasNoSchoolAccess(t *testing.T) {
	g := jwtGateway(t, &fakeVerifier{})
	ops := map[string]string{"X-Test-User": "ops", "X-Test-Admin": "true"}
	if rec := do(g, call{method: "GET", path: "/api/v1/schools/current/members", headers: with(ops, SchoolHeader, schoolA)}); rec.Code != 403 {
		t.Errorf("platform admin na escola: %d", rec.Code)
	}
	if rec := do(g, call{method: "GET", path: "/api/v1/backoffice/schools", headers: ops}); rec.Code != 200 {
		t.Errorf("platform admin no backoffice: %d", rec.Code)
	}
}

// Com verificador, escola e papel vindos do autenticador são descartados.
func TestVerifierModeIgnoresAuthenticatorSchool(t *testing.T) {
	captureLogs(t)
	g := New(Config{Auth: authFunc(func(*http.Request) (reqctx.RequestContext, error) {
		return reqctx.RequestContext{UserID: "u2", ActiveSchoolID: schoolA, Role: reqctx.RoleSchoolAdmin}, nil
	}), Memberships: &fakeVerifier{}}, schoolModule())
	if rec := do(g, call{method: "GET", path: "/api/v1/schools/current/members"}); rec.Code != 422 {
		t.Errorf("escola imposta pelo autenticador, sem X-School-Id: %d", rec.Code)
	}
	if rec := do(g, call{method: "GET", path: "/api/v1/schools/current/members", headers: map[string]string{SchoolHeader: schoolA}}); rec.Code != 403 {
		t.Errorf("papel imposto pelo autenticador: %d (o vínculo de u2 não existe)", rec.Code)
	}
	rec := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels"})
	if got := seen(t, rec.Body.Bytes()); got["school"] != "" || got["role"] != "" {
		t.Errorf("escola do autenticador vazou: %v", got)
	}
}

// BR-30: no modo dev, escola e papel vêm do autenticador por cabeçalhos.
func TestDevModeSchoolFromHeaders(t *testing.T) {
	captureLogs(t)
	auth, _ := NewDevHeaderAuthenticator("test")
	g := New(Config{Auth: auth}, schoolModule())
	if rec := do(g, call{method: "GET", path: "/api/v1/schools/current/members", headers: map[string]string{DevUserHeader: "u9"}}); rec.Code != 422 {
		t.Errorf("dev sem escola: %d", rec.Code)
	}
	rec := do(g, call{method: "GET", path: "/api/v1/schools/current/members", headers: map[string]string{
		DevUserHeader: "u9", DevRoleHeader: "COORDINATOR", DevSchoolHeader: schoolB}})
	if got := seen(t, rec.Body.Bytes()); rec.Code != 200 || got["school"] != schoolB || got["role"] != "COORDINATOR" {
		t.Errorf("dev com escola: %d %v", rec.Code, got)
	}
}

// BR-25: rota pública não exige credencial, mas identifica quem vier com uma válida.
func TestPublicRoutes(t *testing.T) {
	v := &fakeVerifier{}
	g := jwtGateway(t, v)
	got := strings.Join(g.PublicRoutes(), ",")
	if got != "GET /api/v1/auth/invites/{token},GET /api/v1/healthz,POST /api/v1/auth/login" {
		t.Fatalf("PublicRoutes = %s", got)
	}
	if rec := do(g, call{method: "POST", path: "/api/v1/auth/login"}); rec.Code != 200 || seen(t, rec.Body.Bytes())["userId"] != "" {
		t.Errorf("anônimo: %d %s", rec.Code, rec.Body.String())
	}
	rec := do(g, call{method: "GET", path: "/api/v1/auth/invites/abc", headers: map[string]string{"X-Test-User": "u1"}})
	if rec.Code != 200 || seen(t, rec.Body.Bytes())["userId"] != "u1" {
		t.Errorf("identificado: %d %s", rec.Code, rec.Body.String())
	}
	// Credencial inválida em rota pública: segue anônimo, sem 401.
	bad := New(Config{Auth: fakeAuth{err: errs.NewUnauthenticated("expirado")}, Memberships: v}, schoolModule())
	if rec := do(bad, call{method: "POST", path: "/api/v1/auth/login"}); rec.Code != 200 {
		t.Errorf("credencial inválida em rota pública: %d", rec.Code)
	}
	// Mesmo caminho com outro método não é público.
	if rec := do(g, call{method: "GET", path: "/api/v1/auth/login"}); rec.Code != 401 {
		t.Errorf("GET em rota pública só de POST: %d", rec.Code)
	}
	if v.calls != 0 {
		t.Errorf("rota pública anônima consultou vínculo %d vezes", v.calls)
	}
}
