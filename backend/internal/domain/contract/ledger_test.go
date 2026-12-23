package contract

import (
	"math/rand"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

var now = time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)

// contrato de V-01: 10 vagas × R$ 240, início 15/02/2026, vencimento dia 10.
func hundredStudents(t *testing.T) Contract {
	t.Helper()
	c, err := FromProposal(perStudent(100), "sch_a", "2026-02-15", 10, "2026-02-01")
	if err != nil {
		t.Fatal(err)
	}
	c.ID = "ctr_1"
	return c
}

// livro com lançamentos numerados em sequência.
type ledger struct {
	charges []Charge
	entries []Entry
}

func (l *ledger) book(today string) Book { return NewBook(l.charges, l.entries, today) }

func (l *ledger) pay(t *testing.T, today string, amount int64, ids ...string) (Entry, error) {
	t.Helper()
	b := l.book(today)
	alloc, err := b.Allocate(PaymentInput{PaidOn: today, AmountCents: amount, ChargeIDs: ids})
	if err != nil {
		return Entry{}, err
	}
	e := Entry{ID: "pay_" + string(rune('a'+len(l.entries))), Seq: b.Version + 1, Kind: EntryPayment, On: today,
		AmountCents: amount, Allocations: alloc}
	l.entries = append(l.entries, e)
	return e, nil
}

func (l *ledger) adjust(t *testing.T, today, chargeID string, amount int64) (Entry, error) {
	t.Helper()
	b := l.book(today)
	if err := b.CheckAdjustment(chargeID, amount, "piloto"); err != nil {
		return Entry{}, err
	}
	e := Entry{ID: "adj_" + string(rune('a'+len(l.entries))), Seq: b.Version + 1, Kind: EntryAdjustment,
		AmountCents: amount, ChargeID: chargeID, Note: "piloto"}
	l.entries = append(l.entries, e)
	return e, nil
}

func (l *ledger) reverse(t *testing.T, today string, target Entry) error {
	t.Helper()
	b := l.book(today)
	if _, err := b.CheckReversal(target.Kind, target.ID); err != nil {
		return err
	}
	l.entries = append(l.entries, Entry{ID: "rev_" + target.ID, Seq: b.Version + 1, Kind: EntryReversal, TargetID: target.ID})
	return nil
}

func TestScheduleWholeTerm(t *testing.T) {
	c := hundredStudents(t)
	ch := c.Schedule(now)
	if len(ch) != 12 {
		t.Fatalf("12 mensalidades, veio %d", len(ch))
	}
	if ch[0].Period != "2026-02" || ch[0].DueOn != "2026-02-15" || ch[0].AmountCents != 240_000 {
		t.Fatalf("primeira (vence no início, não antes): %+v", ch[0])
	}
	if ch[1].DueOn != "2026-03-10" || ch[11].Period != "2027-01" || ch[11].ContractVersion != 1 {
		t.Fatalf("demais: %+v / %+v", ch[1], ch[11])
	}
	if ch[0].ID != "ctr_1:2026-02" {
		t.Fatalf("id: %s", ch[0].ID)
	}
}

func TestScheduleAnnualAndLong(t *testing.T) {
	c := hundredStudents(t)
	c.EndsOn = "2028-02-14" // 24 meses, tocando 25 meses do calendário
	if got := len(c.Schedule(now)); got != 24 {
		t.Fatalf("24 meses de vigência: 24 mensalidades, veio %d", got)
	}
	c.EndsOn = "2026-11-30" // 9 meses e meio: o mês incompleto conta
	if got := len(c.Schedule(now)); got != 10 {
		t.Fatalf("9,5 meses: 10, veio %d", got)
	}
	c.StartsOn, c.EndsOn = "2026-01-31", "2027-01-30"
	if got := len(c.Schedule(now)); got != 12 {
		t.Fatalf("do dia 31: 12, veio %d", got)
	}
	c.StartsOn, c.EndsOn = "2026-02-15", "2028-02-14"
	c.AnnualCents = 2_000_000
	ch := c.Schedule(now)
	if len(ch) != 2 || ch[0].AmountCents != 2_000_000 || ch[1].Period != "2027-02" {
		t.Fatalf("anual: uma por ciclo de 12 meses: %+v", ch)
	}
}

