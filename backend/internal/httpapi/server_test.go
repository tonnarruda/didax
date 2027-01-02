package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	appaudit "github.com/tonnarruda/didax/backend/internal/app/audit"
	applive "github.com/tonnarruda/didax/backend/internal/app/live"
	appquizzes "github.com/tonnarruda/didax/backend/internal/app/quizzes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/analytics"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/adapters/localstore"
	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	appfluency "github.com/tonnarruda/didax/backend/internal/app/fluency"
	"github.com/tonnarruda/didax/backend/internal/app/gradebook"
	"github.com/tonnarruda/didax/backend/internal/app/home"
	appinterventions "github.com/tonnarruda/didax/backend/internal/app/interventions"
	appinvestigations "github.com/tonnarruda/didax/backend/internal/app/investigations"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/notifications"
	appobservations "github.com/tonnarruda/didax/backend/internal/app/observations"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	appprivacy "github.com/tonnarruda/didax/backend/internal/app/privacy"
	"github.com/tonnarruda/didax/backend/internal/app/questions"
	apprecovery "github.com/tonnarruda/didax/backend/internal/app/recovery"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/edjwt"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var uuidRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// Testes de contrato: exercitam o roteamento, os códigos HTTP e a forma do
// envelope de erro descritos em specs/002-plano-aula/api.md.

type api struct {
	t       *testing.T
	handler http.Handler
	fake    *ai.Fake
	srv     *httpapi.Server
	plans   *plans.Service
	fluency *appfluency.Service
}

func newAPI(t *testing.T) *api {
	t.Helper()
	return newAPIWithBNCC(t, nil)
}

func newAPIWithBNCC(t *testing.T, catalog *bncc.Catalog) *api {
	t.Helper()
	return newAPIWithDeps(t, catalog, nil)
}

// newAPIWithDeps deixa o teste completar as dependências (ex.: créditos de IA)
// com o mesmo repositório e relógio do servidor.
func newAPIWithDeps(t *testing.T, catalog *bncc.Catalog, extra func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps)) *api {
	t.Helper()
	t.Setenv("BLOB_ENCRYPTION_KEY", "")
	fake := &ai.Fake{}
	repo := memrepo.New()
	svc := plans.New(
		repo, fake, analytics.NewRecorder(),
		&sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)},
		&sys.SeqIDGen{},
		plans.Options{Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Handoffs: repo},
	)
	svc.SetSchedule(repo, repo)
	classesSvc := classes.New(repo,
		&sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)},
		&sys.SeqIDGen{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	ids := &sys.SeqIDGen{}
	calendarSvc := calendar.New(repo, clock, ids)
	settingsSvc := appsettings.New(repo, clock).WithAvatars(repo)
	reportsSvc := reports.New(repo, repo, repo).WithClock(clock.Now)
	chatSvc := aichat.New(repo, calendarSvc, fake, clock, ids).WithPlans(svc)
	scanStore, err := localstore.NewLocalStorage(filepath.Join(t.TempDir(), "correction-scans"))
	if err != nil {
		t.Fatalf("scan storage: %v", err)
	}
	termsSvc := terms.New(repo, repo, clock)
	assessmentsSvc := assessments.New(repo, fake, clock, &sys.SeqIDGen{}, repo).WithSubmissions(repo).WithPeriods(termsSvc)
	gradebookSvc := gradebook.New(classesSvc, repo, repo, termsSvc, repo, clock)
	assessmentsSvc.WithChangeLock(gradebookSvc)
	classesSvc.WithAttendanceLock(gradebookSvc).WithSubjectRenamer(repo)
	correctionsSvc := corrections.New(repo, fake, clock, &sys.SeqIDGen{}, repo, repo, scanStore).WithGradeLock(gradebookSvc)
	// Histórico de alterações (F0-06) ligado em todos os testes HTTP.
	historySvc := appaudit.New(repo, clock, &sys.SeqIDGen{}, nil)
	correctionsSvc.WithAudit(historySvc)
	assessmentsSvc.WithAudit(historySvc)
	termsSvc.WithAudit(historySvc)
	gradebookSvc.WithAudit(historySvc)
	classesSvc.WithAudit(historySvc)
	deps := httpapi.Deps{
		Plans: svc, Classes: classesSvc,
		Settings:      settingsSvc,
		Calendar:      calendarSvc,
		Questions:     questions.New(repo, fake, clock, &sys.SeqIDGen{}),
		Assessments:   assessmentsSvc,
		Terms:         termsSvc,
		Gradebook:     gradebookSvc,
		Materials:     materials.New(repo, fake, clock, &sys.SeqIDGen{}).WithClasses(repo).WithPlans(repo),
		Corrections:   correctionsSvc,
		Reports:       reportsSvc,
		Library:       library.New(repo, repo, repo),
		AIChat:        chatSvc,
		Home:          home.New(repo, repo, repo, repo, repo, calendarSvc, reportsSvc, chatSvc, settingsSvc, clock),
		Notifications: notifications.New(calendarSvc, repo, repo, clock),
		History:       historySvc,
		// Sem PrivacyStore no memrepo: o catálogo e a permissão respondem; as
		// operações sobre dados são testadas no Mongo (adapters/mongo).
		Privacy:      appprivacy.New(nil, repo, nil, clock),
		Observations: appobservations.New(repo, repo, clock, &sys.SeqIDGen{}).WithAudit(historySvc),
		Quizzes:      appquizzes.New(repo, repo, clock, &sys.SeqIDGen{}).WithAI(fake),
		Live:         applive.New(repo, repo, repo, clock, &sys.SeqIDGen{}, applive.NewBroker()),
	}
	itvSvc := appinterventions.New(repo, repo, repo, reportsSvc.Analytics(), clock, &sys.SeqIDGen{}).
		WithSubmissions(repo).WithTeacherNames(classesSvc.TeacherNames).WithAudit(historySvc).WithFacts(repo)
	itvSvc.WithSnoozes(repo).WithInvestigations(repo).WithSuggestions(repo, fake)
	reportsSvc.Analytics().WithInvestigations(repo).WithSkillLinks(repo)
	deps.Investigations = appinvestigations.New(repo, repo, deps.Questions, clock, &sys.SeqIDGen{}).WithSkillLinks(repo).WithFacts(repo).WithInterventions(itvSvc).WithAudit(historySvc)
	deps.Interventions = itvSvc
	deps.Recovery = apprecovery.New(itvSvc, assessmentsSvc)
	if extra != nil {
		extra(repo, clock, &deps)
	}
	srv := httpapi.NewServer(deps, httpapi.NewDevAuth(), slog.New(slog.NewTextHandler(io.Discard, nil)), catalog)
	return &api{t: t, handler: srv.Handler(), fake: fake, srv: srv, plans: svc}
}

func writeBNCCFixture(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bncc.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	return path
}

