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
	"github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testPhase12Server(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive})
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	class, err := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	_ = class.Assign("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil, Extra{
		Quizzes: quizzes.New(store, campusSvc, sys.RealClock{}),
	})
}

func TestPhase12QuizLiveAndJoin(t *testing.T) {
	h := testPhase12Server(t)
	login := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "ana@escola.didax", "password": "Didax!demo"}, nil)
	ana := cookieFrom(t, login)
	created := do(t, h, http.MethodPost, "/v1/quizzes", "demo.localhost:5173", map[string]any{"title": "Frações", "subject": "Matemática", "grade": "5º ano"}, ana)
	if created.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", created.Code, created.Body.String())
	}
	alunoLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "aluno@escola.didax", "password": "Didax!demo"}, nil)
	aluno := cookieFrom(t, alunoLogin)
	hidden := do(t, h, http.MethodGet, "/v1/quizzes", "demo.localhost:5173", nil, aluno)
	if hidden.Code != http.StatusForbidden {
		t.Fatalf("aluno listou quizzes = %d", hidden.Code)
	}
	anon := do(t, h, http.MethodGet, "/v1/quizzes", "demo.localhost:5173", nil, nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anônimo = %d", anon.Code)
	}
}
