package backoffice_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/contract"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Contrato de V-01 (SPEC-026): 10 vagas × R$ 240, início 15/02/2026,
// vencimento dia 10, aplicado em 20/02/2026.
func tenSeatContract(t *testing.T) (*contractHarness, *backoffice.ContractView) {
	t.Helper()
	h := newContractHarness(t, time.Date(2026, 2, 20, 12, 0, 0, 0, time.UTC))
	p := h.acceptedProposal(t, 10, nil)
	v, err := h.svc.ApplyProposal(h.ctx, p.ID, p.Version, "sch_a", "2026-02-15", 10)
	if err != nil {
		t.Fatal(err)
	}
	return h, v
}

func chargeOf(t *testing.T, v *backoffice.ContractView, period string) backoffice.ChargeView {
	t.Helper()
	for _, ch := range v.Charges {
		if ch.Period == period && ch.ContractID == v.Current.ID {
			return ch
		}
	}
	t.Fatalf("sem mensalidade %s", period)
	return backoffice.ChargeView{}
}

func ids(t *testing.T, v *backoffice.ContractView, periods ...string) []string {
	out := []string{}
	for _, p := range periods {
		out = append(out, chargeOf(t, v, p).ID)
	}
	return out
}

func (h *contractHarness) pay(t *testing.T, v *backoffice.ContractView, on string, cents int64, periods ...string) (*backoffice.ContractView, error) {
	t.Helper()
	return h.svc.RegisterPayment(h.ctx, "sch_a", backoffice.PaymentRequest{LedgerVersion: v.LedgerVersion,
		PaymentInput: contract.PaymentInput{PaidOn: on, AmountCents: cents, Note: "pix", ChargeIDs: ids(t, v, periods...)}})
}

// T-01: cronograma inteiro na criação.
func TestApplyCreatesWholeSchedule(t *testing.T) {
	_, v := tenSeatContract(t)
	if len(v.Charges) != 12 {
		t.Fatalf("12 mensalidades, veio %d", len(v.Charges))
	}
	feb, mar := chargeOf(t, v, "2026-02"), chargeOf(t, v, "2026-03")
	if feb.DueOn != "2026-02-15" || feb.AmountCents != 240_000 || feb.Status != contract.ChargeOverdue || mar.DueOn != "2026-03-10" {
		t.Fatalf("fev/mar: %+v %+v", feb, mar)
	}
	if v.Summary.ContractedCents != 12*240_000 || v.Summary.OverdueCents != 240_000 || v.Summary.ToReceiveCents != 11*240_000 {
		t.Fatalf("resumo: %+v", v.Summary)
	}
	if v.Finance != contract.FinanceOverdue || v.LedgerVersion != 0 {
		t.Fatalf("situação: %s, livro %d", v.Finance, v.LedgerVersion)
	}
}

// T-03, T-04, T-05, T-07, T-10: pagar exato, parcial, vários meses fora de
// ordem, adiantado; estornar; auditoria.
func TestPaymentsThroughService(t *testing.T) {
	h, v := tenSeatContract(t)
	v, err := h.pay(t, v, "2026-02-20", 100_000, "2026-02")
	if err != nil {
		t.Fatal(err)
	}
	if feb := chargeOf(t, v, "2026-02"); feb.Status != contract.ChargeOverdue || !feb.Partial || feb.BalanceCents != 140_000 {
		t.Fatalf("parcial: %+v", feb)
	}
	v, err = h.pay(t, v, "2026-02-20", 620_000, "2026-04", "2026-02", "2026-03")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"2026-02", "2026-03", "2026-04"} {
		if ch := chargeOf(t, v, p); ch.Status != contract.ChargePaid {
			t.Fatalf("%s paga: %+v", p, ch)
		}
	}
	if v.Finance != contract.FinanceOK || v.Summary.ReceivedCents != 720_000 || len(v.Entries) != 2 {
		t.Fatalf("depois: %s %+v %d", v.Finance, v.Summary, len(v.Entries))
	}
	// Estorna o primeiro pagamento: fevereiro volta a dever R$ 1.000.
	first := v.Entries[1]
	v, err = h.svc.ReverseEntry(h.ctx, "sch_a", contract.EntryPayment, first.ID, v.LedgerVersion)
	if err != nil {
		t.Fatal(err)
	}
	if feb := chargeOf(t, v, "2026-02"); feb.BalanceCents != 100_000 || v.Finance != contract.FinanceOverdue || !v.Entries[1].Reversed {
		t.Fatalf("estorno: %+v %s", feb, v.Finance)
	}
	if h.audit(t, operator.ActionPayment) != 2 || h.audit(t, operator.ActionPaymentReverse) != 1 {
		t.Fatal("auditoria")
	}
}