// do executa uma requisição como a professora Ana.
func (a *api) do(method, path string, body any) *httptest.ResponseRecorder {
	return a.doAs(method, path, body, map[string]string{
		httpapi.HeaderUser:    "usr_ana",
		httpapi.HeaderName:    "Prof. Ana",
		httpapi.HeaderRole:    "professor",
		httpapi.HeaderTenant:  "sch_a",
		httpapi.HeaderClasses: "cls_9a",
	})
}

func (a *api) doAs(method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	a.t.Helper()
	if rec := a.asSchool(method, path, body, headers); rec != nil {
		return rec
	}
	return a.send(method, path, body, headers)
}

// asSchool é a montagem do cenário dos testes de outros recursos (SPEC-025):
// a turma e a matrícula são da gestão. Quando o professor do teste "cria a
// turma" ou "adiciona aluno", a requisição vai como a administração da
// escola, com o professor na disciplina, e a resposta é a turma como antes.
// As regras da SPEC-025 têm testes próprios sem este desvio
// (student_accounts_test.go), que provam o 403 do professor.
func (a *api) asSchool(method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	if method != http.MethodPost {
		return nil
	}
	prof := headers[httpapi.HeaderRole] == "professor"
	admin := map[string]string{httpapi.HeaderUser: "usr_adm_test", httpapi.HeaderName: "Secretaria",
		httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: headers[httpapi.HeaderTenant]}
	in, _ := body.(map[string]any)
	if path == "/v1/classes" && prof {
		cp := map[string]any{"teacher_id": headers[httpapi.HeaderUser]}
		for k, v := range in {
			cp[k] = v
		}
		return a.send(method, path, cp, admin)
	}
	classID, ok := strings.CutPrefix(path, "/v1/classes/")
	if !ok || !strings.HasSuffix(classID, "/students") || strings.Count(classID, "/") != 1 {
		return nil
	}
	classID = strings.TrimSuffix(classID, "/students")
	// A professora precisa ver a turma; se não vê, a resposta é a dela (404).
	if rec := a.send(http.MethodGet, "/v1/classes/"+classID, nil, headers); rec.Code != http.StatusOK {
		return rec
	}
	// A gestão matricula como ela mesma (o recorte da coordenação vale); o
	// professor, pela administração.
	if !prof {
		admin = headers
	}
	st := map[string]any{"confirm_duplicate": true}
	for k, v := range in {
		st[k] = v
	}
	rec := a.send(http.MethodPost, "/v1/school/students", st, admin)
	if rec.Code != http.StatusCreated {
		return rec
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if rec := a.send(http.MethodPost, "/v1/classes/"+classID+"/enrollments", map[string]any{"student_ids": []any{created["id"]}}, admin); rec.Code != http.StatusOK {
		return rec
	}
	out := a.send(http.MethodGet, "/v1/classes/"+classID, nil, headers)
	if out.Code == http.StatusOK {
		out.Code = http.StatusCreated
	}
	return out
}

func (a *api) send(method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	a.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			a.t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

// createPlan grava um plano da professora Ana direto no serviço (não há rota
// de plano sem IA, SPEC-024 PL-01) e devolve o plano como a API o mostra.
func (a *api) createPlan() map[string]any {
	a.t.Helper()
	actor := lessonplan.Actor{UserID: "usr_ana", Name: "Prof. Ana", Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_9a"}}
	p, err := a.plans.Create(context.Background(), actor, plans.CreateInput{
		Info: lessonplan.Info{Title: "Revolução Francesa", Subject: "História", Grade: "9º ano", DurationMinutes: 100},
		Content: lessonplan.Content{
			Objectives: []string{"Identificar as causas"},
			Stages:     []lessonplan.Stage{{Name: "Introdução", DurationMinutes: 20, Description: "Repertório"}},
		},
	})
	if err != nil {
		a.t.Fatalf("criar plano: %v", err)
	}
	rec := a.do(http.MethodGet, "/v1/lesson-plans/"+p.ID, nil)
	if rec.Code != http.StatusOK {
		a.t.Fatalf("GET plano = %d, corpo: %s", rec.Code, rec.Body)
	}
	return decode(a.t, rec)
}

// submitForReview envia o rascunho para aprovação como a professora dona.
// Rascunho não enviado fica oculto da coordenação.
func (a *api) submitForReview(id string) {
	a.t.Helper()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+id+"/submit-review", nil)
	if rec.Code != http.StatusOK {
		a.t.Fatalf("submit-review = %d — %s", rec.Code, rec.Body)
	}
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("resposta não é JSON: %v — corpo: %s", err, rec.Body)
	}
	return out
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	body := decode(t, rec)
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("resposta sem envelope de erro: %s", rec.Body)
	}
	code, _ := errObj["code"].(string)
	return code
}

// ------------------------------------------------------------------- rotas ---

func TestHealthzIsPublic(t *testing.T) {
	a := newAPI(t)
	rec := a.doAs(http.MethodGet, "/v1/healthz", nil, nil)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, quer 200 (health check não exige credencial)", rec.Code)
	}
}

func TestUnauthenticatedRequestIs401(t *testing.T) {
	a := newAPI(t)
	rec := a.doAs(http.MethodGet, "/v1/lesson-plans", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, quer 401", rec.Code)
	}
	if got := errorCode(t, rec); got != "unauthenticated" {
		t.Errorf("code = %q, quer unauthenticated", got)
	}
}

func TestCreateReturns201WithPlan(t *testing.T) {
	a := newAPI(t)
	body := a.createPlan()

	if body["status"] != "draft" {
		t.Errorf("status = %v, quer draft", body["status"])
	}
	if body["version"] != float64(1) {
		t.Errorf("version = %v, quer 1", body["version"])
	}
	if body["id"] == "" || body["id"] == nil {
		t.Error("resposta sem id")
	}
	// As listas devem vir como [] e não null, para o cliente não precisar de guarda.
	content, _ := body["content"].(map[string]any)
	if content["resources"] == nil {
		t.Error("content.resources veio null; deveria ser []")
	}
}

func TestUpdateWithUnknownFieldIs422(t *testing.T) {
	// Campo desconhecido é erro, não silêncio: um typo no nome do campo precisa
	// falhar em vez de ser ignorado.
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPatch, "/v1/lesson-plans/"+p["id"].(string), map[string]any{
		"expected_version": p["version"],
		"disciplina":       "História", // deveria ser info.subject
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, quer 422", rec.Code)
	}
	if got := errorCode(t, rec); got != "validation_failed" {
		t.Errorf("code = %q", got)
	}
}

// SPEC-024 PL-01: não existe plano de aula manual. A rota de criar plano sem
// IA saiu; listar continua.
func TestManualPlanRouteRemoved(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/lesson-plans", map[string]any{"info": map[string]any{"title": "x"}})
	if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
		t.Fatalf("POST /v1/lesson-plans = %d, quer 405 ou 404", rec.Code)
	}
	if rec := a.do(http.MethodGet, "/v1/lesson-plans", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/lesson-plans = %d", rec.Code)
	}
}

