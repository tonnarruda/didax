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
// respondendo (médias com os pesos do boletim, sem frequência).
func TestPanelsWorkWithoutSchoolLife(t *testing.T) {
	g := newGatedAPI(t, []school.Module{})
	for _, path := range []string{"/v1/analytics", "/v1/analytics/management", "/v1/reports/summary", "/v1/diagnosis", "/v1/coordenador/home"} {
		rec := g.doAs(http.MethodGet, path, nil, coordinatorHeaders)
		if rec.Code != http.StatusOK {
			t.Errorf("%s sem Vida escolar = %d %s", path, rec.Code, rec.Body)
		}
	}
}