func TestPaymentExactAndPartial(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	feb := "ctr_1:2026-02"

	b := l.book("2026-02-20")
	if st, _ := b.State(feb); st.Status != ChargeOverdue || b.Finance(true) != FinanceOverdue {
		t.Fatalf("fevereiro vencida: %+v", st)
	}
	// Parcial depois do vencimento: vencida, parcial, saldo R$ 1.400.
	if _, err := l.pay(t, "2026-02-20", 100_000, feb); err != nil {
		t.Fatal(err)
	}
	st, _ := l.book("2026-02-20").State(feb)
	if st.Status != ChargeOverdue || !st.Partial || st.BalanceCents != 140_000 {
		t.Fatalf("parcial: %+v", st)
	}
	// Quita o resto: paga, escola em dia.
	if _, err := l.pay(t, "2026-02-21", 140_000, feb); err != nil {
		t.Fatal(err)
	}
	b = l.book("2026-02-21")
	if st, _ := b.State(feb); st.Status != ChargePaid || st.Partial || st.BalanceCents != 0 {
		t.Fatalf("paga: %+v", st)
	}
	if b.Finance(true) != FinanceOK {
		t.Fatal("em dia")
	}
	// Mês futuro sem pagamento não põe em atraso.
	if st, _ := b.State("ctr_1:2026-03"); st.Status != ChargeDue {
		t.Fatalf("março a vencer: %+v", st)
	}
}

func TestPaymentSeveralMonthsInOrder(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	// Fora de ordem: aloca fev → mar → abr.
	e, err := l.pay(t, "2026-03-05", 720_000, "ctr_1:2026-04", "ctr_1:2026-02", "ctr_1:2026-03")
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Allocations) != 3 || e.Allocations[0].ChargeID != "ctr_1:2026-02" || e.Allocations[2].ChargeID != "ctr_1:2026-04" {
		t.Fatalf("ordem: %+v", e.Allocations)
	}
	b := l.book("2026-03-05")
	for _, id := range []string{"ctr_1:2026-02", "ctr_1:2026-03", "ctr_1:2026-04"} {
		if st, _ := b.State(id); st.Status != ChargePaid {
			t.Fatalf("%s paga (abril adiantado): %+v", id, st)
		}
	}
	// Parcial reparte do mais antigo: maio inteiro, junho com R$ 1.000.
	e, err = l.pay(t, "2026-03-05", 340_000, "ctr_1:2026-06", "ctr_1:2026-05")
	if err != nil {
		t.Fatal(err)
	}
	if e.Allocations[0].Cents != 240_000 || e.Allocations[1].Cents != 100_000 {
		t.Fatalf("parcial: %+v", e.Allocations)
	}
}

