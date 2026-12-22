package aibudget_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/aibudget"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// 11/12/2026 12:00 em Brasília: 10,5 dias do mês passados.
var noon11 = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

func fixedFX(cents int64) aibudget.FX {
	return func(context.Context) (int64, error) { return cents, nil }
}

func setup(t *testing.T, now time.Time) (*aibudget.Service, *memrepo.Repo, ports.AIUsageRecorder) {
	t.Helper()
	repo := memrepo.New()
	svc := aibudget.New(repo, &sys.FixedClock{T: now}, fixedFX(600), nil)
	return svc, repo, svc.Recorder(repo)
}

func spend(t *testing.T, rec ports.AIUsageRecorder, tenant string, f usage.Feature, microUSD int64, at time.Time) {
	t.Helper()
	if err := rec.RecordAICall(context.Background(), ports.AICall{TenantID: tenant, Feature: f, CostMicroUSD: microUSD, At: at, OK: true, Priced: true}); err != nil {
		t.Fatal(err)
	}
}

func TestSemFranquiaNaoBloqueia(t *testing.T) {
	svc, _, rec := setup(t, noon11)
	spend(t, rec, "sch_a", usage.FeaturePlanGenerate, 100_000_000, noon11) // US$ 100
	st, ok, err := svc.Allow(context.Background(), "sch_a")
	if err != nil || !ok || st.Configured {
		t.Fatalf("sem franquia: ok=%v configured=%v err=%v", ok, st.Configured, err)
	}
	if st.SpentCents != 60_000 {
		t.Fatalf("o consumo é medido mesmo sem franquia: %d", st.SpentCents)
	}
}

func TestFranquiaSecaEPara(t *testing.T) {
	ctx := context.Background()
	svc, _, rec := setup(t, noon11)
	if _, err := svc.SetMonthly(ctx, "sch_a", 15_000, "op"); err != nil { // R$ 150
		t.Fatal(err)
	}
	// US$ 20 = R$ 120 = 80%: acabando.
	spend(t, rec, "sch_a", usage.FeatureOpenGradeBatch, 20_000_000, noon11)
	st, ok, _ := svc.Allow(ctx, "sch_a")
	if !ok || st.Level != aibudget.LevelWarn || st.Percent != 80 {
		t.Fatalf("80%%: ok=%v level=%s pct=%d", ok, st.Level, st.Percent)
	}
	// Ritmo: R$ 120 em 10,5 dias → R$ 30 restantes duram ~2,6 dias: acaba em 14/12.
	if st.ProjectedEndOn != "2026-12-14" {
		t.Fatalf("projeção: %q", st.ProjectedEndOn)
	}
	// Letramento não desconta.
	spend(t, rec, "sch_a", usage.FeatureLiteracyEvaluate, 50_000_000, noon11)
	// US$ 5 = R$ 30: chegou a 100%.
	spend(t, rec, "sch_a", usage.FeatureChat, 5_000_000, noon11)
	st, ok, _ = svc.Allow(ctx, "sch_a")
	if ok || !st.Exhausted() || st.Percent != 100 || st.ResetsOn != "2027-01-01" {
		t.Fatalf("100%%: ok=%v level=%s pct=%d resets=%s", ok, st.Level, st.Percent, st.ResetsOn)
	}
	// Extra de R$ 50 libera de novo, só neste mês.
	if _, err := svc.ReleaseExtra(ctx, "sch_a", 5_000); err != nil {
		t.Fatal(err)
	}
	st, ok, _ = svc.Allow(ctx, "sch_a")
	if !ok || st.LimitCents != 20_000 || st.Percent != 75 {
		t.Fatalf("com extra: ok=%v limit=%d pct=%d", ok, st.LimitCents, st.Percent)
	}
}

func TestViradaDoMesZera(t *testing.T) {
	ctx := context.Background()
	_, repo, rec := setup(t, noon11)
	// 31/12 23:30 em Brasília ainda é dezembro; 01/01 00:30, janeiro.
	dec := time.Date(2027, 1, 1, 2, 30, 0, 0, time.UTC)
	jan := time.Date(2027, 1, 1, 3, 30, 0, 0, time.UTC)
	spend(t, rec, "sch_a", usage.FeatureChat, 30_000_000, dec)
	svc := aibudget.New(repo, &sys.FixedClock{T: jan}, fixedFX(600), nil)
	if _, err := svc.SetMonthly(ctx, "sch_a", 15_000, "op"); err != nil {
		t.Fatal(err)
	}
	st, ok, _ := svc.Allow(ctx, "sch_a")
	if !ok || st.Month != "2027-01" || st.SpentCents != 0 {
		t.Fatalf("janeiro começa zerado: ok=%v month=%s spent=%d", ok, st.Month, st.SpentCents)
	}
}

func TestProjecaoQueDuraOMesFicaVazia(t *testing.T) {
	ctx := context.Background()
	svc, _, rec := setup(t, noon11)
	_, _ = svc.SetMonthly(ctx, "sch_a", 15_000, "op")
	spend(t, rec, "sch_a", usage.FeatureChat, 1_000_000, noon11) // R$ 6 em 10,5 dias
	st, _, _ := svc.Allow(ctx, "sch_a")
	if st.ProjectedEndOn != "" || st.Level != aibudget.LevelOK {
		t.Fatalf("ritmo baixo dura o mês: %q %s", st.ProjectedEndOn, st.Level)
	}
}

func TestValoresForaDaFaixa(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setup(t, noon11)
	if _, err := svc.SetMonthly(ctx, "sch_a", -1, "op"); err == nil {
		t.Fatal("franquia negativa aceita")
	}
	if _, err := svc.ReleaseExtra(ctx, "sch_a", 50); err == nil {
		t.Fatal("extra abaixo de R$ 1 aceito")
	}
}
