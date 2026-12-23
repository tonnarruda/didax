package backoffice_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/correctionpack"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// DIDAX-COM-005 §3.1/§3.2: a foto do mês é gravada uma vez, não muda o
// contrato sozinha e, aplicada, vale da competência seguinte.
func TestBillableCountAppliedFromNextMonth(t *testing.T) {
	h, v := sampleContract(t)
	h.activeStudents(t, 120)
	n, err := h.svc.TakeBillableCounts(h.ctx)
	if err != nil || n != 1 {
		t.Fatalf("foto: %d %v", n, err)
	}
	if n, _ := h.svc.TakeBillableCounts(h.ctx); n != 0 {
		t.Fatalf("segunda rodada no mês gravou %d", n)
	}
	list, err := h.svc.BillableCounts(h.ctx, "sch_a")
	if err != nil || len(list) != 1 {
		t.Fatalf("lista: %v %v", list, err)
	}
	b := list[0]
	if b.Period != "2026-02" || b.Students != 120 || b.ContractStudents != 100 || !b.Pending() {
		t.Fatalf("foto: %+v", b)
	}
	// A foto sozinha não mexe no contrato, e conta como a tela ("ativos hoje").
	if cur, _ := h.svc.SchoolContract(h.ctx, "sch_a"); cur.Current.Students != 100 || cur.ActiveStudents != b.Students {
		t.Fatalf("contrato mudou sem o operador, ou foto %d ≠ ativos da tela %d", b.Students, cur.ActiveStudents)
	}
	v, err = h.svc.DecideBillableCount(h.ctx, "sch_a", "2026-02", true, "", v.Current.Version)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current.Students != 120 {
		t.Fatalf("alunos: %d", v.Current.Students)
	}
	if feb, mar := chargeOf(t, v, "2026-02"), chargeOf(t, v, "2026-03"); feb.AmountCents != 240_000 || mar.AmountCents != 288_000 {
		t.Fatalf("fev %d, mar %d", feb.AmountCents, mar.AmountCents)
	}
	if _, err := h.svc.DecideBillableCount(h.ctx, "sch_a", "2026-02", true, "", v.Current.Version); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("decidir de novo: %v", err)
	}
	if h.audit(t, backoffice.ActionBillableApply) != 1 {
		t.Fatal("auditoria")
	}
}

// Reduzir exige a justificativa da escola; manter não muda nada.
func TestBillableCountReductionNeedsNote(t *testing.T) {
	h, v := sampleContract(t)
	h.activeStudents(t, 80)
	if _, err := h.svc.TakeBillableCounts(h.ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.DecideBillableCount(h.ctx, "sch_a", "2026-02", true, "", v.Current.Version); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("redução sem justificativa: %v", err)
	}
	v, err := h.svc.DecideBillableCount(h.ctx, "sch_a", "2026-02", false, "", v.Current.Version)
	if err != nil || v.Current.Students != 100 {
		t.Fatalf("manter: %v", err)
	}
	if list, _ := h.svc.BillableCounts(h.ctx, "sch_a"); list[0].Decision != backoffice.BillableKept || list[0].Pending() {
		t.Fatalf("decisão: %+v", list[0])
	}
}

// commissionHarness: Core a R$ 24 × 100 alunos, implantação de R$ 600,
// responsável Ana, comissão padrão (10% por 12 meses).
func commissionHarness(t *testing.T, months int) (*contractHarness, *backoffice.ContractView) {
	t.Helper()
	h := newContractHarness(t, time.Date(2026, 2, 20, 12, 0, 0, 0, time.UTC))
	h.flatPrices(t)
	tb, _ := h.svc.PriceTable(h.ctx)
	tb.SetupFeeCents, tb.CommissionMonths = 60_000, months
	if _, err := h.svc.SavePriceTable(h.ctx, tb, tb.Version); err != nil {
		t.Fatal(err)
	}
	p := h.acceptedProposal(t, 100, func(tm *proposal.Terms) { tm.SalesRep = "Ana" })
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-02-15", 10)
	if err != nil {
		t.Fatal(err)
	}
	if v.Current.SalesRep != "Ana" || v.Current.CommissionPct != 10 || v.Current.CommissionMonths != months {
		t.Fatalf("contrato: %+v", v.Current)
	}
	return h, v
}

