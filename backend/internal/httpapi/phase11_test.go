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
	"github.com/tonnarruda/didax/backend/internal/app/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testPhase11Server(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleFluencia}, LiteracyWriting: true})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive})
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	class, err := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	_ = class.Assign("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Língua Portuguesa", now)
	_ = store.InsertClass(ctx, *class)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", class.TenantID, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	st.UserID = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14"
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertEnrollment(ctx, student.Enrollment{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: class.TenantID, StudentID: st.ID, ClassID: class.ID, SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), nil, nil, nil, nil, nil, Extra{
		Literacy: literacy.New(store, campusSvc, sys.RealClock{}),
	})
}

func TestPhase11LiteracyWritingReadingAndAccess(t *testing.T) {
	h := testPhase11Server(t)
	login := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "ana@escola.didax", "password": "Didax!demo"}, nil)
	ana := cookieFrom(t, login)
	rubric := do(t, h, http.MethodPost, "/v1/literacy/rubrics", "demo.localhost:5173", map[string]any{"name": "Produção 5º ano"}, ana)
	if rubric.Code != http.StatusCreated {
		t.Fatalf("rubrica = %d %s", rubric.Code, rubric.Body.String())
	}
	prompt := do(t, h, http.MethodPost, "/v1/literacy/writing/prompts", "demo.localhost:5173", map[string]any{"title": "O recreio", "genre": "narrativa"}, ana)
	if prompt.Code != http.StatusCreated {
		t.Fatalf("proposta = %d %s", prompt.Code, prompt.Body.String())
	}
	overview := do(t, h, http.MethodGet, "/v1/literacy/overview", "demo.localhost:5173", nil, ana)
	if overview.Code != http.StatusForbidden {
		t.Fatalf("professor na visão geral = %d", overview.Code)
	}
	dirLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "diretor@escola.didax", "password": "Didax!demo"}, nil)
	diretor := cookieFrom(t, dirLogin)
	mgmt := do(t, h, http.MethodGet, "/v1/literacy/overview", "demo.localhost:5173", nil, diretor)
	if mgmt.Code != http.StatusOK {
		t.Fatalf("visão geral = %d %s", mgmt.Code, mgmt.Body.String())
	}
	refuse := do(t, h, http.MethodPost, "/v1/literacy/rubrics", "demo.localhost:5173", map[string]any{"name": "X"}, diretor)
	if refuse.Code != http.StatusForbidden {
		t.Fatalf("diretor criou rubrica = %d", refuse.Code)
	}
	alunoLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "aluno@escola.didax", "password": "Didax!demo"}, nil)
	aluno := cookieFrom(t, alunoLogin)
	hidden := do(t, h, http.MethodGet, "/v1/literacy/rubrics", "demo.localhost:5173", nil, aluno)
	if hidden.Code != http.StatusForbidden {
		t.Fatalf("aluno viu rubricas = %d", hidden.Code)
	}
	anon := do(t, h, http.MethodGet, "/v1/literacy/writing/prompts", "demo.localhost:5173", nil, nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anônimo = %d", anon.Code)
	}
	subs := do(t, h, http.MethodGet, "/v1/literacy/writing/submissions", "demo.localhost:5173", nil, ana)
	if subs.Code != http.StatusOK {
		t.Fatalf("produções = %d %s", subs.Code, subs.Body.String())
	}
	readings := do(t, h, http.MethodGet, "/v1/literacy/reading/activities", "demo.localhost:5173", nil, ana)
	if readings.Code != http.StatusOK {
		t.Fatalf("leituras = %d %s", readings.Code, readings.Body.String())
	}
}
