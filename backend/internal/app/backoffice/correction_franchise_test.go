package backoffice_test

import (
	"context"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/adapters/memrepo"
	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/app/correctionpacks"
	"github.com/tonnarruda/didax/backend/internal/domain/commercialplan"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Plano por correção (2026-12-23): mínimo de correções por mês; o
// contrato vira um pacote por mês, cada um valendo do início do mês até o
// fim do contrato (o que sobra acumula); encerrar antes corta os meses
// seguintes.
func TestCorrectionFranchise(t *testing.T) {
	at := time.Date(2026, 3, 5, 15, 0, 0, 0, time.UTC)
	repo := memrepo.New()
	clock := &sys.FixedClock{T: at}
	packs := correctionpacks.New(repo, clock, sys.NewIDGen())
	svc := backoffice.New(backoffice.Deps{Users: repo, Schools: repo, Classes: repo, Audit: repo, Clock: clock,
		IDs: sys.NewIDGen(), Proposals: repo, Contracts: repo, Modules: repo, Records: repo, Students: repo, Packs: packs})
	ctx := backoffice.WithOperator(context.Background(), backoffice.OperatorRef{ID: "opr_1", Email: "ops@didax.test", Name: "Operação"})
	sc, _ := school.New("sch_a", "Escola A", at)
	if err := repo.InsertSchool(ctx, sc); err != nil {
		t.Fatal(err)
	}

	// Plano por correção sem recurso de redação: recusado.
	if _, err := svc.CreatePlan(ctx, commercialplan.Plan{Name: "Errado", Kind: commercialplan.KindAddon, Modules: []school.Module{school.ModuleFluenciaLeitora},
		Terms: commercialplan.Terms{Pricing: commercialplan.PerCorrection, PricePerCorrectionCents: 50, MinCorrections: 1000, Periodicity: commercialplan.Monthly}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("por correção sem redação = %v", err)
	}
	enem, err := svc.CreatePlan(ctx, commercialplan.Plan{Name: "Redação ENEM", Kind: commercialplan.KindAddon, Modules: []school.Module{school.ModuleRedacaoEnem},
		Terms: commercialplan.Terms{Pricing: commercialplan.PerCorrection, PricePerCorrectionCents: 50, MinCorrections: 1000, Periodicity: commercialplan.Monthly}})
	if err != nil {
		t.Fatal(err)
	}
	terms := func(n int) proposal.Terms {
		return proposal.Terms{Mode: proposal.ModePerStudent, Students: 100, Months: 12, ValidUntil: "2026-12-31",
			Plans: []proposal.PlanRef{{ID: enem.ID, Corrections: n}}}
	}
	if _, err := svc.CreateProposal(ctx, backoffice.ProposalInput{Customer: proposal.Customer{Name: "Escola A"}, Terms: terms(999)}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("abaixo do mínimo = %v", err)
	}
	p, err := svc.CreateProposal(ctx, backoffice.ProposalInput{Customer: proposal.Customer{Name: "Escola A"}, Terms: terms(1200)})
	if err != nil {
		t.Fatal(err)
	}
	// 1.200 × R$ 0,50 = R$ 600 por mês.
	if p.Totals.MonthlyCents != 60_000 || p.Terms.Plans[0].Corrections != 1200 {
		t.Fatalf("proposta: %+v %+v", p.Totals, p.Terms.Plans)
	}
	for _, st := range []string{proposal.StatusSent, proposal.StatusAccepted} {
		if p, err = svc.SetProposalStatus(ctx, p.ID, p.Version, st); err != nil {
			t.Fatal(err)
		}
	}
	v, err := svc.ApplyProposal(ctx, p.ID, p.Version, "sch_a", "2026-03-01", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Current.Corrections) != 1 || v.Current.Corrections[0].Monthly != 1200 {
		t.Fatalf("franquia no contrato: %+v", v.Current.Corrections)
	}
	all, _ := repo.ListCorrectionPacks(ctx, "sch_a")
	if len(all) != 12 {
		t.Fatalf("pacotes mensais = %d, quer 12", len(all))
	}
	// Só o mês corrente vale agora; os seguintes começam no mês deles.
	b, _ := packs.BalanceFor(ctx, "sch_a", school.ModuleRedacaoEnem)
	if b.Remaining != 1200 {
		t.Fatalf("saldo agora = %d, quer 1200", b.Remaining)
	}
	if b, _ := packs.BalanceFor(ctx, "sch_a", school.ModuleProducaoTextual); b.Remaining != 0 {
		t.Fatalf("produção textual com saldo do ENEM: %d", b.Remaining)
	}
	// Correções extras (sem catálogo): somam ao saldo e valem até o fim do
	// contrato; escopo vazio é recusado.
	if _, err := svc.GrantExtra(ctx, "sch_a", backoffice.ExtraInput{Corrections: 300, PricePerCorrectionCents: 60}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("extra sem escopo = %v", err)
	}
	extra, err := svc.GrantExtra(ctx, "sch_a", backoffice.ExtraInput{Corrections: 300, PricePerCorrectionCents: 60, Scope: []school.Module{school.ModuleRedacaoEnem}, Note: "pedido 42"})
	if err != nil || extra.PriceCents != 18_000 || extra.ContractID != v.Current.ID {
		t.Fatalf("extra = %+v %v", extra, err)
	}
	if b, _ := packs.BalanceFor(ctx, "sch_a", school.ModuleRedacaoEnem); b.Remaining != 1500 {
		t.Fatalf("saldo com extra = %d, quer 1500", b.Remaining)
	}
	// Três meses depois, sem usar nada: acumulou 4 meses.
	clock.T = time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)
	if b, _ := packs.BalanceFor(ctx, "sch_a", school.ModuleRedacaoEnem); b.Remaining != 4*1200+300 {
		t.Fatalf("acumulado em junho = %d, quer %d", b.Remaining, 4*1200+300)
	}
	// Encerrar hoje (02/06): os meses seguintes não valem.
	if _, err := svc.EndContract(ctx, "sch_a", v.Current.Version, contract.EndInput{EndedOn: "2026-06-02", Reason: "cancelamento"}); err != nil {
		t.Fatal(err)
	}
	clock.T = time.Date(2026, 7, 3, 12, 0, 0, 0, time.UTC)
	if b, _ := packs.BalanceFor(ctx, "sch_a", school.ModuleRedacaoEnem); b.Remaining != 0 {
		t.Fatalf("saldo depois de encerrar = %d, quer 0", b.Remaining)
	}
}
