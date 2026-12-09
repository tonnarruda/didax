package httpapi_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/corrections"
	appguardians "github.com/tonnarruda/didax/backend/internal/app/guardians"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/httpapi"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// newGatedGuardianAPI é newGatedAPI com o portal dos responsáveis ligado.
func newGatedGuardianAPI(t *testing.T, mods []school.Module) *gatedAPI {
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
		deps.Guardians = appguardians.New(repo, repo, repo, guardianAccounts{repo}, clock, &sys.SeqIDGen{}).
			WithReaders(deps.Gradebook, assessments.New(repo, nil, clock, &sys.SeqIDGen{}, repo), corrections.New(repo, nil, clock, &sys.SeqIDGen{}, repo, repo, nil)).
			WithAudit(deps.History)
	})
	return g
}

// SPEC-022 MD-15: o portal diz os módulos da escola e, sem Vida escolar,
// não oferece o boletim.
func TestGuardianPortalWithoutSchoolLife(t *testing.T) {
	for _, tc := range []struct {
		mods     []school.Module
		sections []any
		modules  []any
	}{
		{[]school.Module{school.ModuleFamilia, school.ModuleVidaEscolar}, []any{"report_card", "activities", "grades"}, []any{"familia", "vida_escolar"}},
		{[]school.Module{school.ModuleFamilia}, []any{"activities", "grades"}, []any{"familia"}},
	} {
		g := newGatedGuardianAPI(t, tc.mods)
		rec := g.doAs(http.MethodGet, "/v1/guardian/portal", nil, guardianHeaders)
		if rec.Code != http.StatusOK {
			t.Fatalf("portal = %d %s", rec.Code, rec.Body)
		}
		body := decode(t, rec)
		if !reflect.DeepEqual(body["sections"], tc.sections) || !reflect.DeepEqual(body["modules"], tc.modules) {
			t.Errorf("mods=%v: sections=%v modules=%v", tc.mods, body["sections"], body["modules"])
		}
	}
}

// MD-24: sem Vida escolar, painéis e relatórios da gestão seguem
// respondendo (médias com os pesos do boletim, sem frequência). O diagnóstico
// é do Engajamento (MD-03), que fica ligado aqui.
func TestPanelsWorkWithoutSchoolLife(t *testing.T) {
	g := newGatedAPI(t, []school.Module{school.ModuleEngajamento, school.ModuleFamilia})
	for _, path := range []string{"/v1/analytics", "/v1/analytics/management", "/v1/reports/summary", "/v1/diagnosis", "/v1/coordenador/home"} {
		rec := g.doAs(http.MethodGet, path, nil, coordinatorHeaders)
		if rec.Code != http.StatusOK {
			t.Errorf("%s sem Vida escolar = %d %s", path, rec.Code, rec.Body)
		}
	}
}

// SPEC-022: sem Vida escolar ninguém reabre período, então o fechamento
// antigo não trava as notas. Religado o módulo, o fechamento volta a valer:
// nada foi apagado.
func TestClosedPeriodDoesNotLockGradesWithoutSchoolLife(t *testing.T) {
	g := newGatedAPI(t, school.AllModules()) // 2026-05-20: 2º bimestre
	cls := decode(t, g.do(http.MethodPost, "/v1/classes", map[string]any{"name": "6º A", "grade": "6º ano", "subject": "Geografia"}))
	classID := cls["id"].(string)
	g.do(http.MethodPost, "/v1/classes/"+classID+"/students", map[string]any{"name": "Ana"})
	ana := decode(t, g.do(http.MethodGet, "/v1/classes/"+classID, nil))["students"].([]any)[0].(map[string]any)["id"].(string)
	asm := decode(t, g.do(http.MethodPost, "/v1/assessments", map[string]any{"title": "Prova", "subject": "Geografia", "grade": "6º ano",
		"kind": "prova", "class_ids": []string{classID}, "items": []map[string]any{{"prompt": "x", "type": "open", "points": 10}}}))
	asmID := asm["id"].(string)
	g.do(http.MethodPost, "/v1/assessments/"+asmID+"/publish", nil)
	sub := decode(t, g.do(http.MethodPost, "/v1/corrections", map[string]any{"assessment_id": asmID, "class_id": classID, "student_id": ana, "student_name": "Ana"}))["id"].(string)
	grade := func(points int) int {
		return g.do(http.MethodPost, "/v1/corrections/"+sub+"/grade", map[string]any{"open_points": []map[string]any{{"item_index": 0, "points": points}}, "feedback": "ok"}).Code
	}
	if code := grade(8); code != http.StatusOK {
		t.Fatalf("corrigir = %d", code)
	}
	if rec := g.do(http.MethodPost, "/v1/classes/"+classID+"/gradebook/close", map[string]any{"period_id": "2026-2"}); rec.Code != http.StatusOK {
		t.Fatalf("fechar = %d %s", rec.Code, rec.Body)
	}
	if code := grade(9); code != http.StatusConflict {
		t.Fatalf("corrigir com período fechado e Vida escolar = %d, quer 409", code)
	}

	g.setModules([]school.Module{school.ModuleEngajamento})
	g.gate.Invalidate("sch_a")
	if status, code, _ := g.call(http.MethodPost, "/v1/classes/"+classID+"/gradebook/reopen", nil); status != http.StatusForbidden || code != "module_disabled" {
		t.Fatalf("reabrir sem Vida escolar = %d %s", status, code)
	}
	if code := grade(9); code != http.StatusOK {
		t.Fatalf("corrigir sem Vida escolar = %d, quer 200 (ninguém reabriria)", code)
	}
	if rec := g.do(http.MethodPatch, "/v1/assessments/"+asmID, map[string]any{"kind": "simulado"}); rec.Code != http.StatusOK {
		t.Fatalf("mudar tipo sem Vida escolar = %d %s", rec.Code, rec.Body)
	}

	g.setModules(school.AllModules())
	g.gate.Invalidate("sch_a")
	if code := grade(10); code != http.StatusConflict {
		t.Fatalf("religado o módulo, o fechamento voltou? corrigir = %d, quer 409", code)
	}
}
