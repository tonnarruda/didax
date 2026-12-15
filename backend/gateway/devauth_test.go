package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

const school = "507f1f77bcf86cd799439011"

func TestNewDevHeaderAuthenticatorBR10(t *testing.T) {
	for _, e := range []string{"local", "test"} {
		if _, err := NewDevHeaderAuthenticator(e); err != nil {
			t.Errorf("ENV=%s: %v", e, err)
		}
	}
	for _, e := range []string{"production", "", "staging"} {
		a, err := NewDevHeaderAuthenticator(e)
		if err == nil || a != nil || !strings.Contains(err.Error(), "BR-10") {
			t.Errorf("ENV=%q: a=%v err=%v, quero recusa citando BR-10", e, a, err)
		}
	}
}

// BR-09.
func TestDevHeaderAuthenticate(t *testing.T) {
	cases := []struct {
		name    string
		headers map[string]string
		want    reqctx.RequestContext
		fail    bool
	}{
		{name: "sem usuário", headers: nil, fail: true},
		{name: "só usuário", headers: map[string]string{DevUserHeader: "u1"}, want: reqctx.RequestContext{UserID: "u1"}},
		{name: "platform admin", headers: map[string]string{DevUserHeader: "ops", DevPlatformAdminHeader: "true"},
			want: reqctx.RequestContext{UserID: "ops", IsPlatformAdmin: true}},
		{name: "admin false explícito", headers: map[string]string{DevUserHeader: "u1", DevPlatformAdminHeader: "false"},
			want: reqctx.RequestContext{UserID: "u1"}},
		{name: "papel e escola", headers: map[string]string{DevUserHeader: "u1", DevRoleHeader: "TEACHER", DevSchoolHeader: school},
			want: reqctx.RequestContext{UserID: "u1", Role: reqctx.RoleTeacher, ActiveSchoolID: school}},
		{name: "usuário mal formado", headers: map[string]string{DevUserHeader: "u 1"}, fail: true},
		{name: "usuário longo", headers: map[string]string{DevUserHeader: strings.Repeat("u", 65)}, fail: true},
		{name: "admin inválido", headers: map[string]string{DevUserHeader: "u1", DevPlatformAdminHeader: "yes"}, fail: true},
		{name: "papel sem escola", headers: map[string]string{DevUserHeader: "u1", DevRoleHeader: "TEACHER"}, fail: true},
		{name: "escola sem papel", headers: map[string]string{DevUserHeader: "u1", DevSchoolHeader: school}, fail: true},
		{name: "papel desconhecido", headers: map[string]string{DevUserHeader: "u1", DevRoleHeader: "STUDENT", DevSchoolHeader: school}, fail: true},
		{name: "papel em minúsculas", headers: map[string]string{DevUserHeader: "u1", DevRoleHeader: "teacher", DevSchoolHeader: school}, fail: true},
		{name: "escola mal formada", headers: map[string]string{DevUserHeader: "u1", DevRoleHeader: "TEACHER", DevSchoolHeader: "escola-1"}, fail: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/x", nil)
			for k, v := range c.headers {
				r.Header.Set(k, v)
			}
			got, err := DevHeaderAuthenticator{}.Authenticate(r)
			if c.fail {
				if !errs.Is(err, errs.Unauthenticated) {
					t.Fatalf("erro = %v, quero Unauthenticated", err)
				}
				if got != (reqctx.RequestContext{}) {
					t.Fatalf("com erro, rc deveria ser zero: %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Fatalf("rc = %+v, quero %+v", got, c.want)
			}
		})
	}
}

// AC-10 com o autenticador real: toda rota exceto healthz sem X-Dev-User-Id → 401.
func TestAC10WithDevHeaderAuthenticator(t *testing.T) {
	captureLogs(t)
	auth, err := NewDevHeaderAuthenticator("test")
	if err != nil {
		t.Fatal(err)
	}
	g := New(Config{Auth: auth}, testModule())

	for _, p := range []string{"/api/v1/curriculum/grade-levels", "/api/v1/backoffice/curriculum/subjects/MAT", "/api/v1/nao-existe"} {
		if rec := do(g, call{method: "GET", path: p}); rec.Code != 401 || errorCode(t, rec) != "UNAUTHENTICATED" {
			t.Errorf("GET %s sem cabeçalho = %d", p, rec.Code)
		}
	}
	if rec := do(g, call{method: "GET", path: HealthPath}); rec.Code != 200 {
		t.Errorf("healthz = %d, quero 200", rec.Code)
	}
	ok := do(g, call{method: "GET", path: "/api/v1/curriculum/grade-levels", headers: map[string]string{DevUserHeader: "u1"}})
	if ok.Code != 200 {
		t.Errorf("com X-Dev-User-Id = %d", ok.Code)
	}
	admin := map[string]string{DevUserHeader: "ops", DevPlatformAdminHeader: "true"}
	if rec := do(g, call{method: "PUT", path: "/api/v1/backoffice/curriculum/subjects/MAT", headers: admin}); rec.Code != 200 {
		t.Errorf("backoffice com admin = %d", rec.Code)
	}
	if rec := do(g, call{method: "PUT", path: "/api/v1/backoffice/curriculum/subjects/MAT", headers: map[string]string{DevUserHeader: "u1"}}); rec.Code != 403 {
		t.Errorf("backoffice sem admin = %d, quero 403", rec.Code)
	}
}
