package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// moduleRoutes é a tabela de donos da SPEC-022 (plano A6 §4): toda rota
// autenticada fora daqui é do núcleo. Mudar o dono de uma rota é mudar o
// plano comercial: o teste obriga a mudança a aparecer aqui.
var moduleRoutes = map[string]string{
	// Engajamento: materiais, quizzes e partida ao vivo (lado do professor).
	"POST /v1/materials":                     "engajamento",
	"GET /v1/materials":                      "engajamento",
	"POST /v1/materials/generate":            "engajamento",
	"POST /v1/materials/from-handoff":        "engajamento",
	"GET /v1/materials/{id}":                 "engajamento",
	"PATCH /v1/materials/{id}":               "engajamento",
	"DELETE /v1/materials/{id}":              "engajamento",
	"POST /v1/materials/{id}/publish":        "engajamento",
	"GET /v1/materials/{id}/export":          "engajamento",
	"POST /v1/quizzes":                       "engajamento",
	"POST /v1/quizzes/generate":              "engajamento",
	"POST /v1/quizzes/{id}/ai-edit":          "engajamento",
	"GET /v1/quizzes":                        "engajamento",
	"GET /v1/quizzes/{id}":                   "engajamento",
	"PATCH /v1/quizzes/{id}":                 "engajamento",
	"DELETE /v1/quizzes/{id}":                "engajamento",
	"POST /v1/quizzes/{id}/restore":          "engajamento",
	"POST /v1/quizzes/{id}/duplicate":        "engajamento",
	"GET /v1/quizzes/{id}/export.pdf":        "engajamento",
	"POST /v1/quizzes/{id}/import-questions": "engajamento",
	"POST /v1/quiz-images":                   "engajamento",
	"GET /v1/quiz-images/{id}":               "engajamento",
	"POST /v1/quizzes/{id}/sessions":         "engajamento",
	"GET /v1/quizzes/{id}/sessions":          "engajamento",
	"GET /v1/live/sessions/{id}/host":        "engajamento",
	"POST /v1/live/sessions/{id}/commands":   "engajamento",
	"GET /v1/live/sessions/{id}/report":      "engajamento",
	"GET /v1/live/sessions/{id}/report.csv":  "engajamento",
	// Diagnóstico e intervenções (MD-03, decisão de 09/12/2026).
	"GET /v1/diagnosis":                                       "engajamento",
	"GET /v1/diagnosis/attention":                             "engajamento",
	"POST /v1/diagnosis/recovery":                             "engajamento",
	"GET /v1/interventions":                                   "engajamento",
	"POST /v1/interventions":                                  "engajamento",
	"GET /v1/interventions/{id}":                              "engajamento",
	"PATCH /v1/interventions/{id}":                            "engajamento",
	"POST /v1/interventions/{id}/activities":                  "engajamento",
	"DELETE /v1/interventions/{id}/activities/{assessmentId}": "engajamento",
	// Família: configuração da escola e portal do responsável.
	"GET /v1/school/guardians":                    "familia",
	"POST /v1/school/guardians/links":             "familia",
	"POST /v1/school/guardians/links/{id}/revoke": "familia",
	"POST /v1/school/guardians/links/{id}/invite": "familia",
	"GET /v1/guardian/portal":                     "familia",
	"GET /v1/guardian/students/{id}/activities":   "familia",
	"GET /v1/guardian/students/{id}/grades":       "familia",
	"GET /v1/guardian/students/{id}/report-card":  "familia+vida_escolar",
	// Vida escolar: frequência e boletim.
	"PUT /v1/classes/{id}/attendance":        "vida_escolar",
	"GET /v1/classes/{id}/attendance":        "vida_escolar",
	"GET /v1/classes/{id}/gradebook":         "vida_escolar",
	"POST /v1/classes/{id}/gradebook/close":  "vida_escolar",
	"POST /v1/classes/{id}/gradebook/reopen": "vida_escolar",
	"GET /v1/aluno/boletim":                  "vida_escolar",
	// Fluência.
	// Letramento por professor: acesso próprio e escolha pela escola.
	"GET /v1/fluency/access":   "fluencia",
	"GET /v1/fluency/teachers": "fluencia",
	"PUT /v1/fluency/teachers": "fluencia",
	// Letramento · Produção Textual (SPEC-023).
	"GET /v1/literacy/rubrics":                                          "fluencia",
	"POST /v1/literacy/rubrics":                                         "fluencia",
	"GET /v1/literacy/rubrics/{id}":                                     "fluencia",
	"POST /v1/literacy/rubrics/{id}/versions":                           "fluencia",
	"POST /v1/literacy/rubrics/{id}/duplicate":                          "fluencia",
	"GET /v1/literacy/writing/prompts":                                  "fluencia",
	"POST /v1/literacy/writing/prompts":                                 "fluencia",
	"POST /v1/literacy/writing/prompts/generate":                        "fluencia",
	"GET /v1/literacy/writing/prompts/{id}":                             "fluencia",
	"PUT /v1/literacy/writing/prompts/{id}":                             "fluencia",
	"POST /v1/literacy/writing/prompts/{id}/approve":                    "fluencia",
	"POST /v1/literacy/writing/prompts/{id}/copy":                       "fluencia",
	"POST /v1/literacy/writing/prompts/{id}/archive":                    "fluencia",
	"POST /v1/literacy/activities":                                      "fluencia",
	"GET /v1/literacy/activities":                                       "fluencia",
	"GET /v1/literacy/activities/{id}":                                  "fluencia",
	"POST /v1/literacy/activities/{id}/publish":                         "fluencia",
	"POST /v1/literacy/activities/{id}/close":                           "fluencia",
	"POST /v1/literacy/writing/submissions":                             "fluencia",
	"GET /v1/literacy/writing/submissions":                              "fluencia",
	"GET /v1/literacy/writing/submissions/{id}":                         "fluencia",
	"PUT /v1/literacy/writing/submissions/{id}/draft":                   "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/submit":                 "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/rewrite":                "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/retry":                  "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/leave":                  "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/presence":               "fluencia",
	"POST /v1/literacy/writing/submissions/correct":                     "fluencia",
	"GET /v1/literacy/writing/submissions/{id}/manual":                  "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/manual":                 "fluencia",
	"GET /v1/literacy/writing/submissions/waiting":                      "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/upload":                 "fluencia",
	"POST /v1/literacy/writing/submissions/{id}/validate-transcription": "fluencia",
	"GET /v1/literacy/writing/submissions/{id}/files/{n}":               "fluencia",
	"POST /v1/literacy/activities/{id}/students/{student}/submission":   "fluencia",
	"GET /v1/literacy/enem/topics":                                      "fluencia",
	"POST /v1/literacy/enem/topics":                                     "fluencia",
	"POST /v1/literacy/enem/topics/generate":                            "fluencia",
	"GET /v1/literacy/enem/topics/{id}":                                 "fluencia",
	"POST /v1/literacy/enem/topics/{id}/use":                            "fluencia",
	"GET /v1/literacy/enem/students/{id}/progress":                      "fluencia",
	"GET /v1/literacy/enem/track":                                       "fluencia",
	"GET /v1/literacy/enem/classes/{id}/progress":                       "fluencia",
	"GET /v1/literacy/reading/texts":                                    "fluencia",
	"POST /v1/literacy/reading/texts":                                   "fluencia",
	"POST /v1/literacy/reading/activities":                              "fluencia",
	"GET /v1/literacy/reading/activities":                               "fluencia",
	"GET /v1/literacy/reading/activities/{id}":                          "fluencia",
	"GET /v1/literacy/reading/activities/{id}/attempts":                 "fluencia",
	"POST /v1/literacy/reading/attempts":                                "fluencia",
	"GET /v1/literacy/reading/attempts/{id}":                            "fluencia",
	"POST /v1/literacy/reading/attempts/{id}/audio":                     "fluencia",
	"POST /v1/literacy/reading/attempts/{id}/answers":                   "fluencia",
	"POST /v1/literacy/reading/attempts/{id}/submit":                    "fluencia",
	"POST /v1/literacy/reading/attempts/{id}/adjust":                    "fluencia",
	"POST /v1/literacy/reading/attempts/{id}/profile":                   "fluencia",
	"POST /v1/literacy/reading/attempts/{id}/publish":                   "fluencia",
	"GET /v1/literacy/reading/attempts/{id}/audio/{part}":               "fluencia",
	"GET /v1/literacy/students/{id}/progress":                           "fluencia",
	"GET /v1/literacy/classes/{id}/progress":                            "fluencia",
	"GET /v1/literacy/classes/{id}/interventions":                       "fluencia",
	"GET /v1/literacy/overview":                                         "fluencia",
	"GET /v1/literacy/management":                                       "fluencia",
	"GET /v1/literacy/interventions":                                    "fluencia",
	"POST /v1/literacy/interventions":                                   "fluencia",
	"GET /v1/literacy/interventions/{id}":                               "fluencia",
	"PATCH /v1/literacy/interventions/{id}":                             "fluencia",
	"POST /v1/literacy/interventions/{id}/conclude":                     "fluencia",
	"GET /v1/literacy/reading/students/{id}/history":                    "fluencia",
	"GET /v1/literacy/assessments/pending":                              "fluencia",
	"POST /v1/literacy/assessments/publish":                             "fluencia",
	"GET /v1/literacy/assessments/{id}":                                 "fluencia",
	"POST /v1/literacy/assessments/{id}/review":                         "fluencia",
	"POST /v1/literacy/assessments/{id}/publish":                        "fluencia",
	"POST /v1/literacy/assessments/{id}/revise":                         "fluencia",
}

