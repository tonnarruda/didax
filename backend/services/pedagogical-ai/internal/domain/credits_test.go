package domain

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

var t0 = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func kindOf(t *testing.T, err error, k errs.Kind, msg string) {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != k || (msg != "" && e.Message != msg) {
		t.Fatalf("erro = %v, quero %v %q", err, k, msg)
	}
}

func fields(t *testing.T, err error) []string {
	t.Helper()
	e, ok := errs.As(err)
	if !ok || e.Kind != errs.Invalid {
		t.Fatalf("erro = %v, quero Invalid", err)
	}
	var out []string
	for _, d := range e.Details {
		out = append(out, d.Field+":"+d.Reason)
	}
	return out
}

// BR-40, D-29: custos da main e versão.
func TestCreditTable(t *testing.T) {
	want := map[Action]int{ActionClarify: 1, ActionGenerateLesson: 6, ActionGenerateAnnual: 7, ActionTransform: 1, ActionAdapt: 1}
	for a, c := range want {
		if got, err := Cost(a); err != nil || got != c || !a.Valid() {
			t.Errorf("%s = %d %v", a, got, err)
		}
	}
	if len(creditTable) != len(want) {
		t.Fatalf("tabela tem %d ações", len(creditTable))
	}
	_, err := Cost("QUIZ")
	kindOf(t, err, errs.Internal, "")
	if Action("QUIZ").Valid() || CreditTableVersion != "2026-12-v1" {
		t.Fatal("ação desconhecida ou versão")
	}
}

// §2: mês civil em Brasília, não em UTC.
func TestPeriodSaoPaulo(t *testing.T) {
	cases := map[time.Time]string{
		time.Date(2027, 1, 1, 2, 59, 0, 0, time.UTC): "2026-12", // 31/12 23h59 em Brasília
		time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC):  "2027-01",
		t0: "2026-12",
	}
	for at, want := range cases {
		if got := Period(at); got != want {
			t.Errorf("%s → %s, quero %s", at, got, want)
		}
	}
}