func TestSearchBNCCSkills(t *testing.T) {
	path := writeBNCCFixture(t, `[
		{"code":"EF04MA05","stage":"EF","description":"Utilizar e comparar frações","years":"04","component":"MA","component_name":"Matemática"},
		{"code":"EF09HI03","stage":"EF","description":"Identificar revoluções burguesas","years":"09","component":"HI","component_name":"História"}
	]`)
	cat, err := bncc.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	a := newAPIWithBNCC(t, cat)

	rec := a.do(http.MethodGet, "/v1/bncc/skills?q=frações&limit=5", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	items, _ := body["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items = %v, quer 1", items)
	}
	first := items[0].(map[string]any)
	if first["code"] != "EF04MA05" {
		t.Errorf("code = %v", first["code"])
	}

	// Com disciplina + ano, pré-carrega o recorte mesmo sem q.
	rec = a.do(http.MethodGet, "/v1/bncc/skills?subject=Matemática&grade=4º%20ano&limit=10", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("filtrado = %d, corpo: %s", rec.Code, rec.Body)
	}
	body = decode(t, rec)
	items, _ = body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["code"] != "EF04MA05" {
		t.Fatalf("filtrado = %v, quer só EF04MA05", items)
	}
}

func TestGenerateReturns201(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "9º ano", "theme": "Frações",
		"duration_minutes": 50, "methodology": "sala_invertida",
		"language": "pt-BR",
		"skills": []map[string]any{
			{"code": "EF09MA05", "description": "Frações"},
		},
		"knowledge_objects": "Usar exemplos do cotidiano",
		"attachments":       []map[string]any{{"name": "slides.pdf"}},
		"web_search":        false,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["origin"] != "ai" {
		t.Errorf("origin = %v, quer ai", body["origin"])
	}
	content := body["content"].(map[string]any)
	if comps, _ := content["competencies"].([]any); len(comps) == 0 {
		t.Error("AC-03: competências BNCC vazias na resposta")
	}
}

func TestGenerateAIFailureIs503AndRetryable(t *testing.T) {
	// FR-34 — o cliente precisa saber que pode tentar de novo.
	a := newAPI(t)
	a.fake.Err = ai.ErrUnavailable

	rec := a.do(http.MethodPost, "/v1/lesson-plans/generate", map[string]any{
		"subject": "Matemática", "grade": "9º ano", "theme": "Frações",
	})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, quer 503", rec.Code)
	}
	body := decode(t, rec)
	errObj := body["error"].(map[string]any)
	if errObj["code"] != "ai_unavailable" {
		t.Errorf("code = %v", errObj["code"])
	}
	if errObj["retryable"] != true {
		t.Errorf("retryable = %v, quer true", errObj["retryable"])
	}
}

func TestGetNotFoundIs404(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/lesson-plans/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quer 404", rec.Code)
	}
	if got := errorCode(t, rec); got != "not_found" {
		t.Errorf("code = %q", got)
	}
}

func TestPlanIDMustBeUUID(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{
		"/v1/lesson-plans/lp_inexistente",
		"/v1/lesson-plans/nao-e-uuid",
		"/v1/lesson-plans/123",
	} {
		rec := a.do(http.MethodGet, path, nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d, quer 422", path, rec.Code)
			continue
		}
		if got := errorCode(t, rec); got != "validation_failed" {
			t.Errorf("%s: code = %q", path, got)
		}
	}
}

func TestUpdateVersionConflictIs409(t *testing.T) {
	// AC-09 — o cliente precisa distinguir conflito de versão de outros 409.
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)

	rec := a.do(http.MethodPatch, "/v1/lesson-plans/"+id, map[string]any{
		"expected_version": 1,
		"info":             map[string]any{"title": "primeiro"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("primeira edição = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPatch, "/v1/lesson-plans/"+id, map[string]any{
		"expected_version": 1, // desatualizado
		"info":             map[string]any{"title": "segundo"},
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, quer 409", rec.Code)
	}
	if got := errorCode(t, rec); got != "version_conflict" {
		t.Errorf("code = %q, quer version_conflict", got)
	}
}

func TestForbiddenIs403(t *testing.T) {
	// TC-N05 — coordenador não edita plano da professora (enviado para
	// revisão; rascunho nem aparece para a coordenação).
	a := newAPI(t)
	p := a.createPlan()
	a.submitForReview(p["id"].(string))
	rec := a.doAs(http.MethodPatch, "/v1/lesson-plans/"+p["id"].(string),
		map[string]any{"expected_version": p["version"], "info": map[string]any{"title": "x"}},
		map[string]string{
			httpapi.HeaderUser:   "usr_coord",
			httpapi.HeaderRole:   "coordenador",
			httpapi.HeaderTenant: "sch_a",
		})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403", rec.Code)
	}
	if got := errorCode(t, rec); got != "forbidden" {
		t.Errorf("code = %q", got)
	}
}

func TestApproveByProfessorIsForbiddenHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/approve", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, quer 403 — corpo: %s", rec.Code, rec.Body)
	}
	if got := errorCode(t, rec); got != "forbidden" {
		t.Errorf("code = %q", got)
	}
}

