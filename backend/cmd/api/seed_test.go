package main

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// SPEC-015 LG-05 / SC-04: o seed cria a escola demo uma vez e respeita a existente.
func TestSeedDemoSchool(t *testing.T) {
	repo := memrepo.New()
	clock := &sys.FixedClock{T: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	ctx := context.Background()
	if err := seedDemoSchool(ctx, repo, clock); err != nil {
		t.Fatal(err)
	}
	sc, err := repo.FindSchool(ctx, "sch_a")
	if err != nil || !sc.Active() {
		t.Fatalf("escola demo = %+v %v", sc, err)
	}
	// Suspensa pelo operador: o seed não a reativa.
	_ = sc.SetStatus(school.StatusSuspended, clock.Now())
	_ = repo.UpdateSchool(ctx, sc)
	if err := seedDemoSchool(ctx, repo, clock); err != nil {
		t.Fatal(err)
	}
	again, _ := repo.FindSchool(ctx, "sch_a")
	if again.Active() {
		t.Fatal("seed não pode reativar escola suspensa")
	}
}