func wallet(t *testing.T, allowance int) Wallet {
	t.Helper()
	w, err := NewWallet("w1", "s1", allowance, t0)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// FR-57.
func TestNewWallet(t *testing.T) {
	w := wallet(t, 600)
	want := Wallet{ID: "w1", SchoolID: "s1", Period: "2026-12", MonthlyAllowance: 600, MonthlyRemaining: 600, CreatedAt: t0, UpdatedAt: t0}
	if !reflect.DeepEqual(w, want) || w.Available() != 600 || w.Reserved() != 0 {
		t.Fatalf("= %+v", w)
	}
	for _, bad := range []int{-1, MaxMonthlyAllowance + 1} {
		_, err := NewWallet("w", "s", bad, t0)
		kindOf(t, err, errs.Invalid, "")
	}
	if w0, err := NewWallet("w", "s", 0, t0); err != nil || w0.Available() != 0 {
		t.Fatal("cota zero deve ser aceita (escola sem IA negociada)")
	}
}

// BR-42, AC-60, AC-61: cota antes dos extras; sem saldo para o custo inteiro, 402 e nada muda.
func TestReserve(t *testing.T) {
	w := wallet(t, 3)
	w.ExtraCredits = 10
	later := t0.Add(time.Minute)
	r, err := w.Reserve("op1", ActionGenerateLesson, later)
	if err != nil {
		t.Fatal(err)
	}
	if r != (Reservation{OperationID: "op1", Action: ActionGenerateLesson, Monthly: 3, Extra: 3, Period: "2026-12", At: later}) || r.Total() != 6 {
		t.Fatalf("reserva = %+v", r)
	}
	if w.MonthlyRemaining != 0 || w.ExtraCredits != 7 || w.Reserved() != 6 || w.Available() != 7 || !w.UpdatedAt.Equal(later) {
		t.Fatalf("carteira = %+v", w)
	}
	// Mesma operação de novo.
	_, err = w.Reserve("op1", ActionClarify, later)
	kindOf(t, err, errs.Conflict, "")
	// Só extras.
	if r, _ := w.Reserve("op2", ActionClarify, later); r.Monthly != 0 || r.Extra != 1 {
		t.Fatalf("só extras = %+v", r)
	}
	// Sem saldo para o custo inteiro: 402 e nada muda.
	before := w
	before.Reservations = append([]Reservation(nil), w.Reservations...)
	_, err = w.Reserve("op3", ActionGenerateAnnual, later) // 7 > 6
	kindOf(t, err, errs.PaymentRequired, MsgInsufficient)
	if !reflect.DeepEqual(w, before) {
		t.Fatalf("402 mexeu na carteira: %+v", w)
	}
	// AC-60: 5 créditos não pagam um plano de 6.
	w5 := wallet(t, 5)
	_, err = w5.Reserve("x", ActionGenerateLesson, t0)
	kindOf(t, err, errs.PaymentRequired, MsgInsufficient)
	// Exatamente o custo: passa e zera.
	w6 := wallet(t, 6)
	if _, err := w6.Reserve("x", ActionGenerateLesson, t0); err != nil || w6.Available() != 0 {
		t.Fatalf("custo exato: %v %+v", err, w6)
	}
	_, err = w6.Reserve("y", "QUIZ", t0)
	kindOf(t, err, errs.Internal, "")
	_, err = w6.Reserve("", ActionClarify, t0)
	kindOf(t, err, errs.Internal, "")
}

// BR-43: confirmar retira sem devolver; devolver volta para a origem.
func TestConfirmAndRelease(t *testing.T) {
	w := wallet(t, 3)
	w.ExtraCredits = 10
	_, _ = w.Reserve("op1", ActionGenerateLesson, t0)
	_, _ = w.Reserve("op2", ActionTransform, t0)
	r, err := w.Confirm("op1", t0)
	if err != nil || r.OperationID != "op1" || w.Reserved() != 1 || w.Available() != 6 {
		t.Fatalf("confirmar: %+v %v %+v", r, err, w)
	}
	_, err = w.Confirm("op1", t0)
	kindOf(t, err, errs.NotFound, "")
	r, back, err := w.Release("op2", t0)
	if err != nil || back != 0 || r.Extra != 1 || w.ExtraCredits != 7 || w.Reserved() != 0 {
		t.Fatalf("devolver extra: %+v %d %v %+v", r, back, err, w)
	}
	_, _, err = w.Release("op2", t0)
	kindOf(t, err, errs.NotFound, "")

	// Devolução da cota no mesmo mês.
	w2 := wallet(t, 10)
	_, _ = w2.Reserve("a", ActionGenerateLesson, t0)
	if _, back, _ := w2.Release("a", t0); back != 6 || w2.MonthlyRemaining != 10 {
		t.Fatalf("cota de volta: %d %+v", back, w2)
	}
	// Ordem das reservas preservada ao retirar do meio.
	w3 := wallet(t, 10)
	for _, id := range []string{"a", "b", "c"} {
		_, _ = w3.Reserve(id, ActionClarify, t0)
	}
	_, _ = w3.Confirm("b", t0)
	if len(w3.Reservations) != 2 || w3.Reservations[0].OperationID != "a" || w3.Reservations[1].OperationID != "c" {
		t.Fatalf("reservas = %+v", w3.Reservations)
	}
}

// AC-65, BR-44: virada do mês renova a cota, mantém os extras, e cota de mês vencido não volta.
func TestRollover(t *testing.T) {
	w := wallet(t, 600)
	w.ExtraCredits = 50
	_, _ = w.Reserve("velha", ActionGenerateLesson, t0) // 6 da cota de dezembro
	_, _ = w.Reserve("outra", ActionClarify, t0)
	w.MonthlyRemaining = 100 // gastou ao longo do mês
	if p := w.Rollover(t0.Add(time.Hour)); p != "" {
		t.Fatal("renovou no mesmo mês")
	}
	jan := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	if p := w.Rollover(jan); p != "2027-01" || w.MonthlyRemaining != 600 || w.ExtraCredits != 50 || w.Period != "2027-01" || !w.UpdatedAt.Equal(jan) {
		t.Fatalf("renovação: %q %+v", p, w)
	}
	if p := w.Rollover(jan); p != "" {
		t.Fatal("renovou duas vezes")
	}
	// Reserva de dezembro devolvida em janeiro: a cota não volta (morreu com o mês).
	if _, back, err := w.Release("velha", jan); err != nil || back != 0 || w.MonthlyRemaining != 600 {
		t.Fatalf("devolução de mês vencido: %d %v %+v", back, err, w)
	}
	// Reservar já em janeiro sem renovar antes à mão: Reserve renova sozinha.
	w2 := wallet(t, 10)
	w2.MonthlyRemaining = 0
	if r, err := w2.Reserve("x", ActionGenerateLesson, jan); err != nil || r.Period != "2027-01" || r.Monthly != 6 {
		t.Fatalf("reserva na virada: %+v %v", r, err)
	}
}

// FR-61: concessão de extras.
func TestGrant(t *testing.T) {
	w := wallet(t, 0)
	reason, err := w.Grant(100, "  pacote   de   setembro ", t0)
	if err != nil || reason != "pacote de setembro" || w.ExtraCredits != 100 || w.Available() != 100 {
		t.Fatalf("= %q %v %+v", reason, err, w)
	}
	_, err = w.Grant(0, "", t0)
	if got := fields(t, err); !reflect.DeepEqual(got, []string{"credits:out_of_range", "reason:required"}) {
		t.Fatalf("= %v", got)
	}
	_, err = w.Grant(MaxGrant+1, "ok", t0)
	if got := fields(t, err); !reflect.DeepEqual(got, []string{"credits:out_of_range", "reason:too_short"}) {
		t.Fatalf("= %v", got)
	}
	_, err = w.Grant(1, strings.Repeat("é", MaxGrantReason+1), t0)
	if got := fields(t, err); !reflect.DeepEqual(got, []string{"reason:too_long"}) {
		t.Fatalf("= %v", got)
	}
	if _, err := w.Grant(MaxGrant, strings.Repeat("é", MaxGrantReason), t0); err != nil || w.ExtraCredits != 100+MaxGrant {
		t.Fatalf("limites: %v %+v", err, w)
	}
}

// FR-58, AC-77: aumento vale já; redução só no mês seguinte.
func TestSetAllowance(t *testing.T) {
	w := wallet(t, 600)
	w.MonthlyRemaining = 400
	if changed, err := w.SetAllowance(720, t0); err != nil || !changed || w.MonthlyAllowance != 720 || w.MonthlyRemaining != 520 {
		t.Fatalf("aumento: %v %v %+v", changed, err, w)
	}
	if changed, _ := w.SetAllowance(720, t0); changed {
		t.Fatal("mesmo valor contou como mudança")
	}
	if changed, err := w.SetAllowance(100, t0); err != nil || !changed || w.MonthlyAllowance != 100 || w.MonthlyRemaining != 520 {
		t.Fatalf("redução: %v %v %+v", changed, err, w)
	}
	jan := time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)
	w.Rollover(jan)
	if w.MonthlyRemaining != 100 {
		t.Fatalf("mês seguinte: %+v", w)
	}
	for _, bad := range []int{-1, MaxMonthlyAllowance + 1} {
		_, err := w.SetAllowance(bad, t0)
		kindOf(t, err, errs.Invalid, "")
	}
}

