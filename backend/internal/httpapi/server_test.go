package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testServer(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "sch_demo", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "sch_outra", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "usr_ana", TenantID: "sch_demo", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "usr_bruno", TenantID: "sch_outra", Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertOperator(ctx, identity.Operator{ID: "op_nina", Email: "nina@didax", Name: "Nina", PasswordHash: hash, Status: identity.StatusActive})
	return New(auth.New(store, sys.RealClock{}), store)
}

func do(t *testing.T, h http.Handler, method, path, host string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Host = host
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cookieFrom(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == CookieName {
			return c
		}
	}
	t.Fatal("cookie de sessão ausente")
	return nil
}

func TestHostEndpoint(t *testing.T) {
	h := testServer(t)

	rec := do(t, h, http.MethodGet, "/v1/host", "demo.localhost:5173", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var schoolHost map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &schoolHost); err != nil {
		t.Fatal(err)
	}
	if schoolHost["kind"] != "school" || schoolHost["slug"] != "demo" {
		t.Fatalf("host escola = %v", schoolHost)
	}

	rec = do(t, h, http.MethodGet, "/v1/host", "admin.localhost:5173", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin status = %d", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/host", "localhost:5173", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("host desconhecido = %d, quer 404", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/host", "fantasma.localhost:5173", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("escola inexistente = %d, quer 404", rec.Code)
	}
}

func TestLoginAndIsolation(t *testing.T) {
	h := testServer(t)

	rec := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login = %d %s", rec.Code, rec.Body.String())
	}
	cookie := cookieFrom(t, rec)
	if cookie.Domain != "" {
		t.Fatalf("cookie preso ao host, Domain=%q", cookie.Domain)
	}

	rec = do(t, h, http.MethodGet, "/v1/auth/me", "demo.localhost:5173", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("me = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/auth/me", "outra.localhost:5173", nil, cookie)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me em outro host = %d, quer 401", rec.Code)
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "bruno@outra.didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("login cruzado = %d, quer 401", rec.Code)
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/login", "admin.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("escola no admin = %d, quer 401", rec.Code)
	}
}

func TestAdminSelectSchool(t *testing.T) {
	h := testServer(t)

	rec := do(t, h, http.MethodPost, "/v1/auth/login", "admin.localhost:5173", map[string]string{
		"login": "nina@didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login admin = %d %s", rec.Code, rec.Body.String())
	}
	cookie := cookieFrom(t, rec)

	rec = do(t, h, http.MethodGet, "/v1/school/context", "admin.localhost:5173", nil, cookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("contexto sem escola = %d, quer 403", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/admin/schools", "admin.localhost:5173", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("listar escolas = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodPost, "/v1/admin/schools/sch_demo/select", "admin.localhost:5173", map[string]string{}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("escolher escola = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/school/context", "admin.localhost:5173", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("contexto = %d %s", rec.Code, rec.Body.String())
	}
	var ctxBody map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &ctxBody); err != nil {
		t.Fatal(err)
	}
	if ctxBody["tenant_id"] != "sch_demo" {
		t.Fatalf("tenant = %v", ctxBody["tenant_id"])
	}

	rec = do(t, h, http.MethodGet, "/v1/admin/schools", "demo.localhost:5173", nil, cookie)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin no host da escola = %d, quer 401", rec.Code)
	}
}

func TestSchoolContextUsesHostTenant(t *testing.T) {
	h := testServer(t)

	rec := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	cookie := cookieFrom(t, rec)

	rec = do(t, h, http.MethodGet, "/v1/school/context", "demo.localhost:5173", nil, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("contexto = %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["tenant_id"] != "sch_demo" {
		t.Fatalf("tenant do host = %v", body["tenant_id"])
	}
	if body["role"] != "professor" {
		t.Fatalf("papel = %v", body["role"])
	}
	modules, _ := body["modules"].([]any)
	if len(modules) == 0 {
		t.Fatal("módulos da escola devem vir no contexto")
	}
}