// SPEC-022 MD-12, teste 1: nenhuma rota autenticada é registrada sem dono. O
// ServeMux não lista as rotas, então o teste lê os fontes do pacote.
func TestNoAuthedRouteWithoutOwner(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	direct := regexp.MustCompile(`\bauthed\.Handle(Func)?\(`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if direct.MatchString(line) {
				t.Errorf("%s:%d registra rota autenticada sem dono; use s.route(authed, ...): %s", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// SPEC-022 MD-12, teste 2: os donos registrados batem com a tabela, nos dois
// sentidos. MD-17 (teste 3): dados do titular nunca dependem de módulo.
func TestRouteOwnersMatchTable(t *testing.T) {
	a := newAPI(t)
	got := a.srv.RouteOwners()
	if len(got) < 150 {
		t.Fatalf("só %d rotas registradas: Handler() não rodou?", len(got))
	}
	for pattern, want := range moduleRoutes {
		owner, ok := got[pattern]
		if !ok {
			t.Errorf("rota da tabela não existe mais: %s", pattern)
			continue
		}
		if owner != want {
			t.Errorf("%s: dono %s, tabela diz %s", pattern, owner, want)
		}
	}
	for pattern, owner := range got {
		if _, inTable := moduleRoutes[pattern]; !inTable && owner != "core" {
			t.Errorf("%s: dono %s fora da tabela", pattern, owner)
		}
		if strings.Contains(pattern, " /v1/privacy/") && owner != "core" {
			t.Errorf("%s: dados do titular dependem do módulo %s (MD-17)", pattern, owner)
		}
	}
}

// ------------------------------------------------------------ comportamento --

type gatedAPI struct {
	*api
	repo  *memrepo.Repo
	clock *sys.FixedClock
	gate  *httpapi.SchoolGate
}

// newGatedAPI liga o SchoolGate com a escola sch_a (a da professora Ana).
// mods nil grava a escola como anterior à SPEC-022.
func newGatedAPI(t *testing.T, mods []school.Module) *gatedAPI {
	t.Helper()
	g := &gatedAPI{}
	g.api = newAPIWithDeps(t, nil, func(repo *memrepo.Repo, clock *sys.FixedClock, deps *httpapi.Deps) {
		sc := &school.School{ID: "sch_a", Name: "Escola A", Status: school.StatusActive, Modules: mods, CreatedAt: clock.Now(), UpdatedAt: clock.Now()}
		if err := repo.InsertSchool(context.Background(), sc); err != nil {
			t.Fatal(err)
		}
		g.repo, g.clock = repo, clock
		g.gate = httpapi.NewSchoolGate(repo, clock)
		deps.SchoolGate = g.gate
	})
	return g
}

func (g *gatedAPI) setModules(mods []school.Module) {
	g.t.Helper()
	sc, err := g.repo.FindSchool(context.Background(), "sch_a")
	if err != nil {
		g.t.Fatal(err)
	}
	sc.Modules = mods
	if err := g.repo.UpdateSchool(context.Background(), sc); err != nil {
		g.t.Fatal(err)
	}
}

func errCode(t *testing.T, body map[string]any) (code, module string) {
	t.Helper()
	e, _ := body["error"].(map[string]any)
	code, _ = e["code"].(string)
	module, _ = e["module"].(string)
	return code, module
}

var guardianHeaders = map[string]string{
	httpapi.HeaderUser: "usr_resp", httpapi.HeaderName: "Resp.", httpapi.HeaderRole: "responsavel", httpapi.HeaderTenant: "sch_a",
}

var schoolAdminHeaders = map[string]string{
	httpapi.HeaderUser: "usr_dir", httpapi.HeaderName: "Dir. Davi", httpapi.HeaderRole: "administrador", httpapi.HeaderTenant: "sch_a",
}

// probe é uma rota de cada módulo, pedida por quem consegue chegar a ela.
var probes = []struct {
	module  school.Module
	method  string
	path    string
	headers map[string]string
}{
	{school.ModuleEngajamento, http.MethodGet, "/v1/materials", nil},
	{school.ModuleEngajamento, http.MethodGet, "/v1/quizzes", nil},
	{school.ModuleEngajamento, http.MethodGet, "/v1/diagnosis", nil},
	{school.ModuleEngajamento, http.MethodGet, "/v1/interventions", nil},
	{school.ModuleFamilia, http.MethodGet, "/v1/school/guardians", schoolAdminHeaders},
	{school.ModuleFamilia, http.MethodGet, "/v1/guardian/portal", guardianHeaders},
	{school.ModuleVidaEscolar, http.MethodGet, "/v1/classes/cls_9a/attendance", nil},
	{school.ModuleVidaEscolar, http.MethodGet, "/v1/classes/cls_9a/gradebook", nil},
	{school.ModuleFluencia, http.MethodGet, "/v1/fluency/access", nil},
}

func (g *gatedAPI) call(method, path string, headers map[string]string) (int, string, string) {
	rec := g.do(method, path, nil)
	if headers != nil {
		rec = g.doAs(method, path, nil, headers)
	}
	code, module := errCode(g.t, decodeLoose(rec.Body.Bytes()))
	return rec.Code, code, module
}

// SPEC-022 MD-10, MD-11: cada módulo desligado devolve 403 module_disabled
// com o nome do módulo; ligado, a rota responde como antes.
func TestModuleRoutesBlockedPerModule(t *testing.T) {
	for _, p := range probes {
		t.Run(string(p.module)+p.path, func(t *testing.T) {
			others := []school.Module{}
			for _, m := range school.AllModules() {
				if m != p.module {
					others = append(others, m)
				}
			}
			g := newGatedAPI(t, others)
			status, code, module := g.call(p.method, p.path, p.headers)
			if status != http.StatusForbidden || code != "module_disabled" || module != string(p.module) {
				t.Fatalf("desligado: %d %s %s, quer 403 module_disabled %s", status, code, module, p.module)
			}

			g.setModules(school.AllModules())
			g.gate.Invalidate("sch_a")
			if _, code, _ := g.call(p.method, p.path, p.headers); code == "module_disabled" {
				t.Fatalf("ligado e ainda bloqueado")
			}
		})
	}
}

// MD-02 na prática: escola anterior (sem lista) tem tudo; Essencial não tem
// nenhum módulo, mas o núcleo segue respondendo.
func TestLegacyAndEssencialSchools(t *testing.T) {
	legacy := newGatedAPI(t, nil)
	for _, p := range probes {
		if _, code, _ := legacy.call(p.method, p.path, p.headers); code == "module_disabled" {
			t.Errorf("escola anterior bloqueada em %s", p.path)
		}
	}
	ess := newGatedAPI(t, []school.Module{})
	for _, p := range probes {
		if status, code, _ := ess.call(p.method, p.path, p.headers); status != http.StatusForbidden || code != "module_disabled" {
			t.Errorf("Essencial em %s = %d %s", p.path, status, code)
		}
	}
	for _, path := range []string{"/v1/lesson-plans", "/v1/questions", "/v1/assessments", "/v1/home", "/v1/auth/me", "/v1/privacy/catalog"} {
		headers := map[string]string(nil)
		if strings.HasPrefix(path, "/v1/privacy/") {
			headers = schoolAdminHeaders
		}
		if status, code, _ := ess.call(http.MethodGet, path, headers); code == "module_disabled" || status >= 500 {
			t.Errorf("núcleo %s no Essencial = %d %s", path, status, code)
		}
	}
}

// MD-15: o boletim no portal exige família e vida escolar.
func TestGuardianReportCardNeedsBothModules(t *testing.T) {
	g := newGatedAPI(t, []school.Module{school.ModuleFamilia})
	status, code, module := g.call(http.MethodGet, "/v1/guardian/students/stu_1/report-card", guardianHeaders)
	if status != http.StatusForbidden || code != "module_disabled" || module != "vida_escolar" {
		t.Fatalf("só família = %d %s %s", status, code, module)
	}
	if _, code, _ := g.call(http.MethodGet, "/v1/guardian/portal", guardianHeaders); code == "module_disabled" {
		t.Fatal("portal bloqueado com família ligada")
	}
}

// MD-16: escola suspensa recebe 403 em toda rota, não só no login.
func TestSuspendedSchoolBlockedOnEveryRequest(t *testing.T) {
	g := newGatedAPI(t, nil)
	if status, _, _ := g.call(http.MethodGet, "/v1/lesson-plans", nil); status != http.StatusOK {
		t.Fatalf("ativa = %d", status)
	}
	sc, _ := g.repo.FindSchool(context.Background(), "sch_a")
	_ = sc.SetStatus(school.StatusSuspended, g.clock.Now())
	_ = g.repo.UpdateSchool(context.Background(), sc)
	g.gate.Invalidate("sch_a")
	for _, path := range []string{"/v1/lesson-plans", "/v1/auth/me", "/v1/materials"} {
		if status, code, _ := g.call(http.MethodGet, path, nil); status != http.StatusForbidden || code != "school_suspended" {
			t.Errorf("suspensa %s = %d %s", path, status, code)
		}
	}
	// Token de escola que não existe: mesma resposta.
	other := map[string]string{httpapi.HeaderUser: "usr_x", httpapi.HeaderName: "X", httpapi.HeaderRole: "professor", httpapi.HeaderTenant: "sch_sumiu"}
	if status, code, _ := g.call(http.MethodGet, "/v1/lesson-plans", other); status != http.StatusForbidden || code != "school_suspended" {
		t.Errorf("escola inexistente = %d %s", status, code)
	}
}

// MD-10: sem invalidar, a mudança espera o cache vencer; Invalidate vale na
// requisição seguinte.
func TestSchoolGateCache(t *testing.T) {
	g := newGatedAPI(t, school.AllModules())
	if _, code, _ := g.call(http.MethodGet, "/v1/materials", nil); code == "module_disabled" {
		t.Fatal("bloqueado com tudo ligado")
	}
	g.setModules([]school.Module{})
	if _, code, _ := g.call(http.MethodGet, "/v1/materials", nil); code == "module_disabled" {
		t.Fatal("o cache não segurou a leitura anterior")
	}
	g.clock.Advance(httpapi.SchoolGateTTL + time.Second)
	if _, code, _ := g.call(http.MethodGet, "/v1/materials", nil); code != "module_disabled" {
		t.Fatal("cache vencido ainda liberou")
	}
	g.setModules(school.AllModules())
	g.gate.Invalidate("sch_a")
	if _, code, _ := g.call(http.MethodGet, "/v1/materials", nil); code == "module_disabled" {
		t.Fatal("Invalidate não valeu na requisição seguinte")
	}
}

// decodeLoose lê o corpo JSON; corpo que não é objeto volta vazio.
func decodeLoose(b []byte) map[string]any {
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}