// T-06, T-08, T-16: acima do saldo, data futura, livro velho.
func TestPaymentRejectedThroughService(t *testing.T) {
	h, v := tenSeatContract(t)
	if _, err := h.pay(t, v, "2026-02-20", 480_001, "2026-02", "2026-03"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("acima: %v", err)
	}
	if _, err := h.pay(t, v, "2026-02-21", 1, "2026-02"); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("futuro: %v", err)
	}
	if _, err := h.pay(t, v, "2026-02-20", 1, "2026-02"); err != nil {
		t.Fatal(err)
	}
	// Segundo operador com a tela aberta antes do primeiro pagamento: 409.
	if _, err := h.pay(t, v, "2026-02-20", 1, "2026-02"); lessonplan.CodeOf(err) != lessonplan.CodeVersionConflict {
		t.Fatalf("livro velho: %v", err)
	}
	if _, err := h.svc.RegisterPayment(h.ctx, "sch_x", backoffice.PaymentRequest{}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("escola inexistente: %v", err)
	}
}

// T-09: isenção com motivo; sem motivo; estorno do ajuste.
func TestAdjustmentThroughService(t *testing.T) {
	h, v := tenSeatContract(t)
	feb := chargeOf(t, v, "2026-02")
	if _, err := h.svc.AddAdjustment(h.ctx, "sch_a", feb.ID, 240_000, " ", v.LedgerVersion); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem motivo: %v", err)
	}
	v, err := h.svc.AddAdjustment(h.ctx, "sch_a", feb.ID, 240_000, "piloto: 1º mês grátis", v.LedgerVersion)
	if err != nil {
		t.Fatal(err)
	}
	if ch := chargeOf(t, v, "2026-02"); ch.Status != contract.ChargeWaived || v.Finance != contract.FinanceOK {
		t.Fatalf("isenta: %+v %s", ch, v.Finance)
	}
	v, err = h.svc.ReverseEntry(h.ctx, "sch_a", contract.EntryAdjustment, v.Entries[0].ID, v.LedgerVersion)
	if err != nil {
		t.Fatal(err)
	}
	if ch := chargeOf(t, v, "2026-02"); ch.Status != contract.ChargeOverdue {
		t.Fatalf("estorno do ajuste: %+v", ch)
	}
	if h.audit(t, operator.ActionAdjustment) != 1 || h.audit(t, operator.ActionAdjustReverse) != 1 {
		t.Fatal("auditoria")
	}
}

// T-12: preço muda em maio, vale a partir de junho; junho pago fica.
func TestEditRepricesFromMonth(t *testing.T) {
	h, v := tenSeatContract(t)
	h.clock.T = time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)
	v, err := h.pay(t, v, "2026-05-02", 240_000, "2026-06")
	if err != nil {
		t.Fatal(err)
	}
	twelve := 12
	_, plan, err := h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Teachers: &twelve}, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Kept) != 1 || len(plan.Update) != 7 {
		t.Fatalf("prévia: %d mantidas, %d recalculadas", len(plan.Kept), len(plan.Update))
	}
	if after, _ := h.svc.SchoolContract(h.ctx, "sch_a"); after.Current.Version != 1 {
		t.Fatal("prévia não grava")
	}
	if _, _, err := h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Teachers: &twelve}, "2026-04", false); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("mês passado: %v", err)
	}
	v, _, err = h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{Teachers: &twelve}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	jun, jul, may := chargeOf(t, v, "2026-06"), chargeOf(t, v, "2026-07"), chargeOf(t, v, "2026-05")
	// Só junho (pago) leva a marca; maio é anterior ao mês escolhido e não
	// foi "mantido" (achado do QA, TC-06).
	if jun.AmountCents != 240_000 || !jun.PreviousPrice || jul.AmountCents != 288_000 || jul.PreviousPrice || may.AmountCents != 240_000 || may.PreviousPrice {
		t.Fatalf("jun %+v / jul %+v / mai %+v", jun, jul, may)
	}
}

// T-13: estender cria meses; encurtar com mês pago barra.
func TestEditEndsOn(t *testing.T) {
	h, v := tenSeatContract(t)
	longer := "2027-05-14"
	v, _, err := h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{EndsOn: &longer}, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Charges) != 15 {
		t.Fatalf("15 mensalidades, veio %d", len(v.Charges))
	}
	if v, err = h.pay(t, v, "2026-02-20", 240_000, "2026-12"); err != nil {
		t.Fatal(err)
	}
	shorter := "2026-11-14"
	if _, _, err := h.svc.UpdateContract(h.ctx, "sch_a", v.Current.Version, contract.Edit{EndsOn: &shorter}, "", false); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("dezembro pago barra: %v", err)
	}
}

