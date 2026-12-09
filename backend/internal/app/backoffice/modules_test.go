package backoffice_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SPEC-022 MD-04: escola anterior ganha todos os módulos, escola com lista
// (mesmo vazia) não muda, cada escola migrada entra na auditoria e a segunda
// execução não faz nada.
func TestMigrateSchoolModules(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	legacy := &school.School{ID: "sch_old", Name: "Antiga", Status: school.StatusActive, CreatedAt: at, UpdatedAt: at}
	essencial, _ := school.New("sch_new", "Nova", at)
	for _, s := range []*school.School{legacy, essencial} {
		if err := repo.InsertSchool(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	clock := &sys.FixedClock{T: at}
	migrated, err := backoffice.MigrateSchoolModules(ctx, repo, repo, clock, sys.NewIDGen())
	if err != nil || !reflect.DeepEqual(migrated, []string{"sch_old"}) {
		t.Fatalf("migradas = %v %v", migrated, err)
	}
	old, _ := repo.FindSchool(ctx, "sch_old")
	if !reflect.DeepEqual(old.Modules, school.AllModules()) {
		t.Fatalf("escola antiga = %v", old.Modules)
	}
	nw, _ := repo.FindSchool(ctx, "sch_new")
	if nw.Modules == nil || len(nw.Modules) != 0 {
		t.Fatalf("escola nova mudou: %#v", nw.Modules)
	}
	entries, err := repo.ListAudit(ctx, ports.AuditFilter{})
	if err != nil {
		t.Fatal(err)
	}
	var got []operator.AuditEntry
	for _, e := range entries {
		if e.Action == operator.ActionModulesMigrate {
			got = append(got, e)
		}
	}
	if len(got) != 1 || got[0].SchoolID != "sch_old" || got[0].OperatorID != backoffice.MigrationOperator {
		t.Fatalf("auditoria = %+v", got)
	}

	again, err := backoffice.MigrateSchoolModules(ctx, repo, repo, clock, sys.NewIDGen())
	if err != nil || len(again) != 0 {
		t.Fatalf("segunda execução = %v %v", again, err)
	}
}

type fakeEnder struct{ calls []string }

func (f *fakeEnder) EndSchoolSessions(_ context.Context, tenantID string) (int, error) {
	f.calls = append(f.calls, tenantID)
	return 2, nil
}

// SPEC-022 MD-14: só desligar Engajamento encerra as partidas, e a
// auditoria conta quantas.
func TestSetSchoolModulesEndsLiveSessionsOnlyWhenEngagementTurnsOff(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.New()
	at := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	sc, _ := school.New("sch_x", "X", at)
	sc.Modules = school.AllModules()
	if err := repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}
	ender := &fakeEnder{}
	svc := backoffice.New(backoffice.Deps{Schools: repo, Audit: repo, Modules: repo, ModuleCounts: repo, LiveSessions: ender, Clock: &sys.FixedClock{T: at}})

	if _, err := svc.SetSchoolModules(ctx, "sch_x", []school.Module{school.ModuleEngajamento, school.ModuleFamilia}, 0); err != nil {
		t.Fatal(err)
	}
	if len(ender.calls) != 0 {
		t.Fatalf("encerrou sem desligar Engajamento: %v", ender.calls)
	}
	if _, err := svc.SetSchoolModules(ctx, "sch_x", []school.Module{school.ModuleFamilia}, 1); err != nil {
		t.Fatal(err)
	}
	if len(ender.calls) != 1 || ender.calls[0] != "sch_x" {
		t.Fatalf("chamadas = %v", ender.calls)
	}
	entries, _ := repo.ListAudit(ctx, ports.AuditFilter{SchoolID: "sch_x"})
	found := false
	for _, e := range entries {
		if e.Action == operator.ActionModulesSet && strings.Contains(e.Detail, "2 partida(s) ao vivo encerrada(s)") {
			found = true
		}
	}
	if !found {
		t.Fatalf("auditoria sem as partidas encerradas: %+v", entries)
	}
}