func TestPaymentRejected(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	feb, mar := "ctr_1:2026-02", "ctr_1:2026-03"
	b := l.book("2026-03-05")
	cases := []struct {
		name string
		in   PaymentInput
		code lessonplan.Code
	}{
		{"acima do saldo", PaymentInput{PaidOn: "2026-03-05", AmountCents: 480_001, ChargeIDs: []string{feb, mar}}, lessonplan.CodeValidation},
		{"data futura", PaymentInput{PaidOn: "2026-03-06", AmountCents: 1, ChargeIDs: []string{feb}}, lessonplan.CodeValidation},
		{"data inválida", PaymentInput{PaidOn: "05/03/2026", AmountCents: 1, ChargeIDs: []string{feb}}, lessonplan.CodeValidation},
		{"valor zero", PaymentInput{PaidOn: "2026-03-05", AmountCents: 0, ChargeIDs: []string{feb}}, lessonplan.CodeValidation},
		{"sem mensalidade", PaymentInput{PaidOn: "2026-03-05", AmountCents: 1}, lessonplan.CodeValidation},
		{"de outro contrato", PaymentInput{PaidOn: "2026-03-05", AmountCents: 1, ChargeIDs: []string{"ctr_x:2026-02"}}, lessonplan.CodeNotFound},
	}
	for _, tc := range cases {
		if _, err := b.Allocate(tc.in); lessonplan.CodeOf(err) != tc.code {
			t.Errorf("%s: esperava %s, veio %v", tc.name, tc.code, err)
		}
	}
	// Exatamente o saldo passa.
	if _, err := b.Allocate(PaymentInput{PaidOn: "2026-03-05", AmountCents: 480_000, ChargeIDs: []string{feb, mar}}); err != nil {
		t.Fatal(err)
	}
	// Cancelada não recebe.
	l.charges[0].CancelledOn = "2026-03-01"
	if _, err := l.book("2026-03-05").Allocate(PaymentInput{PaidOn: "2026-03-05", AmountCents: 1, ChargeIDs: []string{feb}}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("cancelada: %v", err)
	}
}

func TestAdjustmentAndReversal(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	feb := "ctr_1:2026-02"
	if err := l.book("2026-03-01").CheckAdjustment(feb, 10, " "); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem motivo: %v", err)
	}
	if _, err := l.adjust(t, "2026-03-01", feb, 240_001); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("maior que o saldo: %v", err)
	}
	adj, err := l.adjust(t, "2026-03-01", feb, 240_000)
	if err != nil {
		t.Fatal(err)
	}
	b := l.book("2026-03-01")
	if st, _ := b.State(feb); st.Status != ChargeWaived || st.BalanceCents != 0 || b.Finance(true) != FinanceOK {
		t.Fatalf("isenta: %+v", st)
	}
	if err := l.reverse(t, "2026-03-01", adj); err != nil {
		t.Fatal(err)
	}
	if st, _ := l.book("2026-03-01").State(feb); st.Status != ChargeOverdue || st.Moved {
		t.Fatalf("estorno do ajuste volta a vencida: %+v", st)
	}
	if err := l.reverse(t, "2026-03-01", adj); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("estorno duplo: %v", err)
	}
	// Ajuste parcial + pagamento do resto: paga; estornar o pagamento volta o saldo.
	if _, err := l.adjust(t, "2026-03-01", feb, 40_000); err != nil {
		t.Fatal(err)
	}
	pay, err := l.pay(t, "2026-03-01", 200_000, feb)
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := l.book("2026-03-01").State(feb); st.Status != ChargePaid {
		t.Fatalf("paga com desconto: %+v", st)
	}
	if err := l.reverse(t, "2026-03-01", pay); err != nil {
		t.Fatal(err)
	}
	if st, _ := l.book("2026-03-01").State(feb); st.BalanceCents != 200_000 || st.Status != ChargeOverdue {
		t.Fatalf("estorno do pagamento: %+v", st)
	}
	if _, err := l.book("2026-03-01").CheckReversal(EntryPayment, "nao_existe"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("estorno inexistente: %v", err)
	}
}

func TestNoticeAfterFiveDays(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	// Fevereiro (vence 15/02) é a mais antiga.
	st, ok := l.book("2026-03-14").OldestOverdue()
	if !ok || st.Period != "2026-02" {
		t.Fatalf("mais antiga: %+v", st)
	}
	if _, ok := l.book("2026-02-19").NoticeDue(); ok {
		t.Fatal("fevereiro com 4 dias: sem aviso")
	}
	if st, ok := l.book("2026-02-20").NoticeDue(); !ok || st.Period != "2026-02" {
		t.Fatal("fevereiro com 5 dias: aviso")
	}
}

