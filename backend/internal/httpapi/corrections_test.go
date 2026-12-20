package httpapi

import (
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
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/desk"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func testCorrectionServer(t *testing.T) http.Handler {
	t.Helper()
	store := memory.New()
	hash, err := identity.HashPassword("Didax!demo")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	_ = store.InsertSchool(ctx, school.School{ID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Slug: "demo", Name: "Escola Demo", Status: school.StatusActive, Modules: []school.Module{school.ModuleGestao}})
	_ = store.InsertSchool(ctx, school.School{ID: "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22", Slug: "outra", Name: "Outra Escola", Status: school.StatusActive})
	users := []identity.User{
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "ana@escola.didax", Name: "Prof. Ana Silva", Role: identity.RoleProfessor, PasswordHash: hash, Status: identity.StatusActive},
		{ID: "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a12", TenantID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", Email: "celia@escola.didax", Name: "Coord. Célia", Role: identity.RoleCoordinator, PasswordHash: hash, Status: identity.StatusActive},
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
	correctionSvc := corrections.New(store, campusSvc, assessmentSvc, ai.Fake{}, sys.RealClock{})
	return New(authSvc, store, campusSvc, desk.New(store, campusSvc, sys.RealClock{}), planSvc, questionSvc, assessmentSvc, correctionSvc, nil)
}

func TestCorrectionsQueueGradeAndStudentGrades(t *testing.T) {
	h := testCorrectionServer(t)
	teacher := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	studentCookie := loginCookie(t, h, "demo.localhost:5173", "aluno@escola.didax")
	director := loginCookie(t, h, "demo.localhost:5173", "diretor@escola.didax")
	coord := loginCookie(t, h, "demo.localhost:5173", "celia@escola.didax")
	other := loginCookie(t, h, "outra.localhost:5173", "bruno@outra.didax")

	created := do(t, h, http.MethodPost, "/v1/assessments", "demo.localhost:5173", map[string]any{
		"title": "Frações", "subject": "Matemática", "grade": "5º ano",
		"class_ids": []string{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41"},
		"items": []map[string]any{
			{"prompt": "Quanto é 1/2 de 8?", "type": "mcq", "choices": []string{"2", "4"}, "answer": "4", "points": 1},
			{"prompt": "Explique a fração.", "type": "open", "answer": "parte de um todo", "points": 2},
		},
	}, teacher)
	if created.Code != http.StatusCreated {
		t.Fatalf("criar = %d %s", created.Code, created.Body.String())
	}
	var exam struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(created.Body.Bytes(), &exam)
	if do(t, h, http.MethodPost, "/v1/assessments/"+exam.ID+"/publish", "demo.localhost:5173", map[string]any{"application": "hybrid"}, teacher).Code != http.StatusOK {
		t.Fatal("publicar")
	}
	submit := do(t, h, http.MethodPut, "/v1/assessments/"+exam.ID+"/attempt", "demo.localhost:5173", map[string]any{
		"submit": true,
		"answers": []map[string]any{
			{"item_index": 0, "text": "4"},
			{"item_index": 1, "text": "parte de um todo"},
		},
	}, studentCookie)
	if submit.Code != http.StatusOK {
		t.Fatalf("entregar = %d %s", submit.Code, submit.Body.String())
	}

	if do(t, h, http.MethodGet, "/v1/corrections/queue", "demo.localhost:5173", nil, nil).Code != http.StatusUnauthorized {
		t.Fatal("anônimo deveria ser 401")
	}
	if do(t, h, http.MethodGet, "/v1/corrections/queue", "demo.localhost:5173", nil, director).Code != http.StatusForbidden {
		t.Fatal("diretor não vê fila de correção")
	}
	queue := do(t, h, http.MethodGet, "/v1/corrections/queue", "demo.localhost:5173", nil, teacher)
	if queue.Code != http.StatusOK {
		t.Fatalf("fila = %d %s", queue.Code, queue.Body.String())
	}
	if do(t, h, http.MethodGet, "/v1/corrections/queue", "demo.localhost:5173", nil, coord).Code != http.StatusOK {
		t.Fatal("coordenação deveria ver a fila")
	}
	list := do(t, h, http.MethodGet, "/v1/corrections?assessment_id="+exam.ID, "demo.localhost:5173", nil, teacher)
	if list.Code != http.StatusOK {
		t.Fatalf("lista = %d %s", list.Code, list.Body.String())
	}
	var listed struct {
		Corrections []struct {
			ID string `json:"id"`
		} `json:"corrections"`
	}
	_ = json.Unmarshal(list.Body.Bytes(), &listed)
	if len(listed.Corrections) != 1 {
		t.Fatalf("entregas = %+v", listed)
	}
	id := listed.Corrections[0].ID
	if do(t, h, http.MethodGet, "/v1/corrections/"+id, "outra.localhost:5173", nil, other).Code != http.StatusNotFound {
		t.Fatal("outra escola deveria ser 404")
	}
	if do(t, h, http.MethodPost, "/v1/corrections/"+id+"/feedback", "demo.localhost:5173", nil, teacher).Code != http.StatusOK {
		t.Fatal("feedback da IA")
	}
	grade := do(t, h, http.MethodPost, "/v1/corrections/"+id+"/grade", "demo.localhost:5173", map[string]any{
		"feedback": "Bom trabalho.",
		"items":    []map[string]any{{"index": 1, "score": 2, "feedback": "Explicou bem."}},
	}, teacher)
	if grade.Code != http.StatusOK {
		t.Fatalf("corrigir = %d %s", grade.Code, grade.Body.String())
	}
	byQ := do(t, h, http.MethodGet, "/v1/corrections/by-question?assessment_id="+exam.ID+"&item_index=1", "demo.localhost:5173", nil, teacher)
	if byQ.Code != http.StatusOK {
		t.Fatalf("por questão = %d %s", byQ.Code, byQ.Body.String())
	}
	grades := do(t, h, http.MethodGet, "/v1/grades", "demo.localhost:5173", nil, studentCookie)
	if grades.Code != http.StatusOK {
		t.Fatalf("notas = %d %s", grades.Code, grades.Body.String())
	}
	var body struct {
		Grades []struct {
			Score float64 `json:"score"`
		} `json:"grades"`
	}
	_ = json.Unmarshal(grades.Body.Bytes(), &body)
	if len(body.Grades) != 1 || body.Grades[0].Score != 3 {
		t.Fatalf("notas = %+v", body)
	}
}

func TestScanBatchHTTP(t *testing.T) {
	h := testCorrectionServer(t)
	teacher := loginCookie(t, h, "demo.localhost:5173", "ana@escola.didax")
	created := do(t, h, http.MethodPost, "/v1/assessments", "demo.localhost:5173", map[string]any{
		"title": "Impressa", "subject": "Matemática", "grade": "5º ano",
		"class_ids": []string{"d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a41"},
		"items":     []map[string]any{{"prompt": "Quanto é 1/2 de 8?", "type": "mcq", "choices": []string{"2", "4"}, "answer": "4", "points": 1}},
	}, teacher)
	var exam struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(created.Body.Bytes(), &exam)
	_ = do(t, h, http.MethodPost, "/v1/assessments/"+exam.ID+"/publish", "demo.localhost:5173", map[string]any{"application": "print"}, teacher)
	sheets := do(t, h, http.MethodGet, "/v1/assessments/"+exam.ID+"/sheets", "demo.localhost:5173", nil, teacher)
	var sheetBody struct {
		Items []struct {
			QRText string `json:"qr_text"`
		} `json:"items"`
	}
	_ = json.Unmarshal(sheets.Body.Bytes(), &sheetBody)
	if len(sheetBody.Items) == 0 {
		t.Fatalf("folhas = %s", sheets.Body.String())
	}
	batch := do(t, h, http.MethodPost, "/v1/assessments/"+exam.ID+"/scan-batches", "demo.localhost:5173", nil, teacher)
	if batch.Code != http.StatusCreated {
		t.Fatalf("lote = %d %s", batch.Code, batch.Body.String())
	}
	var batchBody struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(batch.Body.Bytes(), &batchBody)
	page := do(t, h, http.MethodPost, "/v1/scan-batches/"+batchBody.ID+"/files", "demo.localhost:5173", map[string]any{
		"filename": "folha.png", "qr_text": sheetBody.Items[0].QRText, "readable": true,
		"answers": []map[string]any{{"item_index": 0, "text": "4"}},
	}, teacher)
	if page.Code != http.StatusCreated {
		t.Fatalf("arquivo = %d %s", page.Code, page.Body.String())
	}
	illegible := do(t, h, http.MethodPost, "/v1/scan-batches/"+batchBody.ID+"/files", "demo.localhost:5173", map[string]any{
		"filename": "ilegivel.png", "qr_text": sheetBody.Items[0].QRText, "readable": false,
	}, teacher)
	if illegible.Code != http.StatusCreated {
		t.Fatalf("ilegível = %d %s", illegible.Code, illegible.Body.String())
	}
	var pageBody struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(illegible.Body.Bytes(), &pageBody)
	if do(t, h, http.MethodPost, "/v1/scan-pages/"+pageBody.ID+"/reprocess", "demo.localhost:5173", nil, teacher).Code != http.StatusOK {
		t.Fatal("reprocessar")
	}
	if do(t, h, http.MethodPost, "/v1/scan-pages/"+pageBody.ID+"/discard", "demo.localhost:5173", nil, teacher).Code != http.StatusOK {
		t.Fatal("descartar")
	}
}
