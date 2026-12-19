package httpapi_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	"github.com/tonnarruda/didax/backend/internal/app/home"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/notifications"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

func newPartialAPI(t *testing.T, deps httpapi.Deps) *api {
	t.Helper()
	if deps.Plans == nil {
		repo := memrepo.New()
		fake := &ai.Fake{}
		clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
		deps.Plans = plans.New(repo, fake, analytics.NewRecorder(), clock, &sys.SeqIDGen{},
			plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httpapi.NewServer(deps, httpapi.NewDevAuth(), log, nil)
	return &api{t: t, handler: srv.Handler(), fake: &ai.Fake{}}
}

func TestSearchBNCCWithoutCatalogReturnsEmpty(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/bncc/skills?q=math", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	items, _ := decode(t, rec)["items"].([]any)
	if len(items) != 0 {
		t.Fatalf("items = %v, quer []", items)
	}
}

func TestSearchBNCCInvalidLimit(t *testing.T) {
	path := writeBNCCFixture(t, `[{"code":"EF04MA05","stage":"EF","description":"Frações","years":"04","component":"MA","component_name":"Matemática"}]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a := newAPIWithBNCC(t, cat)
	for _, q := range []string{"?limit=0", "?limit=101", "?limit=abc"} {
		rec := a.do(http.MethodGet, "/v1/bncc/skills"+q, nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%s = %d, quer 422", q, rec.Code)
		}
	}
}

func TestDuplicateNotFound(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/lesson-plans/00000000-0000-4000-8000-000000009999/duplicate", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
}

func TestPublishByAdminHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	admin := map[string]string{
		httpapi.HeaderUser:   "usr_root",
		httpapi.HeaderName:   "Admin",
		httpapi.HeaderRole:   "administrador",
		httpapi.HeaderTenant: "sch_a",
	}
	rec := a.doAs(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/publish", nil, admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("publish admin = %d, corpo: %s", rec.Code, rec.Body)
	}
	if decode(t, rec)["status"] != "published" {
		t.Fatal("status deveria ser published")
	}
}

func TestListInvalidLimit(t *testing.T) {
	a := newAPI(t)
	a.createPlan()
	rec := a.do(http.MethodGet, "/v1/lesson-plans?limit=abc", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("limit inválido = %d, quer 422", rec.Code)
	}
}

func TestListOriginAndSharedFilters(t *testing.T) {
	a := newAPI(t)
	manual := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "9º ano", "theme": "Frações",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("generate = %d", rec.Code)
	}
	aiPlan := decode(t, rec)

	rec = a.do(http.MethodGet, "/v1/lesson-plans?origin=manual", nil)
	items, _ := decode(t, rec)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != manual["id"] {
		t.Fatalf("origin=manual = %v", items)
	}

	rec = a.do(http.MethodGet, "/v1/lesson-plans?origin=ai", nil)
	items, _ = decode(t, rec)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != aiPlan["id"] {
		t.Fatalf("origin=ai = %v", items)
	}
}

func TestUpdateContentActivitiesAndCompetencies(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	rec := a.do(http.MethodPatch, "/v1/lesson-plans/"+id, map[string]any{
		"expected_version": 1,
		"content": map[string]any{
			"competencies": []map[string]any{{"code": "EF09MA01", "description": "Comp"}},
			"activities": []map[string]any{
				{"title": "Lista", "description": "Exercícios", "duration_minutes": 15},
			},
			"resources":  []string{"quadro"},
			"assessment": []string{"rubrica"},
			"homework":   "Ler capítulo 3",
			"notes":      "Trazer material",
		},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	content := body["content"].(map[string]any)
	activities, _ := content["activities"].([]any)
	if len(activities) != 1 {
		t.Fatalf("activities = %v", content["activities"])
	}
}

func TestRestoreVersionErrors(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	base := "/v1/lesson-plans/" + id + "/versions"

	rec := a.do(http.MethodPost, base+"/abc/restore", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("number inválido = %d, quer 422", rec.Code)
	}

	rec = a.do(http.MethodPost, base+"/99/restore", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("versão inexistente = %d, quer 404", rec.Code)
	}

	rec = a.do(http.MethodPost, base+"/1/restore", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("restaurar versão atual = %d, quer 409", rec.Code)
	}
}

func TestDiffVersionsMissingQuery(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	rec := a.do(http.MethodGet, "/v1/lesson-plans/"+id+"/versions/diff?from=1", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sem to = %d, quer 422", rec.Code)
	}
	rec = a.do(http.MethodGet, "/v1/lesson-plans/"+id+"/versions/diff?from=x&to=2", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("from inválido = %d, quer 422", rec.Code)
	}
}

func TestShareInvalidBody(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/shares", map[string]any{})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("share inválido = %d, quer 422", rec.Code)
	}
}

func TestApplyAIWithInstructionBody(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/ai/simplify", map[string]any{
		"section":          "stages",
		"instruction":      "simplificar linguagem",
		"expected_version": 1,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("applyAI = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestLibraryInvalidLimit(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/library?limit=abc", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("library limit = %d, quer 422", rec.Code)
	}
}

func TestLibrarySearchWithFilters(t *testing.T) {
	a := newAPI(t)
	a.createPlan()
	rec := a.do(http.MethodGet, "/v1/library?q=revolução&type=plan&subject=História&grade=9º%20ano&limit=3", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("library = %d, corpo: %s", rec.Code, rec.Body)
	}
	items, _ := decode(t, rec)["items"].([]any)
	if len(items) == 0 {
		t.Fatal("library deveria encontrar o plano")
	}
}

func TestAIChatEmptyContent(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": ""})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("content vazio = %d, quer 422", rec.Code)
	}
}

func TestReportSummaryWithClassFilter(t *testing.T) {
	a := newAPI(t)
	// Turma que o professor não tem: 404 desde a F1-08 (antes, resumo vazio).
	rec := a.do(http.MethodGet, "/v1/reports/summary?class_id=cls_9a", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("reports = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestNilModuleHandlersReturn500(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	plansSvc := plans.New(repo, &ai.Fake{}, analytics.NewRecorder(), clock, ids,
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})

	a := newPartialAPI(t, httpapi.Deps{Plans: plansSvc})
	for _, path := range []string{
		"/v1/reports/summary",
		"/v1/reports/bncc-coverage",
		"/v1/library",
		"/v1/ai/tip",
		"/v1/home",
		"/v1/coordenador/home",
		"/v1/notifications",
		"/v1/ai/threads/current/messages",
	} {
		rec := a.do(http.MethodGet, path, nil)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("GET %s = %d, quer 500", path, rec.Code)
		}
	}
	rec := a.do(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "oi"})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("POST chat nil = %d, quer 500", rec.Code)
	}
}

func TestCalendarDeleteRoute(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	id := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodDelete, "/v1/calendar/events/"+id, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE evento = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodGet, "/v1/calendar/events/"+id, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET após delete = %d, quer 404", rec.Code)
	}
}

func TestCalendarListWithDateRange(t *testing.T) {
	a := newAPI(t)
	a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	rec := a.do(http.MethodGet, "/v1/calendar/events?from=2026-05-01T00:00:00Z&to=2026-05-31T23:59:59Z", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list events = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestOnboardingAfterCreate(t *testing.T) {
	a := newAPI(t)
	a.createPlan()
	rec := a.do(http.MethodGet, "/v1/lesson-plans/onboarding", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("onboarding = %d", rec.Code)
	}
	body := decode(t, rec)
	if body["first_access"] != false || int(body["owned_plan_count"].(float64)) != 1 {
		t.Fatalf("onboarding = %#v", body)
	}
}

func TestExportInvalidFormat(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodGet, "/v1/lesson-plans/"+p["id"].(string)+"/export?format=docx", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("export docx = %d, quer 422", rec.Code)
	}
}

func TestPurgeActivePlanIsConflict(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+p["id"].(string)+"/purge", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("purge ativo = %d, quer 409", rec.Code)
	}
}

func TestEmptyTrashWhenEmpty(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/lesson-plans/trash/empty", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("empty trash = %d, corpo: %s", rec.Code, rec.Body)
	}
	if int(decode(t, rec)["purged"].(float64)) != 0 {
		t.Fatal("purged deveria ser 0")
	}
}

func TestHomeReturnsQuickActions(t *testing.T) {
	a := newAPI(t)
	a.do(http.MethodPatch, "/v1/me/settings", map[string]any{
		"quick_actions": []string{"create_plan", "calendar"},
	})
	rec := a.do(http.MethodGet, "/v1/home", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("home = %d, corpo: %s", rec.Code, rec.Body)
	}
	actions, _ := decode(t, rec)["quick_actions"].([]any)
	if len(actions) != 2 {
		t.Fatalf("quick_actions = %v", actions)
	}
}

func TestCoordinatorHomeForbiddenForProfessor(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/coordenador/home", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("professor na home coord = %d, quer 403", rec.Code)
	}
}

func TestUnshareNotFound(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+p["id"].(string)+"/shares/sh_missing", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unshare inexistente = %d, quer 404", rec.Code)
	}
}

func TestAssessmentGenerateInvalidBody(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/assessments/generate", map[string]any{})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("generate vazio = %d, quer 422", rec.Code)
	}
}

func TestAssessmentPublishTwiceIsConflict(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	id := decode(t, rec)["id"].(string)
	if rec := a.do(http.MethodPost, "/v1/assessments/"+id+"/publish", nil); rec.Code != http.StatusOK {
		t.Fatalf("publish = %d", rec.Code)
	}
	rec = a.do(http.MethodPost, "/v1/assessments/"+id+"/publish", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("republicar = %d, quer 409", rec.Code)
	}
}

func TestCorrectionGradeInvalidScore(t *testing.T) {
	a := newAPI(t)
	classRec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	classID := decode(t, classRec)["id"].(string)
	studentRec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria"})
	studentID := decode(t, studentRec)["students"].([]any)[0].(map[string]any)["id"].(string)
	// A turma precisa estar na avaliação: o professor só lança submissão de
	// aluno matriculado numa turma da própria prova (M1).
	payload := assessmentPayload()
	payload["class_ids"] = []string{classID}
	asmRec := a.do(http.MethodPost, "/v1/assessments", payload)
	assessmentID := decode(t, asmRec)["id"].(string)
	corrRec := a.do(http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": assessmentID, "class_id": classID, "student_id": studentID, "student_name": "Maria",
	})
	id := decode(t, corrRec)["id"].(string)
	rec := a.do(http.MethodPost, "/v1/corrections/"+id+"/grade", map[string]any{"score": 11})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("score inválido = %d, quer 422", rec.Code)
	}
}

func TestClassCreateMissingName(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/classes", map[string]any{})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("class sem nome = %d, quer 422", rec.Code)
	}
}

func TestGenerateInvalidJSON(t *testing.T) {
	a := newAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/lesson-plans/generate", bytes.NewReader([]byte("{")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(httpapi.HeaderUser, "usr_ana")
	req.Header.Set(httpapi.HeaderRole, "professor")
	req.Header.Set(httpapi.HeaderTenant, "sch_a")
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("JSON inválido = %d, quer 422", rec.Code)
	}
}

func TestNewServerWithFullDeps(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	fake := &ai.Fake{}
	plansSvc := plans.New(repo, fake, analytics.NewRecorder(), clock, ids, plans.Options{Logger: log})
	classesSvc := classes.New(repo, clock, ids, log)
	calendarSvc := calendar.New(repo, clock, ids)
	settingsSvc := appsettings.New(repo, clock)
	reportsSvc := reports.New(repo, repo, repo)
	chatSvc := aichat.New(repo, calendarSvc, fake, clock, ids)
	srv := httpapi.NewServer(httpapi.Deps{
		Plans: plansSvc, Classes: classesSvc, Settings: settingsSvc, Calendar: calendarSvc,
		Questions: questions.New(repo, fake, clock, ids), Assessments: assessments.New(repo, fake, clock, ids, repo),
		Materials: materials.New(repo, fake, clock, ids), Corrections: corrections.New(repo, fake, clock, ids, repo, repo, nil),
		Reports: reportsSvc, Library: library.New(repo, repo, repo), AIChat: chatSvc,
		Home:          home.New(repo, repo, repo, repo, repo, calendarSvc, reportsSvc, chatSvc, settingsSvc, clock),
		Notifications: notifications.New(calendarSvc, repo, repo, clock),
	}, httpapi.NewDevAuth(), nil, nil)
	if srv.Handler() == nil {
		t.Fatal("handler nil")
	}
}
