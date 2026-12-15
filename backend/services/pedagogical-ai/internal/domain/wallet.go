package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites da carteira (FR-61, FR-62).
const (
	MaxGrant            = 100_000
	MaxMonthlyAllowance = 1_000_000
	MinGrantReason      = 3
	MaxGrantReason      = 200
)

// Mensagens (vão para o cliente).
const (
	MsgInsufficient = "Créditos de IA insuficientes."
)

// Reservation são créditos separados para uma operação em andamento (BR-42).
// Period é o mês de onde saiu a parte da cota: cota de mês vencido não volta.
type Reservation struct {
	OperationID string
	Action      Action
	Monthly     int
	Extra       int
	Period      string
	At          time.Time
}

// Total é o custo inteiro reservado.
func (r Reservation) Total() int { return r.Monthly + r.Extra }

// Wallet é a carteira de uma escola (ai_wallets). Version é o número do
// compare-and-set (BR-41): o store só grava se a versão lida for a atual.
type Wallet struct {
	ID               string
	SchoolID         string
	Period           string
	MonthlyAllowance int
	MonthlyRemaining int
	ExtraCredits     int
	Reservations     []Reservation
	Version          int64
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewWallet cria a carteira com a cota do mês cheia e sem extras (FR-57).
func NewWallet(id, schoolID string, allowance int, now time.Time) (Wallet, error) {
	if allowance < 0 || allowance > MaxMonthlyAllowance {
		return Wallet{}, errs.NewInvalid("aiMonthlyCredits", errs.ReasonOutOfRange)
	}
	return Wallet{
		ID: id, SchoolID: schoolID, Period: Period(now), MonthlyAllowance: allowance, MonthlyRemaining: allowance,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Rollover renova a cota quando o mês mudou (BR-41, AC-65): a cota volta a
// MonthlyAllowance, o que sobrou do mês anterior se perde e os extras ficam.
// Devolve o período novo quando houve renovação ("" quando não houve), para o
// MONTHLY_RESET do ledger. Toda operação chama Rollover antes de mexer no saldo.
func (w *Wallet) Rollover(now time.Time) (newPeriod string) {
	p := Period(now)
	if w.Period == p {
		return ""
	}
	w.Period, w.MonthlyRemaining, w.UpdatedAt = p, w.MonthlyAllowance, now
	return p
}

// Available é o que pode ser reservado agora: cota restante + extras.
func (w Wallet) Available() int { return w.MonthlyRemaining + w.ExtraCredits }

// Reserved é a soma das reservas em andamento.
func (w Wallet) Reserved() int {
	total := 0
	for _, r := range w.Reservations {
		total += r.Total()
	}
	return total
}

func (w Wallet) find(operationID string) int {
	for i, r := range w.Reservations {
		if r.OperationID == operationID {
			return i
		}
	}
	return -1
}

// Reserve separa o custo inteiro da ação, primeiro da cota do mês e o restante
// dos extras (BR-42, AC-61). Sem saldo para o custo inteiro → 402 e nada muda.
// Mesmo operationID reservado duas vezes → Conflict (a operação já está em andamento).
func (w *Wallet) Reserve(operationID string, a Action, now time.Time) (Reservation, error) {
	cost, err := Cost(a)
	if err != nil {
		return Reservation{}, err
	}
	if operationID == "" {
		return Reservation{}, errs.Wrap(errs.Internal, "", errInternal("reserva sem operationID"))
	}
	if w.find(operationID) >= 0 {
		return Reservation{}, errs.NewConflict("Esta ação ainda está em andamento.")
	}
	w.Rollover(now)
	if w.Available() < cost {
		return Reservation{}, errs.NewPaymentRequired(MsgInsufficient)
	}
	monthly := min(cost, w.MonthlyRemaining)
	r := Reservation{OperationID: operationID, Action: a, Monthly: monthly, Extra: cost - monthly, Period: w.Period, At: now}
	w.MonthlyRemaining -= r.Monthly
	w.ExtraCredits -= r.Extra
	w.Reservations = append(w.Reservations, r)
	w.UpdatedAt = now
	return r, nil
}

func (w *Wallet) take(operationID string, now time.Time) (Reservation, error) {
	i := w.find(operationID)
	if i < 0 {
		return Reservation{}, errs.NewNotFound("reserva não encontrada")
	}
	r := w.Reservations[i]
	w.Reservations = append(w.Reservations[:i:i], w.Reservations[i+1:]...)
	w.UpdatedAt = now
	return r, nil
}

// Confirm retira a reserva sem devolver: a ação terminou e o débito foi gravado
// no ledger (BR-43). Reserva inexistente → NotFound (já confirmada ou devolvida).
func (w *Wallet) Confirm(operationID string, now time.Time) (Reservation, error) {
	return w.take(operationID, now)
}

// Release devolve a reserva: a ação falhou (BR-43) ou o varredor achou uma
// reserva esquecida sem débito (BR-44). Os extras voltam sempre; a parte da cota
// só volta se a reserva é do mês corrente (cota de mês vencido morreu com o mês).
// Devolve a reserva e quanto de fato voltou da cota.
func (w *Wallet) Release(operationID string, now time.Time) (r Reservation, monthlyBack int, err error) {
	w.Rollover(now)
	r, err = w.take(operationID, now)
	if err != nil {
		return Reservation{}, 0, err
	}
	w.ExtraCredits += r.Extra
	if r.Period == w.Period {
		w.MonthlyRemaining += r.Monthly
		monthlyBack = r.Monthly
	}
	return r, monthlyBack, nil
}

// Grant soma créditos extras pelo backoffice (FR-61). Devolve o motivo normalizado.
func (w *Wallet) Grant(credits int, reason string, now time.Time) (string, error) {
	var f errs.Fields
	f.Check(credits >= 1 && credits <= MaxGrant, "credits", errs.ReasonOutOfRange)
	reason = strings.Join(strings.Fields(reason), " ")
	switch n := utf8.RuneCountInString(reason); {
	case n == 0:
		f.Add("reason", errs.ReasonRequired)
	case n < MinGrantReason:
		f.Add("reason", "too_short")
	case n > MaxGrantReason:
		f.Add("reason", errs.ReasonTooLong)
	}
	if err := f.Err(); err != nil {
		return "", err
	}
	w.Rollover(now)
	w.ExtraCredits += credits
	w.UpdatedAt = now
	return reason, nil
}

// SetAllowance aplica a nova cota negociada (FR-58, AC-77): aumento vale já (a
// cota do mês sobe pela diferença); redução só no mês seguinte. changed diz se
// a cota mudou.
func (w *Wallet) SetAllowance(allowance int, now time.Time) (changed bool, err error) {
	if allowance < 0 || allowance > MaxMonthlyAllowance {
		return false, errs.NewInvalid("aiMonthlyCredits", errs.ReasonOutOfRange)
	}
	w.Rollover(now)
	if allowance == w.MonthlyAllowance {
		return false, nil
	}
	if diff := allowance - w.MonthlyAllowance; diff > 0 {
		w.MonthlyRemaining += diff
	}
	w.MonthlyAllowance, w.UpdatedAt = allowance, now
	return true, nil
}

// Stale são as reservas mais velhas que maxAge (BR-44). Para cada uma, o
// varredor confere o ledger: com débito, Confirm; sem débito, Release.
func (w Wallet) Stale(now time.Time, maxAge time.Duration) []Reservation {
	var out []Reservation
	for _, r := range w.Reservations {
		if now.Sub(r.At) > maxAge {
			out = append(out, r)
		}
	}
	return out
}

type errInternal string

func (e errInternal) Error() string { return "ai: " + string(e) }
