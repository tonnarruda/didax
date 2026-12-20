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
	"github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testPhase10Server(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a13", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "diretor@escola.didax", Name: "Direção Demo", Role: identity.RoleDirector, PasswordHash: hash, Status: identity.StatusActive})
	_ = store.InsertUser(ctx, identity.User{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a14", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "aluno@escola.didax", Name: "Aluno Demo", Role: identity.RoleStudent, PasswordHash: hash, Status: identity.StatusActive})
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
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), planSvc, questionSvc, assessmentSvc, nil, nil, Extra{
		Reports: reports.New(store, campusSvc, assessmentSvc, sys.RealClock{}), Interventions: interventions.New(store, campusSvc, sys.RealClock{}),
	})
}

func TestPhase10ReportsDiagnosisInterventionsAndCard(t *testing.T) {
	h := testPhase10Server(t)
	login := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "ana@escola.didax", "password": "Didax!demo"}, nil)
	ana := cookieFrom(t, login)
	summary := do(t, h, http.MethodGet, "/v1/reports/summary", "demo.localhost:5173", nil, ana)
	if summary.Code != http.StatusOK {
		t.Fatalf("summary = %d %s", summary.Code, summary.Body.String())
	}
	diag := do(t, h, http.MethodGet, "/v1/diagnosis", "demo.localhost:5173", nil, ana)
	if diag.Code != http.StatusOK {
		t.Fatalf("diagnosis = %d %s", diag.Code, diag.Body.String())
	}
	created := do(t, h, http.MethodPost, "/v1/interventions", "demo.localhost:5173", map[string]any{
		"class_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "subject": "Matemática", "title": "Reforço de frações",
		"skill_codes": []string{"EF05MA03"}, "student_ids": []string{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42"},
	}, ana)
	if created.Code != http.StatusCreated {
		t.Fatalf("intervenção = %d %s", created.Code, created.Body.String())
	}
	dirLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "diretor@escola.didax", "password": "Didax!demo"}, nil)
	diretor := cookieFrom(t, dirLogin)
	mgmt := do(t, h, http.MethodGet, "/v1/analytics/management", "demo.localhost:5173", nil, diretor)
	if mgmt.Code != http.StatusOK {
		t.Fatalf("gestão = %d %s", mgmt.Code, mgmt.Body.String())
	}
	refuse := do(t, h, http.MethodPost, "/v1/interventions", "demo.localhost:5173", map[string]any{"class_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41", "title": "X", "skill_codes": []string{"EF05MA03"}, "student_ids": []string{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a42"}}, diretor)
	if refuse.Code != http.StatusForbidden {
		t.Fatalf("diretor criou intervenção = %d", refuse.Code)
	}
	alunoLogin := do(t, h, http.MethodPost, "/v1/auth/login", "demo.localhost:5173", map[string]any{"login": "aluno@escola.didax", "password": "Didax!demo"}, nil)
	aluno := cookieFrom(t, alunoLogin)
	card := do(t, h, http.MethodGet, "/v1/aluno/boletim", "demo.localhost:5173", nil, aluno)
	if card.Code != http.StatusOK {
		t.Fatalf("boletim = %d %s", card.Code, card.Body.String())
	}
	var createdBody map[string]any
	_ = json.Unmarshal(created.Body.Bytes(), &createdBody)
	hidden := do(t, h, http.MethodGet, "/v1/interventions/"+createdBody["id"].(string), "demo.localhost:5173", nil, aluno)
	if hidden.Code != http.StatusForbidden && hidden.Code != http.StatusNotFound {
		t.Fatalf("aluno viu intervenção = %d", hidden.Code)
	}
	anon := do(t, h, http.MethodGet, "/v1/reports/summary", "demo.localhost:5173", nil, nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anônimo = %d", anon.Code)
	}
}