func TestPlanEditRepricesFutureWithoutMovement(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	if _, err := l.pay(t, "2026-05-02", 240_000, "ctr_1:2026-06"); err != nil { // junho adiantado
		t.Fatal(err)
	}
	twelve := 120
	next, err := c.Apply(Edit{Students: &twelve})
	if err != nil {
		t.Fatal(err)
	}
	p := l.book("2026-05-02").PlanEdit(next, "2026-06", "2026-05-02", now)
	if len(p.Kept) != 1 || p.Kept[0].Period != "2026-06" || !p.Kept[0].PriceKept {
		t.Fatalf("junho pago fica: %+v", p.Kept)
	}
	if len(p.Update) != 7 || p.Update[0].Period != "2026-07" || p.Update[0].AmountCents != 288_000 || p.Update[0].ContractVersion != 2 {
		t.Fatalf("julho a janeiro recalculados: %d %+v", len(p.Update), p.Update)
	}
	if len(p.Added)+len(p.Cancel)+len(p.Blocked) != 0 {
		t.Fatalf("sem mudança de fim: %+v", p)
	}
}

func TestPlanEditEndsOn(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	longer := "2027-04-14"
	next, _ := c.Apply(Edit{EndsOn: &longer})
	p := l.book("2026-03-01").PlanEdit(next, "2026-04", "2026-03-01", now)
	if len(p.Added) != 2 || p.Added[0].Period != "2027-02" || p.Added[1].Period != "2027-03" {
		t.Fatalf("estender: %+v", p.Added)
	}
	// Encurtar com dezembro pago adiantado: barra.
	if _, err := l.pay(t, "2026-03-01", 240_000, "ctr_1:2026-12"); err != nil {
		t.Fatal(err)
	}
	shorter := "2026-11-14"
	next, _ = c.Apply(Edit{EndsOn: &shorter})
	p = l.book("2026-03-01").PlanEdit(next, "2026-04", "2026-03-01", now)
	// 15/02 a 14/11: 9 mensalidades (fev a out); saem nov, dez, jan.
	if len(p.Blocked) != 1 || p.Blocked[0].Period != "2026-12" || len(p.Cancel) != 2 || p.Cancel[0].Period != "2026-11" {
		t.Fatalf("encurtar: %+v", p)
	}
	// Mensalidade cancelada volta ao estender de novo.
	l.charges[11].CancelledOn = "2026-03-01"
	next, _ = c.Apply(Edit{})
	p = l.book("2026-03-01").PlanEdit(next, "2026-04", "2026-03-01", now)
	if len(p.Update) != 1 || p.Update[0].Period != "2027-01" || p.Update[0].Cancelled() {
		t.Fatalf("volta: %+v", p.Update)
	}
}