// T-14: encerrar cancela as futuras; escola sem contrato; números da escola ficam.
func TestEndContract(t *testing.T) {
	h, v := tenSeatContract(t)
	h.clock.T = time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	if _, err := h.svc.EndContract(h.ctx, "sch_a", v.Current.Version, contract.EndInput{EndedOn: "2026-09-10"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem motivo: %v", err)
	}
	ended, err := h.svc.EndContract(h.ctx, "sch_a", v.Current.Version, contract.EndInput{EndedOn: "2026-09-10", Reason: "escola fechou"})
	if err != nil {
		t.Fatal(err)
	}
	if ended.Current != nil {
		t.Fatal("sem contrato vigente")
	}
	cancelled := 0
	for _, ch := range ended.Charges {
		if ch.Status == contract.ChargeCancelled {
			cancelled++
		}
	}
	if cancelled != 4 || ended.Finance != contract.FinanceOverdue {
		t.Fatalf("out a jan canceladas (%d); fev a set seguem devidas: %s", cancelled, ended.Finance)
	}
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	if sc.TeacherLimit != 10 || sc.TeacherCredits != 200 {
		t.Fatalf("números da escola ficam: %d %d", sc.TeacherLimit, sc.TeacherCredits)
	}
	if ended.Versions[0].Status != contract.StatusEnded || ended.Versions[0].EndReason != "escola fechou" {
		t.Fatalf("versão: %+v", ended.Versions[0])
	}
	if h.audit(t, operator.ActionContractEnd) != 1 {
		t.Fatal("auditoria")
	}
	// Lista de escolas: a dívida aparece mesmo sem contrato.
	list, _ := h.svc.ListSchoolStats(h.ctx)
	if list[0].Billing == nil || list[0].Billing.Finance != contract.FinanceOverdue {
		t.Fatalf("lista: %+v", list[0].Billing)
	}
}

// T-15: renovar só vencendo; contrato novo com cronograma; anterior renovado.
func TestRenewContract(t *testing.T) {
	h, v := tenSeatContract(t)
	if _, err := h.svc.RenewContract(h.ctx, "sch_a", v.Current.Version, contract.RenewInput{}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("longe do fim: %v", err)
	}
	h.clock.T = time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)
	v, _ = h.svc.SchoolContract(h.ctx, "sch_a")
	if !v.CanRenew {
		t.Fatal("vencendo em 30 dias")
	}
	twelve := 12
	n, err := h.svc.RenewContract(h.ctx, "sch_a", v.Current.Version, contract.RenewInput{Edit: contract.Edit{Teachers: &twelve}})
	if err != nil {
		t.Fatal(err)
	}
	if n.Current.StartsOn != "2027-02-15" || n.Current.RenewedFrom != v.Current.ID || n.Current.ID == v.Current.ID {
		t.Fatalf("novo: %+v", n.Current)
	}
	if len(n.Charges) != 24 {
		t.Fatalf("12 antigas + 12 novas, veio %d", len(n.Charges))
	}
	sc, _ := h.repo.FindSchool(h.ctx, "sch_a")
	if sc.TeacherLimit != 12 {
		t.Fatalf("vagas já valem: %d", sc.TeacherLimit)
	}
	if h.audit(t, operator.ActionContractRenew) != 1 {
		t.Fatal("auditoria")
	}
}

// T-17 (serviço): o aviso só com 5 dias de atraso, sem valores.
func TestOverdueNotice(t *testing.T) {
	h, _ := tenSeatContract(t) // fevereiro vence 15/02; hoje 20/02
	id, due, ok, err := h.svc.OverdueNotice(h.ctx, "sch_a")
	if err != nil || !ok || due != "2026-02-15" || id == "" {
		t.Fatalf("aviso: %s %s %v %v", id, due, ok, err)
	}
	h.clock.T = time.Date(2026, 2, 19, 12, 0, 0, 0, time.UTC)
	if _, _, ok, _ := h.svc.OverdueNotice(h.ctx, "sch_a"); ok {
		t.Fatal("4 dias: sem aviso")
	}
}

// T-23: contrato gravado pela regra antiga (só meses passados) ganha os
// meses que faltam na leitura; as existentes não mudam.
func TestLegacyContractGetsMissingCharges(t *testing.T) {
	h, v := tenSeatContract(t)
	all, _ := h.repo.ListCharges(h.ctx, "sch_a")
	h2 := newContractHarness(t, h.clock.T)
	cur := *v.Current
	if err := h2.repo.InsertContract(h2.ctx, &cur); err != nil {
		t.Fatal(err)
	}
	old := all[0]
	old.AmountCents = 1 // valor antigo gravado
	if err := h2.repo.EnsureCharges(h2.ctx, []contract.Charge{old}); err != nil {
		t.Fatal(err)
	}
	got, err := h2.svc.SchoolContract(h2.ctx, "sch_a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Charges) != 12 || got.Charges[0].AmountCents != 1 {
		t.Fatalf("legado: %d, primeira %d", len(got.Charges), got.Charges[0].AmountCents)
	}
}

// Financeiro e painel: totais do mês, vencido e previsto em 3 meses.
func TestBillingTotals(t *testing.T) {
	h, v := tenSeatContract(t)
	if _, err := h.pay(t, v, "2026-02-20", 100_000, "2026-02"); err != nil {
		t.Fatal(err)
	}
	list, totals, err := h.svc.Billing(h.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 12 || list[0].SchoolName != "Escola A" || list[0].LedgerVersion != 1 {
		t.Fatalf("lista: %d %+v", len(list), list[0])
	}
	if totals.DueMonthCents != 240_000 || totals.PaidMonthCents != 100_000 || totals.OverdueCents != 140_000 ||
		totals.ForecastCents != 3*240_000 || totals.Contracts != 1 {
		t.Fatalf("totais: %+v", totals)
	}
}
