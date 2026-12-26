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

// moduleRoutes é a tabela de donos (SPEC-022, DIDAX-COM-004): toda rota
// autenticada fora daqui é da base, que vale para qualquer escola. Mudar o
// dono de uma rota é mudar o que cada plano vende: o teste obriga a mudança
// a aparecer aqui. "a|b" libera com qualquer um dos recursos.
var moduleRoutes = map[string]string{
	// planejamento
	"DELETE /v1/lesson-plans/{id}":                         "planejamento",
	"DELETE /v1/lesson-plans/{id}/favorite":                "planejamento",
	"DELETE /v1/lesson-plans/{id}/lessons/{lessonId}":      "planejamento",
	"DELETE /v1/lesson-plans/{id}/purge":                   "planejamento",
	"DELETE /v1/lesson-plans/{id}/shares/{shareId}":        "planejamento",
	"GET /v1/lesson-plans":                                 "planejamento",
	"GET /v1/lesson-plans/onboarding":                      "planejamento",
	"GET /v1/lesson-plans/{id}":                            "planejamento",
	"GET /v1/lesson-plans/{id}/adaptations":                "planejamento",
	"GET /v1/lesson-plans/{id}/export":                     "planejamento",
	"GET /v1/lesson-plans/{id}/lessons":                    "planejamento",
	"GET /v1/lesson-plans/{id}/versions":                   "planejamento",
	"GET /v1/lesson-plans/{id}/versions/diff":              "planejamento",
	"GET /v1/lesson-plans/{id}/versions/{number}":          "planejamento",
	"PATCH /v1/lesson-plans/{id}":                          "planejamento",
	"POST /v1/lesson-plans/clarify":                        "planejamento",
	"POST /v1/lesson-plans/generate":                       "planejamento",
	"POST /v1/lesson-plans/trash/empty":                    "planejamento",
	"POST /v1/lesson-plans/{id}/adaptations":               "planejamento",
	"POST /v1/lesson-plans/{id}/ai/{action}":               "planejamento",
	"POST /v1/lesson-plans/{id}/approve":                   "planejamento",
	"POST /v1/lesson-plans/{id}/archive":                   "planejamento",
	"POST /v1/lesson-plans/{id}/complete":                  "planejamento",
	"POST /v1/lesson-plans/{id}/duplicate":                 "planejamento",
	"POST /v1/lesson-plans/{id}/lessons":                   "planejamento",
	"POST /v1/lesson-plans/{id}/publish":                   "planejamento",
	"POST /v1/lesson-plans/{id}/restore":                   "planejamento",
	"POST /v1/lesson-plans/{id}/return":                    "planejamento",
	"POST /v1/lesson-plans/{id}/sequence":                  "planejamento",
	"POST /v1/lesson-plans/{id}/shares":                    "planejamento",
	"POST /v1/lesson-plans/{id}/submit-review":             "planejamento",
	"POST /v1/lesson-plans/{id}/unarchive":                 "planejamento",
	"POST /v1/lesson-plans/{id}/versions/{number}/restore": "planejamento",
	"PUT /v1/lesson-plans/{id}/favorite":                   "planejamento",
	"PUT /v1/lesson-plans/{id}/lessons/{lessonId}/record":  "planejamento",
	// avaliacoes
	"DELETE /v1/assessments/{id}":       "avaliacoes",
	"DELETE /v1/questions/{id}":         "avaliacoes",
	"GET /v1/assessments":               "avaliacoes",
	"GET /v1/assessments/{id}":          "avaliacoes",
	"GET /v1/assessments/{id}/export":   "avaliacoes",
	"GET /v1/questions":                 "avaliacoes",
	"GET /v1/questions/{id}":            "avaliacoes",
	"PATCH /v1/assessments/{id}":        "avaliacoes",
	"PATCH /v1/questions/{id}":          "avaliacoes",
	"POST /v1/assessments":              "avaliacoes",
	"POST /v1/assessments/from-handoff": "avaliacoes",
	"POST /v1/assessments/generate":     "avaliacoes",
	"POST /v1/assessments/{id}/publish": "avaliacoes",
	"POST /v1/questions":                "avaliacoes",
	"POST /v1/questions/generate":       "avaliacoes",
	// correcao
	"DELETE /v1/scan-pages/{id}":                 "correcao",
	"GET /v1/assessments/{id}/answer-sheets.pdf": "correcao",
	"GET /v1/assessments/{id}/correction":        "correcao",
	"GET /v1/assessments/{id}/open-answers":      "correcao",
	"GET /v1/assessments/{id}/scan-batches":      "correcao",
	"GET /v1/assessments/{id}/skill-results":     "correcao",
	"GET /v1/corrections":                        "correcao",
	"GET /v1/corrections/{id}":                   "correcao",
	"GET /v1/corrections/{id}/attachments/{idx}": "correcao",
	"GET /v1/corrections/{id}/exam":              "correcao",
	"GET /v1/scan-batches/{id}":                  "correcao",
	"GET /v1/scan-pages/{id}/image":              "correcao",
	"POST /v1/assessments/{id}/open-grades":      "correcao",
	"POST /v1/assessments/{id}/open-grades/ai":   "correcao",
	"POST /v1/assessments/{id}/scan-batches":     "correcao",
	"POST /v1/corrections":                       "correcao",
	"POST /v1/corrections/{id}/ai/feedback":      "correcao",
	"POST /v1/corrections/{id}/auto-grade":       "correcao",
	"POST /v1/corrections/{id}/grade":            "correcao",
	"POST /v1/scan-batches/{id}/files":           "correcao",
	"POST /v1/scan-pages/{id}/reprocess":         "correcao",
	"POST /v1/scan-pages/{id}/review":            "correcao",
	// paineis
	"GET /v1/analytics":                    "paineis",
	"GET /v1/analytics/management":         "paineis",
	"GET /v1/analytics/management/pdf":     "paineis",
	"GET /v1/analytics/reports/{kind}":     "paineis",
	"GET /v1/analytics/reports/{kind}/pdf": "paineis",
	"GET /v1/reports/bncc-coverage":        "paineis",
	"GET /v1/reports/summary":              "paineis",
	// planejamento|avaliacoes
	"GET /v1/ai/threads/current/messages":  "planejamento|avaliacoes",
	"POST /v1/ai/threads/current/messages": "planejamento|avaliacoes",
	// diagnostico
	"GET /v1/diagnosis":           "diagnostico",
	"GET /v1/diagnosis/attention": "diagnostico",
	// intervencoes
	"DELETE /v1/interventions/{id}/activities/{assessmentId}": "intervencoes",
	"GET /v1/interventions":                                   "intervencoes",
	"GET /v1/interventions/{id}":                              "intervencoes",
	"PATCH /v1/interventions/{id}":                            "intervencoes",
	"POST /v1/diagnosis/recovery":                             "intervencoes",
	"POST /v1/interventions":                                  "intervencoes",
	"POST /v1/interventions/{id}/activities":                  "intervencoes",
	// materiais
	"DELETE /v1/materials/{id}":       "materiais",
	"GET /v1/materials":               "materiais",
	"GET /v1/materials/{id}":          "materiais",
	"GET /v1/materials/{id}/export":   "materiais",
	"PATCH /v1/materials/{id}":        "materiais",
	"POST /v1/materials":              "materiais",
	"POST /v1/materials/from-handoff": "materiais",
	"POST /v1/materials/generate":     "materiais",
	"POST /v1/materials/{id}/publish": "materiais",
	// quiz_ao_vivo
	"DELETE /v1/quizzes/{id}":                "quiz_ao_vivo",
	"GET /v1/live/sessions/{id}/host":        "quiz_ao_vivo",
	"GET /v1/live/sessions/{id}/report":      "quiz_ao_vivo",
	"GET /v1/live/sessions/{id}/report.csv":  "quiz_ao_vivo",
	"GET /v1/quiz-images/{id}":               "quiz_ao_vivo",
	"GET /v1/quizzes":                        "quiz_ao_vivo",
	"GET /v1/quizzes/{id}":                   "quiz_ao_vivo",
	"GET /v1/quizzes/{id}/export.pdf":        "quiz_ao_vivo",
	"GET /v1/quizzes/{id}/sessions":          "quiz_ao_vivo",
	"PATCH /v1/quizzes/{id}":                 "quiz_ao_vivo",
	"POST /v1/live/sessions/{id}/commands":   "quiz_ao_vivo",
	"POST /v1/quiz-images":                   "quiz_ao_vivo",
	"POST /v1/quizzes":                       "quiz_ao_vivo",
	"POST /v1/quizzes/generate":              "quiz_ao_vivo",
	"POST /v1/quizzes/{id}/ai-edit":          "quiz_ao_vivo",
	"POST /v1/quizzes/{id}/duplicate":        "quiz_ao_vivo",
	"POST /v1/quizzes/{id}/import-questions": "quiz_ao_vivo",
	"POST /v1/quizzes/{id}/restore":          "quiz_ao_vivo",
	"POST /v1/quizzes/{id}/sessions":         "quiz_ao_vivo",
	// familia_boletim
	"GET /v1/aluno/boletim":                       "familia_boletim",
	"GET /v1/classes/{id}/attendance":             "familia_boletim",
	"GET /v1/classes/{id}/gradebook":              "familia_boletim",
	"GET /v1/guardian/portal":                     "familia_boletim",
	"GET /v1/guardian/students/{id}/activities":   "familia_boletim",
	"GET /v1/guardian/students/{id}/grades":       "familia_boletim",
	"GET /v1/guardian/students/{id}/report-card":  "familia_boletim",
	"GET /v1/school/guardians":                    "familia_boletim",
	"POST /v1/classes/{id}/gradebook/close":       "familia_boletim",
	"POST /v1/classes/{id}/gradebook/reopen":      "familia_boletim",
	"POST /v1/school/guardians/links":             "familia_boletim",
	"POST /v1/school/guardians/links/{id}/invite": "familia_boletim",
	"POST /v1/school/guardians/links/{id}/revoke": "familia_boletim",
	"PUT /v1/classes/{id}/attendance":             "familia_boletim",
	// producao_textual|redacao_enem|fluencia_leitora
	"GET /v1/fluency/access":                                          "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/fluency/teachers":                                        "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/activities":                                     "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/activities/{id}":                                "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/classes/{id}/interventions":                     "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/classes/{id}/progress":                          "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/interventions":                                  "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/interventions/{id}":                             "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/management":                                     "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/overview":                                       "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/rubrics":                                        "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/rubrics/{id}":                                   "producao_textual|redacao_enem|fluencia_leitora",
	"GET /v1/literacy/students/{id}/progress":                         "producao_textual|redacao_enem|fluencia_leitora",
	"PATCH /v1/literacy/interventions/{id}":                           "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/activities":                                    "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/activities/{id}/close":                         "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/activities/{id}/publish":                       "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/activities/{id}/students/{student}/submission": "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/interventions":                                 "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/interventions/{id}/conclude":                   "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/rubrics":                                       "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/rubrics/{id}/duplicate":                        "producao_textual|redacao_enem|fluencia_leitora",
	"POST /v1/literacy/rubrics/{id}/versions":                         "producao_textual|redacao_enem|fluencia_leitora",
	"PUT /v1/fluency/teachers":                                        "producao_textual|redacao_enem|fluencia_leitora",
	// producao_textual|redacao_enem
	"GET /v1/literacy/assessments/pending":                              "producao_textual|redacao_enem",
	"GET /v1/literacy/assessments/{id}":                                 "producao_textual|redacao_enem",
	"GET /v1/literacy/packs":                                            "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/prompts":                                  "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/prompts/{id}":                             "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/submissions":                              "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/submissions/waiting":                      "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/submissions/{id}":                         "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/submissions/{id}/files/{n}":               "producao_textual|redacao_enem",
	"GET /v1/literacy/writing/submissions/{id}/manual":                  "producao_textual|redacao_enem",
	"POST /v1/literacy/assessments/publish":                             "producao_textual|redacao_enem",
	"POST /v1/literacy/assessments/{id}/publish":                        "producao_textual|redacao_enem",
	"POST /v1/literacy/assessments/{id}/review":                         "producao_textual|redacao_enem",
	"POST /v1/literacy/assessments/{id}/revise":                         "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/prompts":                                 "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/prompts/generate":                        "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/prompts/{id}/approve":                    "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/prompts/{id}/archive":                    "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/prompts/{id}/copy":                       "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions":                             "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/correct":                     "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/leave":                  "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/manual":                 "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/presence":               "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/retry":                  "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/rewrite":                "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/submit":                 "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/upload":                 "producao_textual|redacao_enem",
	"POST /v1/literacy/writing/submissions/{id}/validate-transcription": "producao_textual|redacao_enem",
	"PUT /v1/literacy/writing/prompts/{id}":                             "producao_textual|redacao_enem",
	"PUT /v1/literacy/writing/submissions/{id}/draft":                   "producao_textual|redacao_enem",
	// redacao_enem
	"GET /v1/literacy/enem/classes/{id}/progress":  "redacao_enem",
	"GET /v1/literacy/enem/students/{id}/progress": "redacao_enem",
	"GET /v1/literacy/enem/topics":                 "redacao_enem",
	"GET /v1/literacy/enem/topics/{id}":            "redacao_enem",
	"GET /v1/literacy/enem/track":                  "redacao_enem",
	"POST /v1/literacy/enem/topics":                "redacao_enem",
	"POST /v1/literacy/enem/topics/generate":       "redacao_enem",
	"POST /v1/literacy/enem/topics/{id}/use":       "redacao_enem",
	// fluencia_leitora
	"GET /v1/literacy/reading/activities":                      "fluencia_leitora",
	"GET /v1/literacy/reading/activities/{id}":                 "fluencia_leitora",
	"GET /v1/literacy/reading/activities/{id}/attempts":        "fluencia_leitora",
	"GET /v1/literacy/reading/attempts/{id}":                   "fluencia_leitora",
	"GET /v1/literacy/reading/attempts/{id}/audio/{part}":      "fluencia_leitora",
	"GET /v1/literacy/reading/students/{id}/history":           "fluencia_leitora",
	"GET /v1/literacy/reading/texts":                           "fluencia_leitora",
	"POST /v1/literacy/reading/activities":                     "fluencia_leitora",
	"POST /v1/literacy/reading/attempts":                       "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/adjust":           "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/answers":          "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/audio":            "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/profile":          "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/diagnosis":        "fluencia_leitora",
	"PUT /v1/literacy/reading/attempts/{id}/diagnosis":         "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/publish":          "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/words":            "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/prosody":          "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/reject":           "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/reopen":           "fluencia_leitora",
	"GET /v1/literacy/reading/queue":                           "fluencia_leitora",
	"GET /v1/literacy/reading/report":                          "fluencia_leitora",
	"GET /v1/literacy/reading/report/export":                   "fluencia_leitora",
	"GET /v1/literacy/reading/sample":                          "fluencia_leitora",
	"POST /v1/literacy/reading/sample/draws":                   "fluencia_leitora",
	"GET /v1/literacy/reading/sample/draws/{number}":           "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/check":            "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/reanalyze":        "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/rerecord":         "fluencia_leitora",
	"GET /v1/literacy/reading/attempts/{id}/versions/{number}": "fluencia_leitora",
	"POST /v1/literacy/reading/attempts/{id}/submit":           "fluencia_leitora",
	"POST /v1/literacy/reading/texts":                          "fluencia_leitora",
	"PUT /v1/literacy/reading/texts/{id}":                      "fluencia_leitora",
	"POST /v1/literacy/reading/texts/{id}/archive":             "fluencia_leitora",
	"POST /v1/literacy/reading/texts/{id}/restore":             "fluencia_leitora",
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
		if _, inTable := moduleRoutes[pattern]; !inTable && owner != "base" {
			t.Errorf("%s: dono %s fora da tabela", pattern, owner)
		}
		if strings.Contains(pattern, " /v1/privacy/") && owner != "base" {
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

// probe é uma rota de cada recurso, pedida por quem consegue chegar a ela.
var probes = []struct {
	module  school.Module
	method  string
	path    string
	headers map[string]string
}{
	{school.ModulePlanejamento, http.MethodGet, "/v1/lesson-plans", nil},
	{school.ModuleAvaliacoes, http.MethodGet, "/v1/questions", nil},
	{school.ModuleCorrecao, http.MethodGet, "/v1/corrections", nil},
	{school.ModulePaineis, http.MethodGet, "/v1/analytics", nil},
	{school.ModuleMateriais, http.MethodGet, "/v1/materials", nil},
	{school.ModuleQuizAoVivo, http.MethodGet, "/v1/quizzes", nil},
	{school.ModuleDiagnostico, http.MethodGet, "/v1/diagnosis", nil},
	{school.ModuleIntervencoes, http.MethodGet, "/v1/interventions", nil},
	{school.ModuleFamiliaBoletim, http.MethodGet, "/v1/school/guardians", schoolAdminHeaders},
	{school.ModuleFamiliaBoletim, http.MethodGet, "/v1/guardian/portal", guardianHeaders},
	{school.ModuleFamiliaBoletim, http.MethodGet, "/v1/classes/cls_9a/attendance", nil},
	{school.ModuleFamiliaBoletim, http.MethodGet, "/v1/classes/cls_9a/gradebook", nil},
	{school.ModuleRedacaoEnem, http.MethodGet, "/v1/literacy/enem/topics", nil},
	{school.ModuleFluenciaLeitora, http.MethodGet, "/v1/literacy/reading/texts", nil},
}

func (g *gatedAPI) call(method, path string, headers map[string]string) (int, string, string) {
	rec := g.do(method, path, nil)
	if headers != nil {
		rec = g.doAs(method, path, nil, headers)
	}
	code, module := errCode(g.t, decodeLoose(rec.Body.Bytes()))
	return rec.Code, code, module
}

// SPEC-022 MD-10, MD-11: cada recurso desligado devolve 403 module_disabled
// com o nome do recurso; ligado, a rota responde como antes.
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

// MD-02 na prática: escola anterior (sem lista) tem tudo; a escola só com
// Redação ENEM (plano avulso, DIDAX-COM-004 R-02) não tem nenhum recurso das
// sondas, mas a base segue respondendo.
func TestLegacyAndAvulsoSchools(t *testing.T) {
	legacy := newGatedAPI(t, nil)
	for _, p := range probes {
		if _, code, _ := legacy.call(p.method, p.path, p.headers); code == "module_disabled" {
			t.Errorf("escola anterior bloqueada em %s", p.path)
		}
	}
	ess := newGatedAPI(t, []school.Module{school.ModuleRedacaoEnem})
	for _, p := range probes {
		if p.module == school.ModuleRedacaoEnem {
			continue
		}
		if status, code, _ := ess.call(p.method, p.path, p.headers); status != http.StatusForbidden || code != "module_disabled" {
			t.Errorf("avulso em %s = %d %s", p.path, status, code)
		}
	}
	for _, path := range []string{"/v1/home", "/v1/auth/me", "/v1/classes", "/v1/privacy/catalog"} {
		headers := map[string]string(nil)
		if strings.HasPrefix(path, "/v1/privacy/") {
			headers = schoolAdminHeaders
		}
		if status, code, _ := ess.call(http.MethodGet, path, headers); code == "module_disabled" || status >= 500 {
			t.Errorf("base %s no avulso = %d %s", path, status, code)
		}
	}
	// O comum do Letramento e a trilha ENEM passam pelo portão (o serviço
	// não está ligado neste teste: o que importa é não ser module_disabled).
	for _, path := range []string{"/v1/literacy/enem/topics", "/v1/literacy/rubrics", "/v1/literacy/writing/prompts"} {
		if _, code, _ := ess.call(http.MethodGet, path, nil); code == "module_disabled" {
			t.Errorf("%s bloqueado no plano só ENEM", path)
		}
	}
}

// MD-15: o boletim no portal vem com Família e boletim; sem ele, nem o
// portal abre.
func TestGuardianReportCardNeedsFamilia(t *testing.T) {
	g := newGatedAPI(t, school.CoreModules())
	status, code, module := g.call(http.MethodGet, "/v1/guardian/students/stu_1/report-card", guardianHeaders)
	if status != http.StatusForbidden || code != "module_disabled" || module != "familia_boletim" {
		t.Fatalf("sem Família e boletim = %d %s %s", status, code, module)
	}
	g.setModules([]school.Module{school.ModuleFamiliaBoletim})
	g.gate.Invalidate("sch_a")
	if _, code, _ := g.call(http.MethodGet, "/v1/guardian/portal", guardianHeaders); code == "module_disabled" {
		t.Fatal("portal bloqueado com o Gestão ligado")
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
	g.setModules(school.CoreModules())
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