func TestPlanEnd(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	cancel, err := l.book("2026-09-10").PlanEnd(c, EndInput{EndedOn: "2026-09-10", Reason: "escola fechou"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cancel) != 4 || cancel[0].Period != "2026-10" || cancel[0].CancelledOn != "2026-09-10" {
		t.Fatalf("out a jan canceladas: %+v", cancel)
	}
	if _, err := l.book("2026-09-10").PlanEnd(c, EndInput{EndedOn: "2026-09-10"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("sem motivo: %v", err)
	}
	if _, err := l.book("2026-09-10").PlanEnd(c, EndInput{EndedOn: "2027-03-01", Reason: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("depois do fim: %v", err)
	}
	// Data futura: é editar o fim, não encerrar (achado do QA, TC-09).
	if _, err := l.book("2026-09-10").PlanEnd(c, EndInput{EndedOn: "2026-09-11", Reason: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("data futura: %v", err)
	}
	if _, err := l.pay(t, "2026-09-10", 240_000, "ctr_1:2026-10"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.book("2026-09-10").PlanEnd(c, EndInput{EndedOn: "2026-09-10", Reason: "x"}); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("outubro pago barra: %v", err)
	}
	// Cancelada não conta como atraso nem como saldo.
	l.charges[0].CancelledOn = "2026-02-01"
	if st, _ := l.book("2026-09-10").State("ctr_1:2026-02"); st.Status != ChargeCancelled || st.BalanceCents != 0 {
		t.Fatalf("cancelada: %+v", st)
	}
}

func TestRenew(t *testing.T) {
	c := hundredStudents(t) // fim 2027-02-14
	if c.CanRenew("2026-12-01") || !c.CanRenew("2027-01-20") || !c.CanRenew("2027-03-01") {
		t.Fatal("renovar só vencido ou vencendo em 30 dias")
	}
	twelve := 120
	n, err := c.Renew(RenewInput{Edit: Edit{Students: &twelve}})
	if err != nil {
		t.Fatal(err)
	}
	if n.StartsOn != "2027-02-15" || n.EndsOn != "2028-02-14" || n.Version != 1 || n.RenewedFrom != "ctr_1" || n.MonthlyCents != 288_000 {
		t.Fatalf("renovado: %+v", n)
	}
	if _, err := c.Renew(RenewInput{Months: 61}); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("meses: %v", err)
	}
}

func TestFinanceWithoutContractButDebt(t *testing.T) {
	c := hundredStudents(t)
	l := &ledger{charges: c.Schedule(now)}
	if l.book("2026-03-20").Finance(false) != FinanceOverdue {
		t.Fatal("contrato encerrado com dívida: em atraso")
	}
	if NewBook(nil, nil, "2026-03-20").Finance(false) != FinanceNoContract {
		t.Fatal("sem contrato")
	}
}

func TestFormatBRL(t *testing.T) {
	for in, want := range map[int64]string{0: "R$ 0,00", 5: "R$ 0,05", 240_000: "R$ 2.400,00", 123_456_789: "R$ 1.234.567,89", -150: "-R$ 1,50"} {
		if got := FormatBRL(in); got != want {
			t.Errorf("%d: %s", in, got)
		}
	}
}

// T-25: nenhuma sequência de pagamentos, ajustes e estornos deixa saldo
// negativo, mensalidade paga com saldo, ou vencida sem saldo.
func TestLedgerInvariantRandom(t *testing.T) {
	r := rand.New(rand.NewSource(26))
	for round := 0; round < 300; round++ {
		c := hundredStudents(t)
		l := &ledger{charges: c.Schedule(now)}
		today := "2026-07-01"
		for step := 0; step < 25; step++ {
			ids := []string{}
			for i := 0; i < 1+r.Intn(3); i++ {
				ids = append(ids, l.charges[r.Intn(len(l.charges))].ID)
			}
			switch r.Intn(5) {
			case 0, 1:
				_, _ = l.pay(t, today, int64(1+r.Intn(500_000)), ids...)
			case 2:
				_, _ = l.adjust(t, today, ids[0], int64(1+r.Intn(250_000)))
			case 3:
				if len(l.entries) > 0 {
					_ = l.reverse(t, today, l.entries[r.Intn(len(l.entries))])
				}
			case 4:
				i := r.Intn(len(l.charges))
				if st, _ := l.book(today).State(l.charges[i].ID); !st.Moved {
					l.charges[i].CancelledOn = today
				}
			}
			for _, st := range l.book(today).States {
				switch {
				case st.BalanceCents < 0:
					t.Fatalf("saldo negativo: %+v", st)
				case st.Status == ChargePaid && st.BalanceCents != 0:
					t.Fatalf("paga com saldo: %+v", st)
				case st.Status == ChargeOverdue && st.BalanceCents == 0:
					t.Fatalf("vencida sem saldo: %+v", st)
				case st.Cancelled() && st.Moved:
					t.Fatalf("cancelada com movimento: %+v", st)
				}
			}
		}
	}
}

// DIDAX-COM-005 §8: a renovação mantém o responsável, mas não leva comissão.
func TestRenewHasNoCommission(t *testing.T) {
	c := hundredStudents(t)
	c.SalesRep, c.CommissionPct, c.CommissionMonths = "Ana", 10, 12
	n, err := c.Renew(RenewInput{})
	if err != nil {
		t.Fatal(err)
	}
	if n.CommissionPct != 0 || n.CommissionMonths != 0 || n.SalesRep != "Ana" {
		t.Fatalf("renovação: %+v", n)
	}
}
