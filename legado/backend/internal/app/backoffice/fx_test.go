package backoffice_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/fx"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func fxService(t *testing.T, now time.Time) (*backoffice.Service, *memrepo.Repo) {
	t.Helper()
	repo := memrepo.New()
	svc := backoffice.New(backoffice.Deps{
		Users: repo, Schools: repo, Classes: repo, Invites: repo, Audit: repo, Proposals: repo, FX: repo,
		Clock: &sys.FixedClock{T: now}, IDs: &sys.SeqIDGen{},
	})
	return svc, repo
}

// A semente nasce da tabela de preços, vale de hoje em diante e só uma vez.
func TestEnsureFXSeed(t *testing.T) {
	now := time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC)
	svc, repo := fxService(t, now)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := svc.EnsureFXSeed(ctx); err != nil {
			t.Fatal(err)
		}
	}
	list, _ := repo.ListFXRates(ctx)
	if len(list) != 1 || list[0].BRLPerUSDCents != proposal.DefaultBRLPerUSDCents || list[0].ValidFrom != "2026-12-18" || list[0].CreatedBy != "migracao" {
		t.Fatalf("semente = %+v", list)
	}
}

// Falsificação: a tabela de preços usa o câmbio do cadastro, não o salvo nela.
func TestPriceTableUsesFXRegistry(t *testing.T) {
	now := time.Date(2026, 12, 18, 15, 0, 0, 0, time.UTC)
	svc, repo := fxService(t, now)
	ctx := context.Background()
	_ = repo.AppendFXRate(ctx, fx.Rate{ID: "fx_1", BRLPerUSDCents: 512, ValidFrom: "2026-12-01", CreatedAt: now})
	tab, err := svc.PriceTable(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if tab.BRLPerUSDCents != 512 {
		t.Fatalf("câmbio da tabela = %d, queria 512 do cadastro", tab.BRLPerUSDCents)
	}
	tab.BRLPerUSDCents = 999
	saved, err := svc.SavePriceTable(ctx, tab, tab.Version)
	if err != nil {
		t.Fatal(err)
	}
	if saved.BRLPerUSDCents != 512 {
		t.Fatalf("salvar a tabela trocou o câmbio para %d", saved.BRLPerUSDCents)
	}
}

// Falsificação do "não mexer no que já foi feito": uma cotação nova vale só
// dali em diante. O mês passado continua como era, e o dia de hoje usa a nova.
func TestAISpendUsesFXByDay(t *testing.T) {
	at := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)
	h := newContractHarness(t, at)
	opus := "claude-opus-5-5"
	for _, c := range []ports.AICall{
		{TenantID: "sch_a", Feature: usage.FeaturePlanGenerate, Model: opus, OK: true, At: at.AddDate(0, 0, -5), CostMicroUSD: 1_000_000, Priced: true},
		{TenantID: "sch_a", Feature: usage.FeaturePlanGenerate, Model: opus, OK: true, At: at, CostMicroUSD: 1_000_000, Priced: true},
	} {
		if err := h.repo.RecordAICall(h.ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	deps := backoffice.Deps{Users: h.repo, Schools: h.repo, Classes: h.repo, Audit: h.repo, Clock: h.clock,
		IDs: sys.NewIDGen(), Contracts: h.repo, Usage: h.repo, Proposals: h.repo}
	before, err := backoffice.New(deps).AISpend(h.ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// Sem cadastro: R$ 6,00 da tabela nos dois dias = R$ 12,00.
	if before.Total.CostCents != 1_200 {
		t.Fatalf("antes do cadastro = %d", before.Total.CostCents)
	}
	deps.FX = h.repo
	svc := backoffice.New(deps)
	if _, err := svc.AddFXRate(h.ctx, 500, "2026-03-10", "teste"); err != nil {
		t.Fatal(err)
	}
	after, err := svc.AISpend(h.ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// Dia 5 segue a R$ 6,00; dia 10 vai a R$ 5,00: R$ 11,00.
	if after.Total.CostCents != 1_100 || after.BRLPerUSDCents != 500 {
		t.Fatalf("depois do cadastro = %d (câmbio %d)", after.Total.CostCents, after.BRLPerUSDCents)
	}
}
