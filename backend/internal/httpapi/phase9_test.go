package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memory"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/auth"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/history"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testPhase9Server(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	users := []identity.User{
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, user := range users {
		_ = store.InsertUser(ctx, user)
	}
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	class, err := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	_ = class.Assign("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Matemática", now)
	_ = store.InsertClass(ctx, *class)
	st, _ := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", class.TenantID, student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	st.UserID = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14"
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertEnrollment(ctx, student.Enrollment{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: class.TenantID, StudentID: st.ID, ClassID: class.ID, SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	catalog, err := bncc.LoadFirst("data/bncc.json", "../../data/bncc.json", "../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	planSvc := plans.New(store, campusSvc, catalog, ai.Fake{}, sys.RealClock{})
	questionSvc := questions.New(store, campusSvc, catalog, ai.Fake{}, sys.RealClock{})
	assessmentSvc := assessments.New(store, campusSvc, planSvc, catalog, ai.Fake{}, sys.RealClock{})
	materialSvc := materials.New(store, campusSvc, planSvc, ai.Fake{}, sys.RealClock{})
	hist := history.New(store, campusSvc, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), planSvc, questionSvc, assessmentSvc, nil, materialSvc, Extra{
		Library: library.New(planSvc, assessmentSvc, materialSvc), Calendar: calendar.New(store, campusSvc, hist, sys.RealClock{}), History: hist,
	})
}

func TestPhase9LibraryCalendarHistory(t *testing.T) {
	h := testPhase9Server(t)
	login := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "ana@escola.didax", "password": "Didax!demo"}, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login = %d %s", login.Code, login.Body.String())
	}
	ana := cookieFrom(t, login)
	created := do(t, h, http.MethodPost, "/v1/lesson-plans", "demo.localhost:5173", map[string]any{"title": "Frações na pizza", "subject": "Matemática", "grade": "5º ano", "class_ids": []string{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41"}}, ana)
	if created.Code != http.StatusCreated && created.Code != http.StatusOK {
		t.Fatalf("plano = %d %s", created.Code, created.Body.String())
	}
	lib := do(t, h, http.MethodGet, "/v1/library?q=pizza", "demo.localhost:5173", nil, ana)
	if lib.Code != http.StatusOK {
		t.Fatalf("library = %d %s", lib.Code, lib.Body.String())
	}
	var libBody struct {
		Items []map[string]any `json:"items"`
	}
	_ = json.Unmarshal(lib.Body.Bytes(), &libBody)
	if len(libBody.Items) == 0 {
		t.Fatalf("biblioteca vazia: %s", lib.Body.String())
	}
	start := time.Now().UTC().Add(2 * time.Hour).Format(time.RFC3339)
	end := time.Now().UTC().Add(3 * time.Hour).Format(time.RFC3339)
	event := do(t, h, http.MethodPost, "/v1/calendar/events", "demo.localhost:5173", map[string]any{
		"title": "Aula de frações", "kind": "aula", "starts_at": start, "ends_at": end, "class_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41",
	}, ana)
	if event.Code != http.StatusCreated {
		t.Fatalf("evento = %d %s", event.Code, event.Body.String())
	}
	dirLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "diretor@escola.didax", "password": "Didax!demo"}, nil)
	diretor := cookieFrom(t, dirLogin)
	hist := do(t, h, http.MethodGet, "/v1/history?days=30", "demo.localhost:5173", nil, diretor)
	if hist.Code != http.StatusOK {
		t.Fatalf("history = %d %s", hist.Code, hist.Body.String())
	}
	teacherHist := do(t, h, http.MethodGet, "/v1/history", "demo.localhost:5173", nil, ana)
	if teacherHist.Code != http.StatusForbidden {
		t.Fatalf("professor no histórico = %d", teacherHist.Code)
	}
	brunoLogin := do(t, h, http.MethodPost, "/v1/auth/login", "outra.localhost:5173", map[string]any{"login": "bruno@outra.didax", "password": "Didax!demo"}, nil)
	bruno := cookieFrom(t, brunoLogin)
	var createdEvent map[string]any
	_ = json.Unmarshal(event.Body.Bytes(), &createdEvent)
	hidden := do(t, h, http.MethodGet, "/v1/calendar/events/"+createdEvent["id"].(string), "outra.localhost:5173", nil, bruno)
	if hidden.Code != http.StatusNotFound {
		t.Fatalf("outra escola viu evento = %d", hidden.Code)
	}
	anon := do(t, h, http.MethodGet, "/v1/library", "demo.localhost:5173", nil, nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anônimo = %d", anon.Code)
	}
}
