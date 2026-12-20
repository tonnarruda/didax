package httpapi

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testPhase14Server(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a15", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "admin@escola.didax", Name: "Administração Demo", Role: identity.RoleAdmin, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "resp@escola.didax", Name: "Responsável Demo", Role: identity.RoleGuardian, PasswordHash: hash, Status: identity.StatusActive})
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	_ = store.InsertStudent(ctx, *st)
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil, Extra{
		Guardians: guardians.New(store, campusSvc, sys.RealClock{}),
	})
}

func TestPhase14GuardianPortalAndPrivacy(t *testing.T) {
	h := testPhase14Server(t)
	adminLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "admin@escola.didax", "password": "Didax!demo"}, nil)
	admin := cookieFrom(t, adminLogin)
	linked := do(t, h, http.MethodPost, "/v1/guardians/links", "demo.localhost:5173", map[string]any{"guardian_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a16", "student_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42"}, admin)
	if linked.Code != http.StatusCreated {
		t.Fatalf("vínculo = %d %s", linked.Code, linked.Body.String())
	}
	respLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "resp@escola.didax", "password": "Didax!demo"}, nil)
	resp := cookieFrom(t, respLogin)
	portal := do(t, h, http.MethodGet, "/v1/guardian/portal", "demo.localhost:5173", nil, resp)
	if portal.Code != http.StatusOK {
		t.Fatalf("portal = %d %s", portal.Code, portal.Body.String())
	}
	anon := do(t, h, http.MethodGet, "/v1/guardian/portal", "demo.localhost:5173", nil, nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anônimo = %d", anon.Code)
	}
}