func TestCoordinatorHomeHTTP(t *testing.T) {
	a := newAPI(t)
	plan := a.createPlan()
	a.submitForReview(plan["id"].(string))

	coord := map[string]string{
		httpapi.HeaderUser:   "usr_coord",
		httpapi.HeaderName:   "Coord. Célia",
		httpapi.HeaderRole:   "coordenador",
		httpapi.HeaderTenant: "sch_a",
	}
	rec := a.doAs(http.MethodGet, "/v1/coordenador/home", nil, coord)
	if rec.Code != http.StatusOK {
		t.Fatalf("coord home status = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	stats, _ := body["stats"].(map[string]any)
	if stats == nil {
		t.Fatalf("stats ausente: %v", body)
	}
	if int(stats["plans"].(float64)) != 1 {
		t.Errorf("stats.plans = %v, quer 1", stats["plans"])
	}
	recentPlans, _ := body["recent_plans"].([]any)
	if len(recentPlans) != 1 {
		t.Fatalf("recent_plans len = %d, quer 1", len(recentPlans))
	}
	card, _ := recentPlans[0].(map[string]any)
	info, _ := plan["info"].(map[string]any)
	if card["id"] != plan["id"] || card["title"] != info["title"] {
		t.Fatalf("recent_plans[0] = %+v, quer id/título do plano criado", card)
	}
	if _, ok := body["recent_assessments"].([]any); !ok {
		t.Error("recent_assessments ausente ou inválido")
	}

	rec = a.do(http.MethodGet, "/v1/coordenador/home", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("professor home status = %d, quer 403 — %s", rec.Code, rec.Body)
	}
	if got := errorCode(t, rec); got != "forbidden" {
		t.Errorf("code = %q", got)
	}
}

func TestStudentHomeHTTP(t *testing.T) {
	a := newAPI(t)

	classRec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	if classRec.Code != http.StatusCreated {
		t.Fatalf("POST class = %d, corpo: %s", classRec.Code, classRec.Body)
	}
	classID := decode(t, classRec)["id"].(string)

	studentRec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria"})
	if studentRec.Code != http.StatusCreated {
		t.Fatalf("POST student = %d, corpo: %s", studentRec.Code, studentRec.Body)
	}
	studentID := decode(t, studentRec)["students"].([]any)[0].(map[string]any)["id"].(string)

	asmRec := a.do(http.MethodPost, "/v1/assessments", map[string]any{
		"title": "Prova", "subject": "Mat", "grade": "9º", "class_ids": []string{classID},
		"items": []map[string]any{{"prompt": "Q", "type": "open", "points": 1}},
	})
	if asmRec.Code != http.StatusCreated {
		t.Fatalf("POST assessment = %d, corpo: %s", asmRec.Code, asmRec.Body)
	}
	asmID := decode(t, asmRec)["id"].(string)
	if rec := a.do(http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil); rec.Code != http.StatusOK {
		t.Fatalf("POST publish = %d, corpo: %s", rec.Code, rec.Body)
	}

	stuHeaders := map[string]string{
		httpapi.HeaderUser:   studentID,
		httpapi.HeaderName:   "Maria",
		httpapi.HeaderRole:   "aluno",
		httpapi.HeaderTenant: "sch_a",
	}
	rec := a.doAs(http.MethodGet, "/v1/aluno/home", nil, stuHeaders)
	if rec.Code != http.StatusOK {
		t.Fatalf("aluno home status = %d — %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	stats, _ := body["stats"].(map[string]any)
	if stats == nil || int(stats["classes"].(float64)) != 1 {
		t.Fatalf("stats = %v, quer classes=1", body["stats"])
	}
	if int(stats["assessments"].(float64)) != 1 {
		t.Fatalf("stats.assessments = %v, quer 1", stats["assessments"])
	}

	rec = a.do(http.MethodGet, "/v1/aluno/home", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("professor home status = %d, quer 403 — %s", rec.Code, rec.Body)
	}
	if got := errorCode(t, rec); got != "forbidden" {
		t.Errorf("code = %q", got)
	}
}

func TestApproveAlreadyPublishedIsConflictHTTP(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	a.submitForReview(id)
	coord := map[string]string{
		httpapi.HeaderUser:   "usr_coord",
		httpapi.HeaderName:   "Coord. Célia",
		httpapi.HeaderRole:   "coordenador",
		httpapi.HeaderTenant: "sch_a",
	}
	rec := a.doAs(http.MethodPost, "/v1/lesson-plans/"+id+"/approve", nil, coord)
	if rec.Code != http.StatusOK {
		t.Fatalf("primeira approve = %d — %s", rec.Code, rec.Body)
	}
	rec = a.doAs(http.MethodPost, "/v1/lesson-plans/"+id+"/approve", nil, coord)
	if rec.Code != http.StatusConflict {
		t.Fatalf("segunda approve = %d, quer 409 — %s", rec.Code, rec.Body)
	}
	if got := errorCode(t, rec); got != "conflict" {
		t.Errorf("code = %q", got)
	}
}

func TestLifecycleRoutes(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	a.submitForReview(id)
	base := "/v1/lesson-plans/" + id

	steps := []struct {
		method, path string
		wantStatus   int
		wantField    string
		wantValue    any
	}{
		{http.MethodPost, base + "/approve", http.StatusOK, "status", "published"},
		{http.MethodPut, base + "/favorite", http.StatusOK, "favorite", true},
		{http.MethodDelete, base + "/favorite", http.StatusOK, "favorite", false},
		{http.MethodPost, base + "/archive", http.StatusOK, "status", "archived"},
		{http.MethodPost, base + "/unarchive", http.StatusOK, "status", "published"},
		{http.MethodDelete, base, http.StatusOK, "status", "trashed"},
		{http.MethodPost, base + "/restore", http.StatusOK, "status", "published"},
	}

	coord := map[string]string{
		httpapi.HeaderUser:   "usr_coord",
		httpapi.HeaderName:   "Coord. Célia",
		httpapi.HeaderRole:   "coordenador",
		httpapi.HeaderTenant: "sch_a",
	}
	for _, s := range steps {
		var rec *httptest.ResponseRecorder
		if strings.HasSuffix(s.path, "/approve") {
			rec = a.doAs(s.method, s.path, nil, coord)
		} else {
			rec = a.do(s.method, s.path, nil)
		}
		if rec.Code != s.wantStatus {
			t.Fatalf("%s %s = %d, quer %d — corpo: %s", s.method, s.path, rec.Code, s.wantStatus, rec.Body)
		}
		body := decode(t, rec)
		if body[s.wantField] != s.wantValue {
			t.Errorf("%s %s: %s = %v, quer %v", s.method, s.path, s.wantField, body[s.wantField], s.wantValue)
		}
	}
}

func TestDuplicateReturns201(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+p["id"].(string)+"/duplicate", nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["origin"] != "duplicate" {
		t.Errorf("origin = %v, quer duplicate", body["origin"])
	}
	if body["id"] == p["id"] {
		t.Error("a cópia reusou o ID do original")
	}
}

func TestVersionRoutes(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)
	base := "/v1/lesson-plans/" + id + "/versions"

	// Gera a versão 2.
	if rec := a.do(http.MethodPatch, "/v1/lesson-plans/"+id, map[string]any{
		"expected_version": 1,
		"content":          map[string]any{"methodology": "Sala invertida"},
	}); rec.Code != http.StatusOK {
		t.Fatalf("update = %d, corpo: %s", rec.Code, rec.Body)
	}

	// Listar.
	rec := a.do(http.MethodGet, base, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET versions = %d", rec.Code)
	}
	items := decode(t, rec)["items"].([]any)
	if len(items) != 2 {
		t.Errorf("len(items) = %d, quer 2", len(items))
	}

	// Buscar uma versão.
	rec = a.do(http.MethodGet, base+"/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET versions/1 = %d, corpo: %s", rec.Code, rec.Body)
	}
	if decode(t, rec)["number"] != float64(1) {
		t.Error("número da versão errado")
	}

	// Diff — a rota /versions/diff não pode ser capturada por /versions/{number}.
	rec = a.do(http.MethodGet, base+"/diff?from=1&to=2", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET versions/diff = %d, corpo: %s", rec.Code, rec.Body)
	}
	changes := decode(t, rec)["changes"].([]any)
	if len(changes) != 1 {
		t.Errorf("len(changes) = %d, quer 1", len(changes))
	}

	// Restaurar.
	rec = a.do(http.MethodPost, base+"/1/restore", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST versions/1/restore = %d, corpo: %s", rec.Code, rec.Body)
	}
	if decode(t, rec)["version"] != float64(3) {
		t.Error("restaurar deveria gerar a versão 3")
	}

	// Número não numérico é 422, não 404.
	rec = a.do(http.MethodGet, base+"/abc", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("GET versions/abc = %d, quer 422", rec.Code)
	}
}

func TestShareRoutes(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	base := "/v1/lesson-plans/" + p["id"].(string) + "/shares"

	rec := a.do(http.MethodPost, base, map[string]any{
		"target": "user", "target_id": "usr_bruno", "access": "edit",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST shares = %d, corpo: %s", rec.Code, rec.Body)
	}
	share := decode(t, rec)
	shareID := share["id"].(string)
	if share["access"] != "edit" {
		t.Errorf("access = %v", share["access"])
	}

	rec = a.do(http.MethodDelete, base+"/"+shareID, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE shares = %d, quer 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 deveria ter corpo vazio, veio: %s", rec.Body)
	}

	rec = a.do(http.MethodDelete, base+"/shr_inexistente", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("DELETE inexistente = %d, quer 404", rec.Code)
	}
}

func TestExportRoutes(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	base := "/v1/lesson-plans/" + p["id"].(string) + "/export"

	cases := map[string]string{
		"json":     "application/json",
		"markdown": "text/markdown; charset=utf-8",
		"html":     "text/html; charset=utf-8",
	}
	for format, wantType := range cases {
		rec := a.do(http.MethodGet, base+"?format="+format, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("export %s = %d, corpo: %s", format, rec.Code, rec.Body)
		}
		if got := rec.Header().Get("Content-Type"); got != wantType {
			t.Errorf("export %s: Content-Type = %q, quer %q", format, got, wantType)
		}
		if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
			t.Errorf("export %s: Content-Disposition = %q", format, cd)
		}
		if !strings.Contains(rec.Body.String(), "Revolução Francesa") {
			t.Errorf("export %s: não contém o título", format)
		}
	}

	// TC-N04 — docx está fora de escopo.
	rec := a.do(http.MethodGet, base+"?format=docx", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("export docx = %d, quer 422", rec.Code)
	}
	if got := errorCode(t, rec); got != "unsupported_export_format" {
		t.Errorf("code = %q", got)
	}
}

func TestAIRoutes(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)

	// FR-31 — ação de transformação devolve 200 com plano e resumo.
	rec := a.do(http.MethodPost, "/v1/lesson-plans/"+id+"/ai/simplify", map[string]any{
		"expected_version": 1, "section": "stages",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("ai/simplify = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["plan"] == nil || body["summary"] == "" {
		t.Errorf("resposta incompleta: %s", rec.Body)
	}

	// FR-33 — ação delegada devolve 202 com o handoff, e sem corpo na requisição.
	rec = a.do(http.MethodPost, "/v1/lesson-plans/"+id+"/ai/generate_slides", nil)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("ai/generate_slides = %d, quer 202 — corpo: %s", rec.Code, rec.Body)
	}
	body = decode(t, rec)
	handoff, ok := body["handoff"].(map[string]any)
	if !ok {
		t.Fatalf("resposta sem handoff: %s", rec.Body)
	}
	if handoff["module"] != "slides" {
		t.Errorf("module = %v, quer slides", handoff["module"])
	}
	if body["plan"] != nil {
		t.Error("handoff não deveria devolver plano")
	}

	// Ação desconhecida é 422.
	rec = a.do(http.MethodPost, "/v1/lesson-plans/"+id+"/ai/telepatia", map[string]any{
		"expected_version": 2,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("ai/telepatia = %d, quer 422", rec.Code)
	}
}

func TestListQueryParameters(t *testing.T) {
	a := newAPI(t)
	a.createPlan()

	cases := []struct {
		query     string
		wantCount int
	}{
		{"", 1},
		{"?subject=História", 1},
		{"?subject=Matemática", 0},
		{"?q=revolução", 1},
		{"?q=fotossíntese", 0},
		{"?year=2026", 1},
		{"?favorite=true", 0},
		{"?status=draft", 1},
		{"?status=archived", 0},
		{"?limit=1", 1},
	}
	for _, c := range cases {
		rec := a.do(http.MethodGet, "/v1/lesson-plans"+c.query, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, corpo: %s", c.query, rec.Code, rec.Body)
		}
		items, _ := decode(t, rec)["items"].([]any)
		if len(items) != c.wantCount {
			t.Errorf("GET %s: %d itens, quer %d", c.query, len(items), c.wantCount)
		}
	}

	// Parâmetro numérico inválido é 422.
	rec := a.do(http.MethodGet, "/v1/lesson-plans?year=abc", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("year=abc = %d, quer 422", rec.Code)
	}
	// Cursor corrompido é 422, não 500.
	rec = a.do(http.MethodGet, "/v1/lesson-plans?cursor=!!!", nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("cursor inválido = %d, quer 422", rec.Code)
	}
}

func TestOnboardingRoute(t *testing.T) {
	a := newAPI(t)

	rec := a.do(http.MethodGet, "/v1/lesson-plans/onboarding", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["first_access"] != true {
		t.Errorf("first_access = %v, quer true", body["first_access"])
	}

	a.createPlan()
	rec = a.do(http.MethodGet, "/v1/lesson-plans/onboarding", nil)
	if decode(t, rec)["first_access"] != false {
		t.Error("depois de criar, first_access deveria ser false")
	}
}

func TestCrossTenantIs404(t *testing.T) {
	// TC-N12 — nem o administrador de outra escola enxerga o plano.
	a := newAPI(t)
	p := a.createPlan()

	rec := a.doAs(http.MethodGet, "/v1/lesson-plans/"+p["id"].(string), nil,
		map[string]string{
			httpapi.HeaderUser:   "usr_root",
			httpapi.HeaderRole:   "administrador",
			httpapi.HeaderTenant: "sch_b",
		})
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, quer 404 (PM-06)", rec.Code)
	}
}

func TestArchivedPlanEditIs409(t *testing.T) {
	// TC-N09.
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)

	if rec := a.do(http.MethodPost, "/v1/lesson-plans/"+id+"/archive", nil); rec.Code != http.StatusOK {
		t.Fatalf("archive = %d", rec.Code)
	}
	rec := a.do(http.MethodPatch, "/v1/lesson-plans/"+id, map[string]any{
		"expected_version": 1,
		"info":             map[string]any{"title": "x"},
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, quer 409", rec.Code)
	}
	if got := errorCode(t, rec); got != "conflict" {
		t.Errorf("code = %q, quer conflict", got)
	}
}

// -------------------------------------------------------------------- JWT ----

func TestJWTAuthRejectsBadTokens(t *testing.T) {
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, nil)
	now := clock.Now()
	tok := func(c edjwt.Claims) string {
		t.Helper()
		s, err := edjwt.Sign(priv, c)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	cases := map[string]string{
		"vazio":           "",
		"não é jwt":       "abc",
		"partes faltando": "a.b",
		"alg none":        "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.e30.x",
		"claims faltando": tok(edjwt.Claims{Sub: "u", Role: "professor", Tenant: "", Iss: "didax", Aud: "didax-api", JTI: "j", Iat: now.Unix(), Exp: now.Add(time.Hour).Unix()}),
		"papel inválido":  tok(edjwt.Claims{Sub: "u", Role: "secretario", Tenant: "t", Iss: "didax", Aud: "didax-api", JTI: "j", Iat: now.Unix(), Exp: now.Add(time.Hour).Unix()}),
		"token expirado":  tok(edjwt.Claims{Sub: "u", Role: "professor", Tenant: "t", Iss: "didax", Aud: "didax-api", JTI: "j", Iat: now.Unix(), Exp: 1000}),
		"nbf futuro":      tok(edjwt.Claims{Sub: "u", Role: "professor", Tenant: "t", Iss: "didax", Aud: "didax-api", JTI: "j", Iat: now.Unix(), Exp: now.Add(2 * time.Hour).Unix(), Nbf: now.Add(time.Hour).Unix()}),
		"iss errado":      tok(edjwt.Claims{Sub: "u", Role: "professor", Tenant: "t", Iss: "outro", Aud: "didax-api", JTI: "j", Iat: now.Unix(), Exp: now.Add(time.Hour).Unix()}),
	}
	for name, token := range cases {
		req := httptest.NewRequest(http.MethodGet, "/v1/lesson-plans", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if _, err := auth.Actor(req); err == nil {
			t.Errorf("%s: deveria ter sido recusado", name)
		}
	}
}

func TestJWTAuthAcceptsValidToken(t *testing.T) {
	priv, pub, err := edjwt.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	clock := &sys.FixedClock{T: time.Date(2026, 5, 20, 14, 0, 0, 0, time.UTC)}
	auth := httpapi.NewJWTAuth(pub, "didax", "didax-api", clock, nil)

	exp := clock.Now().Add(time.Hour).Unix()
	token, err := edjwt.Sign(priv, edjwt.Claims{
		Sub: "usr_ana", Name: "Prof. Ana", Role: "professor", Tenant: "sch_a",
		Classes: []string{"cls_9a"}, Iss: "didax", Aud: "didax-api", JTI: "j1",
		Iat: clock.Now().Unix(), Exp: exp,
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/lesson-plans", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	actor, err := auth.Actor(req)
	if err != nil {
		t.Fatalf("token válido recusado: %v", err)
	}
	if actor.UserID != "usr_ana" || actor.TenantID != "sch_a" {
		t.Errorf("ator = %+v", actor)
	}
	if len(actor.ClassIDs) != 1 || actor.ClassIDs[0] != "cls_9a" {
		t.Errorf("turmas = %v", actor.ClassIDs)
	}
}

// ------------------------------------------------------------------- FR-37 ----

func TestPurgeRoutes(t *testing.T) {
	a := newAPI(t)
	p := a.createPlan()
	id := p["id"].(string)

	// Plano ativo não é purgável: exige os dois passos.
	rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+id+"/purge", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("purgar plano ativo = %d, quer 409", rec.Code)
	}
	if got := errorCode(t, rec); got != "conflict" {
		t.Errorf("code = %q, quer conflict", got)
	}

	if rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+id, nil); rec.Code != http.StatusOK {
		t.Fatalf("mover para a lixeira = %d", rec.Code)
	}

	rec = a.do(http.MethodDelete, "/v1/lesson-plans/"+id+"/purge", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("purgar = %d, quer 204 — corpo: %s", rec.Code, rec.Body)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("204 deveria ter corpo vazio, veio: %s", rec.Body)
	}

	// Purgado de vez: nem o plano, nem o histórico.
	if rec := a.do(http.MethodGet, "/v1/lesson-plans/"+id, nil); rec.Code != http.StatusNotFound {
		t.Errorf("plano purgado = %d, quer 404", rec.Code)
	}
	if rec := a.do(http.MethodGet, "/v1/lesson-plans/"+id+"/versions", nil); rec.Code != http.StatusNotFound {
		t.Errorf("histórico de plano purgado = %d, quer 404", rec.Code)
	}
	// Purgar duas vezes: o segundo é 404, não 500.
	if rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+id+"/purge", nil); rec.Code != http.StatusNotFound {
		t.Errorf("purgar de novo = %d, quer 404", rec.Code)
	}
}

func TestEmptyTrashRoute(t *testing.T) {
	a := newAPI(t)

	first := a.createPlan()["id"].(string)
	second := a.createPlan()["id"].(string)
	active := a.createPlan()["id"].(string)

	for _, id := range []string{first, second} {
		if rec := a.do(http.MethodDelete, "/v1/lesson-plans/"+id, nil); rec.Code != http.StatusOK {
			t.Fatalf("mover %s para a lixeira = %d", id, rec.Code)
		}
	}

	rec := a.do(http.MethodPost, "/v1/lesson-plans/trash/empty", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("esvaziar lixeira = %d — corpo: %s", rec.Code, rec.Body)
	}
	if got := decode(t, rec)["purged"]; got != float64(2) {
		t.Errorf("purged = %v, quer 2", got)
	}

	// A lixeira ficou vazia e o plano ativo não foi tocado.
	rec = a.do(http.MethodGet, "/v1/lesson-plans?status=trashed", nil)
	if items, _ := decode(t, rec)["items"].([]any); len(items) != 0 {
		t.Errorf("lixeira = %d itens, quer 0", len(items))
	}
	if rec := a.do(http.MethodGet, "/v1/lesson-plans/"+active, nil); rec.Code != http.StatusOK {
		t.Errorf("plano ativo = %d, quer 200", rec.Code)
	}

	// Esvaziar lixeira vazia é 200 com zero, não erro.
	rec = a.do(http.MethodPost, "/v1/lesson-plans/trash/empty", nil)
	if rec.Code != http.StatusOK || decode(t, rec)["purged"] != float64(0) {
		t.Errorf("esvaziar lixeira vazia = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestPurgeRouteDoesNotShadowPlanIds(t *testing.T) {
	// A rota literal /trash/empty convive com /{id}/…: um plano continua
	// alcançável, porque os IDs são UUID (nunca "trash").
	a := newAPI(t)
	id := a.createPlan()["id"].(string)
	if !uuidRE.MatchString(id) {
		t.Fatalf("id = %q, esperava UUID v4", id)
	}
	if rec := a.do(http.MethodGet, "/v1/lesson-plans/"+id, nil); rec.Code != http.StatusOK {
		t.Errorf("GET do plano = %d, quer 200", rec.Code)
	}
}

func TestSettingsRoutes(t *testing.T) {
	a := newAPI(t)
	if rec := a.do(http.MethodGet, "/v1/me/settings", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET settings = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec := a.do(http.MethodPatch, "/v1/me/settings", map[string]any{"locale": "en-US"})
	if rec.Code != http.StatusOK || decode(t, rec)["locale"] != "en-US" {
		t.Fatalf("PATCH settings = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestCalendarRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST evento = %d, corpo: %s", rec.Code, rec.Body)
	}
	id := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodGet, "/v1/calendar/events?from=2026-05-20T14:00:00Z&to=2026-05-20T17:00:00Z", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET eventos = %d, corpo: %s", rec.Code, rec.Body)
	}
	if rec := a.do(http.MethodDelete, "/v1/calendar/events/"+id, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE evento = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestAttendanceRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST turma = %d, corpo: %s", rec.Code, rec.Body)
	}
	id := decode(t, rec)["id"].(string)
	rec = a.do(http.MethodPost, "/v1/classes/"+id+"/students", map[string]any{"name": "Aluno"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST aluno = %d, corpo: %s", rec.Code, rec.Body)
	}
	students := decode(t, rec)["students"].([]any)
	studentID := students[0].(map[string]any)["id"].(string)
	rec = a.do(http.MethodPut, "/v1/classes/"+id+"/attendance", map[string]any{
		"date":  "2026-05-20",
		"marks": []map[string]any{{"student_id": studentID, "present": true}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT frequência = %d, corpo: %s", rec.Code, rec.Body)
	}
	if rec := a.do(http.MethodGet, "/v1/classes/"+id+"/attendance", nil); rec.Code != http.StatusOK {
		t.Fatalf("GET frequência = %d, corpo: %s", rec.Code, rec.Body)
	}
}

func TestReportsLibraryHomeNotificationsAndTipRoutes(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{
		"/v1/reports/summary",
		"/v1/reports/bncc-coverage?year=2026&bimester=2",
		"/v1/library?limit=5",
		"/v1/ai/tip",
		"/v1/home",
		"/v1/notifications",
		"/v1/ai/threads/current/messages",
	} {
		if rec := a.do(http.MethodGet, path, nil); rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, corpo: %s", path, rec.Code, rec.Body)
		}
	}
}

func TestAIChatPostRoute(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/ai/threads/current/messages", map[string]any{"content": "Ajude com um plano"})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST chat = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if messages, ok := body["messages"].([]any); !ok || len(messages) != 2 {
		t.Fatalf("mensagens = %#v", body["messages"])
	}
}

func TestAIChatTipRoute(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodGet, "/v1/ai/tip", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET tip = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	if body["cta_path"] != "/planos/novo" || body["cta_label"] != "Criar plano de aula" {
		t.Fatalf("tip = %#v", body)
	}
}

func assessmentPayload() map[string]any {
	return map[string]any{
		"title": "Prova de História", "subject": "História", "grade": "9º ano",
		"items": []map[string]any{
			{"prompt": "Explique a Revolução Francesa.", "type": "open", "answer": "texto", "points": 1, "difficulty": "medium"},
		},
	}
}

func questionPayload() map[string]any {
	return map[string]any{
		"prompt": "Quanto é 2 + 2?", "type": "mcq", "choices": []string{"3", "4"},
		"answer": "4", "difficulty": "easy", "subject": "Matemática", "grade": "5º ano",
	}
}

func materialPayload() map[string]any {
	return map[string]any{
		"title": "Slides Frações", "type": "slides", "subject": "Matemática", "grade": "9º ano",
		"outline": []string{"Introdução"}, "body": "Conteúdo do material",
	}
}

func coordHeaders() map[string]string {
	return map[string]string{
		httpapi.HeaderUser:   "usr_coord",
		httpapi.HeaderName:   "Coord. Célia",
		httpapi.HeaderRole:   "coordenador",
		httpapi.HeaderTenant: "sch_a",
	}
}

func TestAssessmentRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST assessment = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	id := body["id"].(string)

	rec = a.do(http.MethodGet, "/v1/assessments", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET assessments = %d, corpo: %s", rec.Code, rec.Body)
	}
	items := decode(t, rec)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("items = %d, quer 1", len(items))
	}

	rec = a.do(http.MethodGet, "/v1/assessments/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET assessment = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPatch, "/v1/assessments/"+id, map[string]any{"title": "Prova revisada"})
	if rec.Code != http.StatusOK || decode(t, rec)["title"] != "Prova revisada" {
		t.Fatalf("PATCH assessment = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/assessments/"+id+"/publish", nil)
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "published" {
		t.Fatalf("POST publish = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/assessments/generate", map[string]any{
		"theme": "Frações", "subject": "Matemática", "grade": "9º ano", "count": 2,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST generate = %d, corpo: %s", rec.Code, rec.Body)
	}

	plan := a.createPlan()
	rec = a.do(http.MethodPost, "/v1/assessments/from-handoff", map[string]any{
		"source_plan_id": plan["id"], "title": "Prova do plano", "subject": "História", "grade": "9º ano",
		"objectives": []string{"Identificar causas"}, "skills": []string{"EF09HI03"},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST from-handoff = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodDelete, "/v1/assessments/"+id, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE assessment = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/assessments/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET inexistente = %d, quer 404", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/assessments", assessmentPayload(), coordHeaders())
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST coordenador = %d, quer 403", rec.Code)
	}
}

func TestMaterialRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/materials", materialPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST material = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	id := body["id"].(string)

	rec = a.do(http.MethodGet, "/v1/materials", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET materials = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/materials/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET material = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPatch, "/v1/materials/"+id, map[string]any{"title": "Slides revisados"})
	if rec.Code != http.StatusOK || decode(t, rec)["title"] != "Slides revisados" {
		t.Fatalf("PATCH material = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/materials/"+id+"/publish", nil)
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "published" {
		t.Fatalf("POST publish = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/materials/generate", map[string]any{
		"title": "Folha de exercícios", "type": "worksheet", "subject": "Matemática", "grade": "9º ano",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST generate = %d, corpo: %s", rec.Code, rec.Body)
	}

	plan := a.createPlan()
	rec = a.do(http.MethodPost, "/v1/materials/from-handoff", map[string]any{
		"source_plan_id": plan["id"], "title": "Slides do plano", "type": "slides",
		"subject": "História", "grade": "9º ano", "body": "Conteúdo",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST from-handoff = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/materials/"+id+"/export", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET export = %d, corpo: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("export sem Content-Disposition attachment")
	}

	rec = a.do(http.MethodDelete, "/v1/materials/"+id, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE material = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/materials/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET inexistente = %d, quer 404", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/materials", materialPayload(), coordHeaders())
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST coordenador = %d, quer 403", rec.Code)
	}
}

func TestQuestionRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/questions", questionPayload())
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST question = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	id := body["id"].(string)

	rec = a.do(http.MethodGet, "/v1/questions", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET questions = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/questions/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET question = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPatch, "/v1/questions/"+id, map[string]any{"prompt": "Quanto é 3 + 3?"})
	if rec.Code != http.StatusOK || decode(t, rec)["prompt"] != "Quanto é 3 + 3?" {
		t.Fatalf("PATCH question = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/questions/generate", map[string]any{
		"theme": "Frações", "subject": "Matemática", "grade": "9º ano", "count": 2,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST generate = %d, corpo: %s", rec.Code, rec.Body)
	}
	genItems := decode(t, rec)["items"].([]any)
	if len(genItems) != 2 {
		t.Fatalf("generate items = %d, quer 2", len(genItems))
	}

	rec = a.do(http.MethodDelete, "/v1/questions/"+id, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE question = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/questions/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET inexistente = %d, quer 404", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/questions", questionPayload(), coordHeaders())
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST coordenador = %d, quer 403", rec.Code)
	}
}

func TestCorrectionRoutes(t *testing.T) {
	a := newAPI(t)
	asmRec := a.do(http.MethodPost, "/v1/assessments", assessmentPayload())
	if asmRec.Code != http.StatusCreated {
		t.Fatalf("POST assessment = %d, corpo: %s", asmRec.Code, asmRec.Body)
	}
	assessmentID := decode(t, asmRec)["id"].(string)

	classRec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A"})
	if classRec.Code != http.StatusCreated {
		t.Fatalf("POST class = %d, corpo: %s", classRec.Code, classRec.Body)
	}
	classID := decode(t, classRec)["id"].(string)

	studentRec := a.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Maria"})
	if studentRec.Code != http.StatusCreated {
		t.Fatalf("POST student = %d, corpo: %s", studentRec.Code, studentRec.Body)
	}
	studentID := decode(t, studentRec)["students"].([]any)[0].(map[string]any)["id"].(string)

	// Submissão do professor exige a turma na avaliação e o aluno nela (M1).
	rec := a.do(http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": assessmentID, "class_id": classID, "student_id": studentID, "student_name": "Maria",
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST correction com turma fora da avaliação = %d, quer 404", rec.Code)
	}
	if rec := a.do(http.MethodPatch, "/v1/assessments/"+assessmentID, map[string]any{"class_ids": []string{classID}}); rec.Code != http.StatusOK {
		t.Fatalf("PATCH assessment = %d, corpo: %s", rec.Code, rec.Body)
	}
	rec = a.do(http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": assessmentID, "class_id": classID, "student_id": "stu_fora_da_turma", "student_name": "X",
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("POST correction de aluno fora da turma = %d, quer 404", rec.Code)
	}

	rec = a.do(http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": assessmentID, "class_id": classID, "student_id": studentID, "student_name": "Maria",
		"answers": []map[string]any{{"item_index": 0, "text": "Resposta da aluna"}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST correction = %d, corpo: %s", rec.Code, rec.Body)
	}
	id := decode(t, rec)["id"].(string)

	rec = a.do(http.MethodGet, "/v1/corrections?assessment_id="+assessmentID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET corrections = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/corrections/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET correction = %d, corpo: %s", rec.Code, rec.Body)
	}

	// assessmentPayload tem uma discursiva de 1 ponto: 0,85 = nota 8,5.
	rec = a.do(http.MethodPost, "/v1/corrections/"+id+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": 0.85}}, "feedback": "Bom trabalho"})
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "graded" {
		t.Fatalf("POST grade = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/corrections/"+id+"/ai/feedback", nil)
	if rec.Code != http.StatusOK || decode(t, rec)["feedback"] == "" {
		t.Fatalf("POST ai/feedback = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/corrections/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET inexistente = %d, quer 404", rec.Code)
	}

	rec = a.doAs(http.MethodPost, "/v1/corrections", map[string]any{
		"assessment_id": assessmentID, "class_id": classID, "student_id": studentID, "student_name": "Maria",
	}, coordHeaders())
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST coordenador = %d, quer 403", rec.Code)
	}
}

func TestClassRoutesGap(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "9º A", "grade": "9º ano"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST class = %d, corpo: %s", rec.Code, rec.Body)
	}
	body := decode(t, rec)
	id := body["id"].(string)

	rec = a.do(http.MethodGet, "/v1/classes", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET classes = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/classes/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET class = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.doAs(http.MethodPatch, "/v1/classes/"+id, map[string]any{"name": "9º A revisada"}, adminHeaders())
	if rec.Code != http.StatusOK || decode(t, rec)["name"] != "9º A revisada" {
		t.Fatalf("PATCH class = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPost, "/v1/classes/"+id+"/students", map[string]any{"name": "João"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST student = %d, corpo: %s", rec.Code, rec.Body)
	}
	studentID := decode(t, rec)["students"].([]any)[0].(map[string]any)["id"].(string)

	// Encerrar a matrícula (SPEC-025 MT-05): o aluno sai da turma.
	rec = a.doAs(http.MethodPost, "/v1/classes/"+id+"/students/"+studentID+"/end", map[string]any{"reason": "correction"}, adminHeaders())
	if rec.Code != http.StatusOK || decode(t, rec)["end_reason"] != "correction" {
		t.Fatalf("encerrar matrícula = %d, corpo: %s", rec.Code, rec.Body)
	}
	if students := decode(t, a.do(http.MethodGet, "/v1/classes/"+id, nil))["students"].([]any); len(students) != 0 {
		t.Fatalf("students = %d, quer 0", len(students))
	}

	// Turma com matrícula (mesmo encerrada) não é excluída: arquiva-se (TU-05).
	rec = a.doAs(http.MethodDelete, "/v1/classes/"+id, nil, adminHeaders())
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE class com matrícula = %d, quer 409, corpo: %s", rec.Code, rec.Body)
	}
	empty := decode(t, a.do(http.MethodPost, "/v1/classes", map[string]any{"name": "Vazia"}))["id"].(string)
	if rec := a.do(http.MethodDelete, "/v1/classes/"+empty, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("professora excluindo = %d, quer 403", rec.Code)
	}
	if rec := a.doAs(http.MethodDelete, "/v1/classes/"+empty, nil, adminHeaders()); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE turma vazia = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/classes/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET inexistente = %d, quer 404", rec.Code)
	}
}

func TestCalendarGetAndUpdateRoutes(t *testing.T) {
	a := newAPI(t)
	rec := a.do(http.MethodPost, "/v1/calendar/events", map[string]any{
		"title": "Aula", "kind": "aula",
		"starts_at": "2026-05-20T15:00:00Z", "ends_at": "2026-05-20T16:00:00Z",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST evento = %d, corpo: %s", rec.Code, rec.Body)
	}
	id := decode(t, rec)["id"].(string)

	rec = a.do(http.MethodGet, "/v1/calendar/events/"+id, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET evento = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodPatch, "/v1/calendar/events/"+id, map[string]any{"title": "Aula revisada"})
	if rec.Code != http.StatusOK || decode(t, rec)["title"] != "Aula revisada" {
		t.Fatalf("PATCH evento = %d, corpo: %s", rec.Code, rec.Body)
	}

	rec = a.do(http.MethodGet, "/v1/calendar/events/00000000-0000-4000-8000-000000009999", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET inexistente = %d, quer 404", rec.Code)
	}
}
