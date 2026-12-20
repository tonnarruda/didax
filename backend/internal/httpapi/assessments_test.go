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
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testAssessmentServer(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive})
	users := []identity.User{
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", TenantID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Email: "bruno@outra.didax", Name: "Prof. Bruno", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
	}
	for _, user := range users {
		_ = store.InsertUser(ctx, user)
	}
	now := time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	class, err := classroom.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "5º A", "5º ano", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := class.Assign("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", "Matemática", now); err != nil {
		t.Fatal(err)
	}
	_ = store.InsertClass(ctx, *class)
	st, err := student.New("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42", "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", student.Input{Name: "Aluno Demo", Email: "aluno@escola.didax"}, now)
	if err != nil {
		t.Fatal(err)
	}
	st.UserID = "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14"
	_ = store.InsertStudent(ctx, *st)
	_ = store.InsertEnrollment(ctx, student.Enrollment{
		ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a43", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
		StudentID: st.ID, ClassID: class.ID, SchoolYear: class.Year(), Status: student.EnrollmentActive, StartedAt: now,
	})
	authSvc := auth.New(store, sys.RealClock{})
	campusSvc := campus.New(store, authSvc, sys.RealClock{})
	catalog, err := bncc.LoadFirst("data/bncc.json", "../../data/bncc.json", "../../../data/bncc.json")
	if err != nil {
		t.Fatal(err)
	}
	planSvc := plans.New(store, campusSvc, catalog, ai.Fake{}, sys.RealClock{})
	questionSvc := questions.New(store, campusSvc, catalog, ai.Fake{}, sys.RealClock{})
	assessmentSvc := assessments.New(store, campusSvc, planSvc, catalog, ai.Fake{}, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), planSvc, questionSvc, assessmentSvc, nil, nil)
}

func TestAssessmentsHTTPPermissionsAndIsolation(t *testing.T) {
	h := testAssessmentServer(t)
	teacher := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	director := loginAs(t, h, "diretor")
	student := loginCookie(t, h, "demo.localhost:5173", "aluno@escola.didax")
	bruno := loginCookie(t, h, "outra.localhost:5173", "bruno@outra.didax")

	rec := do(t, h, http.MethodGet, "/v1/classes", "demo.localhost:5173", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("turmas = %d %s", rec.Code, rec.Body.String())
	}
	var classes map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &classes); err != nil {
		t.Fatal(err)
	}
	items, _ := classes["items"].([]any)
	if len(items) == 0 {
		t.Fatal("turma demo ausente")
	}
	classID, _ := items[0].(map[string]any)["id"].(string)

	rec = do(t, h, http.MethodPost, "/v1/assessments", "demo.localhost:5173", map[string]any{
		"title": "Frações", "subject": "Matemática", "grade": "5º ano", "class_ids": []string{classID},
		"items": []map[string]any{{
			"prompt": "Quanto é 1/2 de 8?", "type": "mcq", "choices": []string{"2", "4", "8"},
			"answer": "4", "points": 1, "skill_codes": []string{"EF05MA03"},
		}},
	}, teacher)
	if rec.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id, _ := created["id"].(string)

	rec = do(t, h, http.MethodPost, "/v1/assessments", "demo.localhost:5173", map[string]any{
		"title": "Não", "subject": "Matemática", "grade": "5º ano",
	}, director)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("diretor criar = %d", rec.Code)
	}

	rec = do(t, h, http.MethodPost, "/v1/assessments/"+id+"/publish", "demo.localhost:5173", map[string]any{
		"application": "hybrid",
	}, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("publicar = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/assessments/"+id, "demo.localhost:5173", nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("aluno ver = %d %s", rec.Code, rec.Body.String())
	}
	var seen map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &seen); err != nil {
		t.Fatal(err)
	}
	first := seen["items"].([]any)[0].(map[string]any)
	if first["answer"] != nil && first["answer"] != "" {
		t.Fatalf("gabarito vazou: %+v", first)
	}

	rec = do(t, h, http.MethodPut, "/v1/assessments/"+id+"/attempt", "demo.localhost:5173", map[string]any{
		"answers": []map[string]any{{"item_index": 0, "text": "4"}}, "submit": false,
	}, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("rascunho = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/assessments/"+id, "outra.localhost:5173", nil, bruno)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusUnauthorized {
		t.Fatalf("outra escola = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/assessments/"+id+"/skill-results", "demo.localhost:5173", nil, director)
	if rec.Code != http.StatusOK {
		t.Fatalf("diretor resultado = %d %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/v1/assessments", "demo.localhost:5173", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}
