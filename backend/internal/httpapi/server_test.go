package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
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
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "admin@escola.didax", Name: "Administração Demo", Role: identity.RoleAdmin, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertOperator(ctx, identity.Operator{ID: "e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "nina@didax", Name: "Nina", PasswordHash: hash, Status: identity.StatusActive})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	catalog, err := bncc.LoadFirst("data/bncc.json", "../../data/bncc.json", "../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	planSvc := plans.New(store, campusSvc, catalog, ai.Fake{}, sys.RealClock{})
	assessmentSvc := assessments.New(store, campusSvc, planSvc, catalog, ai.Fake{}, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), planSvc, questions.New(store, campusSvc, catalog, ai.Fake{}, sys.RealClock{}), assessmentSvc, corrections.New(store, campusSvc, assessmentSvc, ai.Fake{}, sys.RealClock{}), nil)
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

	rec = do(t, h, http.MethodPost, "/v1/admin/schools/a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11/select", "admin.localhost:5173", map[string]string{}, cookie)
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
	if ctxBody["tenant_id"] != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" {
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
	if body["tenant_id"] != "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11" {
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

func TestLoginMessagesAndSuspendedSchool(t *testing.T) {
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	h := New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil)

	rec := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "errada",
	}, nil)
	if rec.Code != http.StatusUnauthorized || !bytes.Contains(rec.Body.Bytes(), []byte("Login ou senha incorretos.")) {
		t.Fatalf("senha errada = %d %s", rec.Code, rec.Body.String())
	}

	_ = store.UpdateSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusSuspended})
	rec = do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	if rec.Code != http.StatusForbidden || !bytes.Contains(rec.Body.Bytes(), []byte("acesso da sua escola está desativado")) {
		t.Fatalf("escola suspensa = %d %s", rec.Code, rec.Body.String())
	}
}

func TestMeDropsSessionWhenSchoolSuspends(t *testing.T) {
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	h := New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil)

	rec := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	cookie := cookieFrom(t, rec)

	_ = store.UpdateSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusSuspended})
	rec = do(t, h, http.MethodGet, "/v1/auth/me", "demo.localhost:5173", nil, cookie)
	if rec.Code != http.StatusForbidden || !bytes.Contains(rec.Body.Bytes(), []byte("school_suspended")) {
		t.Fatalf("me com escola suspensa = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/auth/me", "demo.localhost:5173", nil, cookie)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me depois da sessão cair = %d, quer 401", rec.Code)
	}
}

func TestInviteHTTPFlow(t *testing.T) {
	store := memory.New()
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive})
	_ = store.InsertUser(ctx, identity.User{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a51", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		Email: "nova@escola.didax", Name: "Nova Pessoa", Role: identity.RoleProfessor, Status: identity.StatusPending,
	})
	svc := auth.New(store, sys.RealClock{})
	issued, err := svc.IssueInvite(ctx, "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a51")
	if err != nil {
		t.Fatal(err)
	}
	campusSvc := campus.New(store, svc, sys.RealClock{})
	h := New(svc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil)

	rec := do(t, h, http.MethodPost, "/v1/auth/invites/inspect", "demo.localhost:5173", map[string]string{"token": issued.Token}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("inspect = %d %s", rec.Code, rec.Body.String())
	}
	var preview map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if preview["name"] != "Nova Pessoa" || preview["login"] != "nova@escola.didax" || preview["school_name"] != "Escola Demo" {
		t.Fatalf("preview = %v", preview)
	}
	for _, leak := range []string{"password_hash", "id", "tenant_id", "token"} {
		if _, ok := preview[leak]; ok {
			t.Fatalf("preview expõe %q", leak)
		}
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/invites/inspect", "outra.localhost:5173", map[string]string{"token": issued.Token}, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("inspect em outra escola = %d", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/v1/auth/invites/inspect?token=abc", "demo.localhost:5173", nil, nil)
	if rec.Code == http.StatusOK {
		t.Fatal("GET do convite não pode aceitar token na URL")
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/invites/accept", "demo.localhost:5173", map[string]string{
		"token": issued.Token, "password": "curta",
	}, nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("senha curta = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/invites/accept", "demo.localhost:5173", map[string]string{
		"token": issued.Token, "password": "senha-nova-1",
	}, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("accept = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "nova@escola.didax", "password": "senha-nova-1",
	}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login depois do convite = %d %s", rec.Code, rec.Body.String())
	}
}

func TestRefreshAndLogout(t *testing.T) {
	h := testServer(t)

	rec := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]string{
		"login": "ana@escola.didax", "password": "Didax!demo",
	}, nil)
	cookie := cookieFrom(t, rec)

	rec = do(t, h, http.MethodPost, "/v1/auth/refresh", "demo.localhost:5173", map[string]string{}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh = %d %s", rec.Code, rec.Body.String())
	}
	next := cookieFrom(t, rec)
	if next.Value == "" || next.Value == cookie.Value {
		t.Fatal("refresh deve emitir outro token")
	}

	rec = do(t, h, http.MethodGet, "/v1/auth/me", "demo.localhost:5173", nil, cookie)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token antigo depois do refresh = %d, quer 401", rec.Code)
	}

	rec = do(t, h, http.MethodPost, "/v1/auth/logout", "demo.localhost:5173", map[string]string{}, next)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/auth/me", "demo.localhost:5173", nil, next)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("me depois do logout = %d, quer 401", rec.Code)
	}
}