// §8: sobre o recebido, sem implantação, sem impostos e sem estorno.
func TestCommissionOnReceivedWithoutSetupTaxOrReversal(t *testing.T) {
	h, v := commissionHarness(t, 12)
	v, err := h.pay(t, v, "2026-02-20", 300_000, "2026-02") // R$ 2.400 + R$ 600 de implantação
	if err != nil {
		t.Fatal(err)
	}
	rep, err := h.svc.Commissions(h.ctx, "2026-02")
	if err != nil {
		t.Fatal(err)
	}
	// 240.000 sem a implantação; −16% de impostos = 201.600; 10% = 20.160.
	if len(rep.Lines) != 1 || rep.Lines[0].ReceivedCents != 240_000 || rep.Lines[0].BaseCents != 201_600 || rep.ByRep["Ana"] != 20_160 {
		t.Fatalf("comissão: %+v", rep)
	}
	v, err = h.pay(t, v, "2026-02-20", 240_000, "2026-03")
	if err != nil {
		t.Fatal(err)
	}
	if rep, _ = h.svc.Commissions(h.ctx, "2026-02"); rep.TotalCents != 40_320 {
		t.Fatalf("com março: %d", rep.TotalCents)
	}
	last := v.Entries[0]
	if _, err := h.svc.ReverseEntry(h.ctx, "sch_a", contract.EntryPayment, last.ID, v.LedgerVersion); err != nil {
		t.Fatal(err)
	}
	if rep, _ = h.svc.Commissions(h.ctx, "2026-02"); rep.TotalCents != 20_160 {
		t.Fatalf("estorno ainda conta: %d", rep.TotalCents)
	}
}

// Só as primeiras CommissionMonths mensalidades contam.
func TestCommissionStopsAfterMonths(t *testing.T) {
	h, v := commissionHarness(t, 1)
	if _, err := h.pay(t, v, "2026-02-20", 240_000, "2026-03"); err != nil {
		t.Fatal(err)
	}
	if rep, _ := h.svc.Commissions(h.ctx, "2026-02"); rep.TotalCents != 0 {
		t.Fatalf("março fora da janela de 1 mês: %d", rep.TotalCents)
	}
}

// §10: margem de contribuição e resultado com os custos fixos rateados.
func TestProfitabilityPerSchool(t *testing.T) {
	h, v := commissionHarness(t, 12)
	if _, err := h.pay(t, v, "2026-02-20", 300_000, "2026-02"); err != nil {
		t.Fatal(err)
	}
	rep, err := h.svc.Profitability(h.ctx, "2026-02")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Schools) != 1 {
		t.Fatalf("escolas: %+v", rep.Schools)
	}
	r := rep.Schools[0]
	// 300.000 − 16% (48.000) − 2% (6.000) − 3% (9.000) − suporte 17.500 −
	// comissão 20.160 − implantação 60.000 = 139.340.
	if r.BilledCents != 300_000 || r.TaxCents != 48_000 || r.PaymentFeeCents != 6_000 || r.DefaultCents != 9_000 ||
		r.SupportCents != 17_500 || r.CommissionCents != 20_160 || r.SetupCostCents != 60_000 || r.ContributionCents != 139_340 {
		t.Fatalf("conta: %+v", r)
	}
	if r.FixedAllocatedCents != 301_200 || r.OperatingCents != 139_340-301_200 || rep.ResultAfterProLaboreCents != r.OperatingCents {
		t.Fatalf("resultado: %+v %d", r, rep.ResultAfterProLaboreCents)
	}
	// Março: sem implantação, sem pagamento, sem comissão.
	if rep, _ = h.svc.Profitability(h.ctx, "2026-03"); rep.Schools[0].SetupCostCents != 0 || rep.Schools[0].CommissionCents != 0 || rep.Schools[0].BilledCents != 240_000 {
		t.Fatalf("março: %+v", rep.Schools[0])
	}
	if _, err := h.svc.Profitability(h.ctx, "fev"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("mês inválido: %v", err)
	}
}