// BR-44: reservas velhas para o varredor.
func TestStale(t *testing.T) {
	w := wallet(t, 100)
	_, _ = w.Reserve("velha", ActionClarify, t0)
	_, _ = w.Reserve("nova", ActionClarify, t0.Add(9*time.Minute))
	got := w.Stale(t0.Add(10*time.Minute), 4*time.Minute)
	if len(got) != 1 || got[0].OperationID != "velha" {
		t.Fatalf("= %+v", got)
	}
	if got := w.Stale(t0.Add(4*time.Minute), 4*time.Minute); len(got) != 0 {
		t.Fatalf("no limite exato não é velha: %+v", got)
	}
}

// BR-43, BR-45: lançamentos do ledger com IDs idempotentes.
func TestLedgerEntries(t *testing.T) {
	r := Reservation{OperationID: "op1", Action: ActionGenerateLesson, Monthly: 3, Extra: 3, Period: "2026-12", At: t0}
	d := DebitEntry("s1", "u1", r, "p1", t0)
	want := LedgerEntry{ID: "op1", SchoolID: "s1", UserID: "u1", Kind: LedgerDebit, Action: ActionGenerateLesson, Credits: 6,
		FromMonthly: 3, FromExtra: 3, Period: "2026-12", CreditTableVersion: "2026-12-v1", LessonPlanID: "p1", CreatedAt: t0}
	if d != want {
		t.Fatalf("débito = %+v", d)
	}
	g := GrantEntry("g1", "s1", "ops", 100, "pacote", "2026-12", t0)
	if g.Kind != LedgerGrant || g.Credits != 100 || g.FromExtra != 100 || g.UserID != "ops" || g.Reason != "pacote" {
		t.Fatalf("concessão = %+v", g)
	}
	m := ResetEntry("s1", "2027-01", 600, t0)
	if m.ID != "reset:s1:2027-01" || m.Kind != LedgerMonthlyReset || m.Credits != 600 || m.FromMonthly != 600 || ResetEntryID("s1", "2027-01") != m.ID {
		t.Fatalf("renovação = %+v", m)
	}
}
