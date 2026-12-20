package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/credits"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testPhase13Server(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, CreditQuota: 50, CreditMode: "shadow"})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "celia@escola.didax", Name: "Coord. Célia Mendes", Role: identity.RoleCoordinator, PasswordHash: hash, Status: identity.StatusActive})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil, Extra{
		Credits: credits.New(store, campusSvc, sys.RealClock{}),
	})
}

func TestPhase13CreditsVisibility(t *testing.T) {
	h := testPhase13Server(t)
	anaLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "ana@escola.didax", "password": "Didax!demo"}, nil)
	ana := cookieFrom(t, anaLogin)
	hidden := do(t, h, http.MethodGet, "/v1/ai/credits", "demo.localhost:5173", nil, ana)
	if hidden.Code != http.StatusForbidden {
		t.Fatalf("professor viu créditos = %d %s", hidden.Code, hidden.Body.String())
	}
	coordLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "celia@escola.didax", "password": "Didax!demo"}, nil)
	coord := cookieFrom(t, coordLogin)
	view := do(t, h, http.MethodGet, "/v1/ai/credits", "demo.localhost:5173", nil, coord)
	if view.Code != http.StatusOK {
		t.Fatalf("coordenação = %d %s", view.Code, view.Body.String())
	}
	anon := do(t, h, http.MethodGet, "/v1/ai/credits", "demo.localhost:5173", nil, nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anônimo = %d", anon.Code)
	}
}
