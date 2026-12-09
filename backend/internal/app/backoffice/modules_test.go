package backoffice_test

import (
	"context"
	"reflect"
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
