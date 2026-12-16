package httpapi_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func baseDeps(t *testing.T) httpapi.Deps {
	t.Helper()
	repo := memrepo.New()
	fake := &ai.Fake{}
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httpapi.Deps{
		Plans: plans.New(repo, fake, analytics.NewRecorder(), clock, ids, plans.Options{Logger: log}),
	}
}

func TestNilResourceModuleHandlersReturn500(t *testing.T) {
	deps := baseDeps(t)
	a := newPartialAPI(t, deps)

	cases := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/v1/materials", nil},
		{http.MethodPost, "/v1/materials", materialPayload()},
		{http.MethodGet, "/v1/materials/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPatch, "/v1/materials/00000000-0000-4000-8000-000000000001", map[string]any{"title": "x"}},
		{http.MethodDelete, "/v1/materials/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPost, "/v1/materials/00000000-0000-4000-8000-000000000001/publish", nil},
		{http.MethodPost, "/v1/materials/generate", materialPayload()},
		{http.MethodPost, "/v1/materials/from-handoff", map[string]any{"source_plan_id": "x"}},
		{http.MethodGet, "/v1/materials/00000000-0000-4000-8000-000000000001/export", nil},

		{http.MethodGet, "/v1/assessments", nil},
		{http.MethodPost, "/v1/assessments", assessmentPayload()},
		{http.MethodGet, "/v1/assessments/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPatch, "/v1/assessments/00000000-0000-4000-8000-000000000001", map[string]any{"title": "x"}},
		{http.MethodDelete, "/v1/assessments/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPost, "/v1/assessments/generate", map[string]any{"theme": "t"}},
		{http.MethodPost, "/v1/assessments/from-handoff", map[string]any{"source_plan_id": "x"}},
		{http.MethodPost, "/v1/assessments/00000000-0000-4000-8000-000000000001/publish", nil},

		{http.MethodGet, "/v1/questions", nil},
		{http.MethodPost, "/v1/questions", questionPayload()},
		{http.MethodGet, "/v1/questions/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPatch, "/v1/questions/00000000-0000-4000-8000-000000000001", map[string]any{"prompt": "x"}},
		{http.MethodDelete, "/v1/questions/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPost, "/v1/questions/generate", map[string]any{"theme": "t", "count": 1}},

		{http.MethodGet, "/v1/corrections", nil},
		{http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": "a"}},
		{http.MethodGet, "/v1/corrections/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPost, "/v1/corrections/00000000-0000-4000-8000-000000000001/grade", map[string]any{"score": 5}},
		{http.MethodPost, "/v1/corrections/00000000-0000-4000-8000-000000000001/ai/feedback", nil},

		{http.MethodGet, "/v1/classes", nil},
		{http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"}},
		{http.MethodGet, "/v1/classes/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPatch, "/v1/classes/00000000-0000-4000-8000-000000000001", map[string]any{"name": "x"}},
		{http.MethodDelete, "/v1/classes/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPost, "/v1/classes/00000000-0000-4000-8000-000000000001/students", map[string]any{"name": "João"}},
		{http.MethodPost, "/v1/classes/00000000-0000-4000-8000-000000000001/enrollments", map[string]any{"student_ids": []string{"s1"}}},
		{http.MethodPost, "/v1/classes/00000000-0000-4000-8000-000000000001/students/s1/end", map[string]any{"reason": "correction"}},
		{http.MethodGet, "/v1/school/students", nil},
		{http.MethodPut, "/v1/classes/00000000-0000-4000-8000-000000000001/attendance", map[string]any{"date": "2026-05-20"}},
		{http.MethodGet, "/v1/classes/00000000-0000-4000-8000-000000000001/attendance", nil},

		{http.MethodPost, "/v1/calendar/events", map[string]any{"title": "A"}},
		{http.MethodGet, "/v1/calendar/events?from=2026-05-01T00:00:00Z&to=2026-05-31T00:00:00Z", nil},
		{http.MethodGet, "/v1/calendar/events/00000000-0000-4000-8000-000000000001", nil},
		{http.MethodPatch, "/v1/calendar/events/00000000-0000-4000-8000-000000000001", map[string]any{"title": "x"}},
		{http.MethodDelete, "/v1/calendar/events/00000000-0000-4000-8000-000000000001", nil},

		{http.MethodGet, "/v1/me/settings", nil},
		{http.MethodPatch, "/v1/me/settings", map[string]any{"locale": "pt-BR"}},
	}
	for _, c := range cases {
		rec := a.do(c.method, c.path, c.body)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("%s %s = %d, quer 500", c.method, c.path, rec.Code)
		}
	}
}

func TestHandlerInvalidJSONReturns422(t *testing.T) {
	repo := memrepo.New()
	fake := &ai.Fake{}
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a := newPartialAPI(t, httpapi.Deps{
		Plans:       plans.New(repo, fake, analytics.NewRecorder(), clock, ids, plans.Options{Logger: log}),
		Materials:   materials.New(repo, fake, clock, ids),
		Assessments: assessments.New(repo, fake, clock, ids, repo),
		Questions:   questions.New(repo, fake, clock, ids),
		Corrections: corrections.New(repo, fake, clock, ids, repo, repo, nil),
		Classes:     classes.New(repo, clock, ids, log),
		Calendar:    calendar.New(repo, clock, ids),
		Settings:    appsettings.New(repo, clock),
	})

	postPaths := []string{
		"/v1/materials",
		"/v1/materials/generate",
		"/v1/materials/from-handoff",
		"/v1/assessments",
		"/v1/assessments/generate",
		"/v1/assessments/from-handoff",
		"/v1/questions",
		"/v1/questions/generate",
		"/v1/corrections",
		"/v1/classes",
		"/v1/calendar/events",
	}
	for _, path := range postPaths {
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte("{")))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(httpapi.HeaderUser, "usr_ana")
		req.Header.Set(httpapi.HeaderRole, "professor")
		req.Header.Set(httpapi.HeaderTenant, "sch_a")
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("POST %s JSON inválido = %d, quer 422", path, rec.Code)
		}
	}
}

func TestCalendarInvalidDatesReturn422(t *testing.T) {
	a := newAPI(t)

	rec := a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "invalid", "ends_at": "2026-05-20T16:00:00Z",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("starts_at inválido = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "invalid",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ends_at inválido = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodGet, "/v1/calendar/events?from=bad&to=2026-05-31T00:00:00Z", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("from inválido = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	id := decode(t, rec)["id"].(string)

	rec = a.do(http.MethodPatch, "/v1/calendar/events/"+id, map[string]any{"starts_at": "bad"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH starts_at inválido = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPatch, "/v1/calendar/events/"+id, map[string]any{"ends_at": "bad"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH ends_at inválido = %d, quer 422", rec.Code)
	}
}

func TestListHandlersWithQueryFilters(t *testing.T) {
	a := newAPI(t)

	rec := a.do(http.MethodPost, "/v1/materials", materialPayload())
	id := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodGet, "/v1/materials?q=Slides&subject=Matemática&grade=9º%20ano&type=slides&status=draft", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list materials = %d", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	rec = a.do(http.MethodGet, "/v1/assessments?q=Prova&subject=História&grade=9º%20ano&status=draft", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list assessments = %d", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/questions", questionPayload())
	rec = a.do(http.MethodGet, "/v1/questions?q=2&subject=Matemática&grade=5º%20ano&type=mcq&difficulty=easy", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list questions = %d", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	classID := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodGet, "/v1/classes?q=9º", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list classes = %d", rec.Code)
	}

	asmRec := a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	assessmentID := decode(t, asmRec)["id"].(string)
	studentRec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria"})
	studentID := decode(t, studentRec)["students"].([]any)[0].(map[string]any)["id"].(string)
	// Submissão do professor exige a turma na avaliação (M1).
	a.do(http.MethodPatch, "/v1/assessments/"+assessmentID, map[string]any{"class_ids": []string{classID}})
	corrRec := a.do(http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": assessmentID, "class_id": classID, "student_id": studentID, "student_name": "Maria",
	})
	corrID := decode(t, corrRec)["id"].(string)
	rec = a.do(http.MethodGet, "/v1/corrections?assessment_id="+assessmentID+"&class_id="+classID+"&student_id="+studentID+"&status=pending", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list corrections = %d", rec.Code)
	}

	rec = a.do(http.MethodGet, "/v1/materials/"+id+"/export", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("export material = %d", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/corrections/"+corrID+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 0.7}}})
	if rec.Code != http.StatusOK {
		t.Fatalf("grade = %d", rec.Code)
	}
}

func TestQuestionsGenerateWithTypes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/questions/generate", map[string]any{
		"theme": "Frações", "subject": "Matemática", "grade": "9º ano", "count": 3,
		"types": []map[string]any{{"type": "mcq", "count": 2}, {"type": "open", "count": 1}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("generate with types = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestHandlerNotFoundAndValidationErrors(t *testing.T) {
	a := newAPI(t)

	for _, path := range []string{
		"/v1/materials/00000000-0000-4000-8000-000000009999",
		"/v1/assessments/00000000-0000-4000-8000-000000009999",
	} {
		if rec := a.do(http.MethodPatch, path, map[string]any{"title": "x"}); rec.Code != http.StatusNotFound {
			t.Fatalf("PATCH %s = %d, quer 404", path, rec.Code)
		}
		if rec := a.do(http.MethodDelete, path, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("DELETE %s = %d, quer 404", path, rec.Code)
		}
	}
	rec := a.do(http.MethodPatch, "/v1/questions/00000000-0000-4000-8000-000000009999", map[string]any{"prompt": "x"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH question = %d, quer 404", rec.Code)
	}
	rec = a.do(http.MethodDelete, "/v1/questions/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE question = %d, quer 404", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/materials", map[string]any{})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("material vazio = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/questions", map[string]any{"prompt": "?"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("question inválida = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/corrections", map[string]any{})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("correction vazia = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPatch, "/v1/me/settings", map[string]any{"bad_field": true})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("settings campo desconhecido = %d, quer 422", rec.Code)
	}
}

func TestMaterialPublishAndDeleteErrors(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/materials/"+uuidMissing()+"/publish", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("publish inexistente = %d, quer 404", rec.Code)
	}
	rec = a.do(http.MethodGet, "/v1/materials/"+uuidMissing()+"/export", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("export inexistente = %d, quer 404", rec.Code)
	}
}

func TestAssessmentFromHandoffInvalidJSON(t *testing.T) {
	a := newAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/assessments/from-handoff", bytes.NewReader([]byte("{")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(httpapi.HeaderUser, "usr_ana")
	req.Header.Set(httpapi.HeaderRole, "professor")
	req.Header.Set(httpapi.HeaderTenant, "sch_a")
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("from-handoff JSON inválido = %d, quer 422", rec.Code)
	}
}

func TestCorrectionSuggestFeedbackNotFound(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/corrections/00000000-0000-4000-8000-000000009999/ai/feedback", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("suggest feedback = %d, quer 404", rec.Code)
	}
}

func TestClassUpdateAndAttendanceErrors(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPatch, "/v1/classes/00000000-0000-4000-8000-000000009999", map[string]any{"name": "x"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH class = %d, quer 404", rec.Code)
	}
	rec = a.do(http.MethodPut, "/v1/classes/00000000-0000-4000-8000-000000009999/attendance", map[string]any{
		"date": "2026-05-20", "marks": []map[string]any{},
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PUT attendance = %d, quer 404", rec.Code)
	}
}

func uuidMissing() string {
	return "00000000-0000-4000-8000-000000009999"
}

func TestFavoriteRoutesHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	rec := a.do(http.MethodPut, "/v1/lesson-plans/"+id+"/favorite", nil)
	if rec.Code != http.StatusOK || decode(t, rec)["favorite"] != true {
		t.Fatalf("PUT favorite = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodDelete, "/v1/lesson-plans/"+id+"/favorite", nil)
	if rec.Code != http.StatusOK || decode(t, rec)["favorite"] != false {
		t.Fatalf("DELETE favorite = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodPut, "/v1/lesson-plans/"+uuidMissing()+"/favorite", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("favorite inexistente = %d, quer 404", rec.Code)
	}
}

func TestListWithYearStatusFavoriteAndShared(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPut, "/v1/lesson-plans/"+p["id"].(string)+"/favorite", nil)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Body)
	}
	for _, q := range []string{
		"?year=2026&status=draft",
		"?favorite=true",
		"?shared=false",
		"?year=abc",
		"?cursor=!!!",
	} {
		rec = a.do(http.MethodGet, "/v1/lesson-plans"+q, nil)
		if strings.Contains(q, "abc") || strings.Contains(q, "!!!") {
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("%s = %d, quer 422", q, rec.Code)
			}
			continue
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("%s = %d, corpo: %s", q, rec.Code, rec.Body)
		}
	}
}

func TestApplyAIHandoffReturns202(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/ai/generate_slides", nil)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("handoff = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["handoff"] == nil {
		t.Fatalf("handoff ausente: %#v", body)
	}
}

func TestLifecycleRoutesErrors(t *testing.T) {
	a := newAPI(t)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/v1/lesson-plans/not-a-uuid/archive"},
		{http.MethodPost, "/v1/lesson-plans/not-a-uuid/unarchive"},
		{http.MethodPost, "/v1/lesson-plans/not-a-uuid/restore"},
		{http.MethodPost, "/v1/lesson-plans/not-a-uuid/publish"},
		{http.MethodDelete, "/v1/lesson-plans/not-a-uuid"},
	} {
		rec := a.do(tc.method, tc.path, nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s %s = %d, quer 422", tc.method, tc.path, rec.Code)
		}
	}
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/archive", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("archive = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/unarchive", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("unarchive = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestClassHandlerErrorBranches(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/classes/00000000-0000-4000-8000-000000009999/students", map[string]any{"name": "João"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("add student turma inexistente = %d, quer 404", rec.Code)
	}
	rec = a.doAs(http.MethodPost, "/v1/classes/00000000-0000-4000-8000-000000009999/students/s1/end", map[string]any{"reason": "correction"}, adminHeaders())
	if rec.Code != http.StatusNotFound {
		t.Fatalf("encerrar matrícula em turma inexistente = %d, quer 404", rec.Code)
	}
}

func TestCalendarCreateValidationError(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("evento sem título = %d, quer 422", rec.Code)
	}
}

func TestDiffVersionsSuccessHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	a.do(http.MethodPatch, "/v1/lesson-plans/"+id, map[string]any{"expected_version": 1, "info": map[string]any{"title": "Editado"}})
	rec := a.do(http.MethodGet, "/v1/lesson-plans/"+id+"/versions/diff?from=1&to=2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("diff = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestPurgeTrashedPlanHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	if rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+id, nil); rec.Code != http.StatusOK {
		t.Fatalf("trash = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+id+"/purge", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("purge = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestUpdatePlanInvalidJSON(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	req := httptest.NewRequest(http.MethodPatch, "/v1/lesson-plans/"+p["id"].(string), bytes.NewReader([]byte("{")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(httpapi.HeaderUser, "usr_ana")
	req.Header.Set(httpapi.HeaderRole, "professor")
	req.Header.Set(httpapi.HeaderTenant, "sch_a")
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("PATCH JSON inválido = %d, quer 422", rec.Code)
	}
}

func TestOnboardingFirstAccessHTTP(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/lesson-plans/onboarding", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("onboarding = %d", rec.Code)
	}
	body := decode(t, rec)
	if body["first_access"] != true {
		t.Fatalf("first_access = %#v", body["first_access"])
	}
}

func TestListWithInvalidActorReturns401(t *testing.T) {
	a := newAPI(t)
	rec := a.doAs(http.MethodGet, "/v1/lesson-plans", nil, map[string]string{
		httpapi.HeaderUser: "usr_ana",
		httpapi.HeaderRole: "professor",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("list actor inválido = %d, quer 401", rec.Code)
	}
}