// §5.2: desconto estratégico só com justificativa, com quem aprovou.
func TestStrategicUpfrontDiscount(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 2, 20, 12, 0, 0, 0, time.UTC))
	tm := proposal.Terms{Mode: proposal.ModePerStudent, Package: "core", Students: 100, Months: 12, ValidUntil: "2026-12-31",
		Upfront: true, StrategicDiscount: true}
	in := backoffice.ProposalInput{Customer: proposal.Customer{Name: "Escola A"}, Terms: tm}
	if _, err := h.svc.CreateProposal(h.ctx, in); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem justificativa: %v", err)
	}
	in.Terms.DiscountJustification = "rede com 5 unidades, fechamento em dezembro"
	p, err := h.svc.CreateProposal(h.ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if p.Terms.UpfrontDiscountPct != 8 || p.Terms.DiscountApprovedBy != "Operação" {
		t.Fatalf("estratégico: %+v", p.Terms)
	}
	in.Terms.StrategicDiscount = false
	if p, err = h.svc.CreateProposal(h.ctx, in); err != nil || p.Terms.UpfrontDiscountPct != 5 || p.Terms.DiscountJustification != "" {
		t.Fatalf("padrão: %+v %v", p, err)
	}
}

// §7.2: catálogo novo nasce com os 5 pacotes; num catálogo que já existe,
// os que faltam entram inativos, e rodar de novo não duplica.
func TestPackOfferSeedCOM005(t *testing.T) {
	h := newContractHarness(t, time.Date(2026, 2, 20, 12, 0, 0, 0, time.UTC))
	old := correctionpack.Offer{ID: "pack_1000_12", Name: "1.000 correções", Corrections: 1000, ValidityMonths: 12, PriceCents: 50_000, Active: true}
	if err := h.repo.InsertRecord(h.ctx, backoffice.KindPackOffers, old.ID, old); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := h.svc.EnsurePackOfferSeed(h.ctx); err != nil {
			t.Fatal(err)
		}
	}
	list, err := h.svc.PackOffers(h.ctx)
	if err != nil || len(list) != 5 {
		t.Fatalf("catálogo: %d %v", len(list), err)
	}
	for _, o := range list {
		if o.ID == old.ID && (!o.Active || o.PriceCents != 50_000) {
			t.Fatalf("o antigo mudou: %+v", o)
		}
		if o.ID != old.ID && o.Active {
			t.Fatalf("novo ativo a R$ 0: %+v", o)
		}
	}
}

// O MRR (e a IA sobre ele) de um mês é o da versão que valia no mês: mudar
// os alunos a partir de março não muda o MRR de fevereiro.
func TestProfitabilityMRRUsesVersionOfTheMonth(t *testing.T) {
	h, v := commissionHarness(t, 12)
	students := 120
	if _, _, err := h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Students: &students}, "2026-03", false); err != nil {
		t.Fatal(err)
	}
	feb, err := h.svc.Profitability(h.ctx, "2026-02")
	if err != nil {
		t.Fatal(err)
	}
	if feb.Schools[0].MRRCents != 240_000 {
		t.Fatalf("MRR de fevereiro = %d, esperado 240.000 (versão 1)", feb.Schools[0].MRRCents)
	}
	mar, _ := h.svc.Profitability(h.ctx, "2026-03")
	if mar.Schools[0].MRRCents != 288_000 {
		t.Fatalf("MRR de março = %d, esperado 288.000 (versão 2)", mar.Schools[0].MRRCents)
	}
}
