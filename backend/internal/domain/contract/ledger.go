package contract

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/proposal"
)

// Mensalidades, pagamentos e ajustes (SPEC-026).
//
// O saldo de uma mensalidade nunca é gravado: sai do valor contratado menos
// os ajustes e os pagamentos ativos. Pagamento, ajuste e estorno são
// lançamentos imutáveis no livro da escola, numerados em sequência; a
// gravação de um lançamento com um número que já existe falha, e é isso que
// barra dois operadores mexendo ao mesmo tempo (SD-01).

// Situação de uma mensalidade (MS-05).
const (
	ChargeDue       = "a_vencer"
	ChargeOverdue   = "vencida"
	ChargePaid      = "paga"
	ChargeWaived    = "isenta"
	ChargeCancelled = "cancelada"
)

// Tipos de lançamento do livro.
const (
	EntryPayment    = "pagamento"
	EntryAdjustment = "ajuste"
	EntryReversal   = "estorno"
	// EntryMark ocupa um número do livro numa ação que mexe nas mensalidades
	// (editar, encerrar, renovar), para que um pagamento lido antes dela
	// falhe em vez de usar mensalidades velhas.
	EntryMark = "marco"
)

// OverdueNoticeDays: dias de atraso para a direção ver o aviso (AV-01).
const OverdueNoticeDays = 5

// Charge é a mensalidade de um período do contrato (MS-01).
type Charge struct {
	// ID é o contrato raiz e o período: a mesma mensalidade nunca é gerada
	// duas vezes.
	ID         string
	SchoolID   string
	ContractID string
	// ContractVersion é a versão do contrato que deu o valor (ED-02).
	ContractVersion int
	Period          string // AAAA-MM
	AmountCents     int64
	DueOn           string // AAAA-MM-DD
	// CancelledOn e CancelReason: mensalidade cancelada (EN-02, ED-04).
	CancelledOn  string
	CancelReason string
	// PriceKept: ficou com o valor anterior numa edição do contrato porque
	// tinha pagamento ou ajuste (ED-02). Só ela leva a marca na tela.
	PriceKept bool
	CreatedAt time.Time
}

// ChargeID: contrato raiz + período.
func ChargeID(rootID, period string) string { return rootID + ":" + period }

// Cancelled diz se a mensalidade foi cancelada.
func (ch Charge) Cancelled() bool { return ch.CancelledOn != "" }

// ChargeAmount é o valor de cada mensalidade: o mensal, ou o anual no
// valor fechado por ano (MS-03, MS-04).
func (c Contract) ChargeAmount() int64 {
	if c.Annual() {
		return c.AnnualCents
	}
	return c.MonthlyCents
}

// chargeAt é o valor da mensalidade de índice i: o valor do ciclo, com o
// desconto de piloto nos primeiros meses e a implantação na primeira. A
// renovação não repete a implantação (RenewedFrom preenchido).
func (c Contract) chargeAt(i int) int64 {
	v := c.ChargeAmount()
	if !c.Annual() && i < c.PilotMonths {
		v -= (v*int64(c.PilotDiscountPct) + 50) / 100
	}
	if i == 0 && c.RenewedFrom == "" {
		v += c.SetupFeeCents
	}
	return v
}

func (c Contract) step() int {
	if c.Annual() {
		return 12
	}
	return 1
}

// dueOn é o vencimento da mensalidade do mês: o dia billing_day, nunca
// antes do início do contrato.
func (c Contract) dueOn(month time.Time) string {
	due := time.Date(month.Year(), month.Month(), c.BillingDay, 0, 0, 0, 0, time.UTC)
	if start, err := time.Parse(time.DateOnly, c.StartsOn); err == nil && due.Before(start) {
		due = start
	}
	return due.Format(time.DateOnly)
}

// termMonths é quantos meses a vigência cobre, arredondando para cima:
// de 15/02/2026 a 14/02/2027 são 12, não os 13 meses do calendário que ela
// toca. É o número de mensalidades.
func (c Contract) termMonths() int {
	start, err1 := time.Parse(time.DateOnly, c.StartsOn)
	end, err2 := time.Parse(time.DateOnly, c.EndsOn)
	if err1 != nil || err2 != nil || end.Before(start) {
		return 0
	}
	after := end.AddDate(0, 0, 1)
	n := (after.Year()-start.Year())*12 + int(after.Month()-start.Month())
	if after.Day() > start.Day() {
		n++ // mês incompleto no fim
	}
	return max(min(n, maxCharges), 1)
}

// Schedule é o cronograma inteiro da vigência (MS-01): uma mensalidade por
// mês de vigência (ou por ciclo de 12 meses no anual), a partir do mês do
// início. O período é o mês em que a mensalidade vence.
func (c Contract) Schedule(now time.Time) []Charge {
	start, err := time.Parse(time.DateOnly, c.StartsOn)
	if err != nil {
		return nil
	}
	var out []Charge
	m := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < c.termMonths(); i += c.step() {
		period := m.Format("2006-01")
		out = append(out, Charge{
			ID: ChargeID(c.ID, period), SchoolID: c.SchoolID, ContractID: c.ID, ContractVersion: c.Version,
			Period: period, AmountCents: c.chargeAt(i), DueOn: c.dueOn(m), CreatedAt: now,
		})
		m = m.AddDate(0, c.step(), 0)
	}
	return out
}

// Allocation é a parte de um pagamento que foi para uma mensalidade.
type Allocation struct {
	ChargeID string
	Cents    int64
}

// Entry é um lançamento do livro da escola.
type Entry struct {
	ID       string
	SchoolID string
	// Seq é o número no livro da escola: único, começa em 1.
	Seq  int
	Kind string
	// On é a data do pagamento (AAAA-MM-DD).
	On          string
	AmountCents int64
	// Note é a observação do pagamento, o motivo do ajuste ou o resumo do marco.
	Note string
	// ChargeID: mensalidade do ajuste.
	ChargeID string
	// TargetID: lançamento estornado.
	TargetID    string
	Allocations []Allocation
	CreatedBy   string
	CreatedAt   time.Time
}

// ChargeState é a mensalidade com o saldo e a situação no dia.
type ChargeState struct {
	Charge
	AdjustedCents int64
	PaidCents     int64
	BalanceCents  int64
	Status        string
	// Partial: tem pagamento e ainda deve (indicador, MS-05).
	Partial bool
	// Moved: tem pagamento ou ajuste ativo.
	Moved bool
}

// Book é o livro da escola lido num dia: as mensalidades com o saldo e os
// lançamentos.
type Book struct {
	Today   string
	States  []ChargeState
	Entries []Entry
	// Version é o maior número do livro (0 sem lançamento).
	Version  int
	reversed map[string]bool
	index    map[string]int
}

// NewBook calcula o saldo e a situação de cada mensalidade.
func NewBook(charges []Charge, entries []Entry, today string) Book {
	b := Book{Today: today, Entries: entries, reversed: map[string]bool{}, index: map[string]int{}}
	for _, e := range entries {
		if e.Seq > b.Version {
			b.Version = e.Seq
		}
		if e.Kind == EntryReversal {
			b.reversed[e.TargetID] = true
		}
	}
	b.States = make([]ChargeState, len(charges))
	for i, ch := range charges {
		b.States[i] = ChargeState{Charge: ch}
		b.index[ch.ID] = i
	}
	for _, e := range entries {
		if !b.Active(e) {
			continue
		}
		switch e.Kind {
		case EntryPayment:
			for _, a := range e.Allocations {
				if i, ok := b.index[a.ChargeID]; ok {
					b.States[i].PaidCents += a.Cents
				}
			}
		case EntryAdjustment:
			if i, ok := b.index[e.ChargeID]; ok {
				b.States[i].AdjustedCents += e.AmountCents
			}
		}
	}
	for i := range b.States {
		st := &b.States[i]
		st.Moved = st.PaidCents > 0 || st.AdjustedCents > 0
		st.BalanceCents = st.AmountCents - st.AdjustedCents - st.PaidCents
		switch {
		case st.Cancelled():
			st.Status, st.BalanceCents = ChargeCancelled, 0
		case st.BalanceCents <= 0 && st.PaidCents > 0:
			st.Status = ChargePaid
		case st.BalanceCents <= 0:
			st.Status = ChargeWaived
		case st.DueOn < today:
			st.Status = ChargeOverdue
		default:
			st.Status = ChargeDue
		}
		st.Partial = st.PaidCents > 0 && st.BalanceCents > 0 && !st.Cancelled()
	}
	return b
}

// Active: pagamento ou ajuste que não foi estornado.
func (b Book) Active(e Entry) bool {
	return (e.Kind == EntryPayment || e.Kind == EntryAdjustment) && !b.reversed[e.ID]
}

// Reversed diz se o lançamento foi estornado.
func (b Book) Reversed(id string) bool { return b.reversed[id] }

// State devolve a mensalidade pelo ID.
func (b Book) State(id string) (ChargeState, bool) {
	i, ok := b.index[id]
	if !ok {
		return ChargeState{}, false
	}
	return b.States[i], true
}

// Finance é a situação da escola (MS-06): em atraso com qualquer
// mensalidade vencida, mesmo de um contrato já encerrado ou renovado;
// sem contrato vigente e sem atraso, sem_contrato.
func (b Book) Finance(hasContract bool) string {
	if _, ok := b.OldestOverdue(); ok {
		return FinanceOverdue
	}
	if !hasContract {
		return FinanceNoContract
	}
	return FinanceOK
}

// OldestOverdue é a mensalidade vencida mais antiga (AV-04).
func (b Book) OldestOverdue() (ChargeState, bool) {
	var out ChargeState
	found := false
	for _, st := range b.States {
		if st.Status != ChargeOverdue {
			continue
		}
		if !found || st.DueOn < out.DueOn || (st.DueOn == out.DueOn && st.ID < out.ID) {
			out, found = st, true
		}
	}
	return out, found
}

// NoticeDue diz se a direção deve ver o aviso de atraso hoje: a vencida mais
// antiga tem 5 dias ou mais (AV-01).
func (b Book) NoticeDue() (ChargeState, bool) {
	st, ok := b.OldestOverdue()
	if !ok {
		return st, false
	}
	due, err1 := time.Parse(time.DateOnly, st.DueOn)
	today, err2 := time.Parse(time.DateOnly, b.Today)
	if err1 != nil || err2 != nil {
		return st, false
	}
	return st, !due.AddDate(0, 0, OverdueNoticeDays).After(today)
}

// PaymentInput é o que o operador digita para registrar um pagamento.
type PaymentInput struct {
	PaidOn      string
	AmountCents int64
	Note        string
	ChargeIDs   []string
}

// Allocate confere o pagamento e o distribui da mensalidade mais antiga
// para a mais nova entre as escolhidas (PG-01..PG-04).
func (b Book) Allocate(in PaymentInput) ([]Allocation, error) {
	var fe []lessonplan.FieldError
	add := func(field, reason string) { fe = append(fe, lessonplan.FieldError{Field: field, Reason: reason}) }
	if d, err := time.Parse(time.DateOnly, in.PaidOn); err != nil {
		add("paid_on", "invalid")
	} else if d.Format(time.DateOnly) > b.Today {
		add("paid_on", "future")
	}
	if in.AmountCents <= 0 {
		add("amount_cents", "required")
	} else if in.AmountCents > proposal.MaxFixedCents*int64(maxCharges) {
		add("amount_cents", "out_of_range")
	}
	if utf8.RuneCountInString(in.Note) > MaxMovementNote {
		add("note", "too_long")
	}
	if len(in.ChargeIDs) == 0 {
		add("charge_ids", "required")
	}
	if len(fe) > 0 {
		return nil, lessonplan.Invalid("confira os dados do pagamento", fe...)
	}
	chosen := []ChargeState{}
	seen := map[string]bool{}
	for _, id := range in.ChargeIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		st, ok := b.State(id)
		if !ok {
			return nil, lessonplan.NotFound("mensalidade não encontrada")
		}
		if st.Cancelled() {
			return nil, lessonplan.Invalid("mensalidade cancelada não recebe pagamento",
				lessonplan.FieldError{Field: "charge_ids", Reason: "cancelled"})
		}
		chosen = append(chosen, st)
	}
	slices.SortStableFunc(chosen, func(x, y ChargeState) int {
		if x.Period != y.Period {
			return strings.Compare(x.Period, y.Period)
		}
		return strings.Compare(x.ID, y.ID)
	})
	var total int64
	for _, st := range chosen {
		if st.BalanceCents > 0 {
			total += st.BalanceCents
		}
	}
	if total == 0 {
		return nil, lessonplan.Invalid("as mensalidades escolhidas já estão quitadas",
			lessonplan.FieldError{Field: "charge_ids", Reason: "no_balance"})
	}
	if in.AmountCents > total {
		return nil, lessonplan.Invalid("o valor passa do que falta nas mensalidades escolhidas: no máximo "+FormatBRL(total),
			lessonplan.FieldError{Field: "amount_cents", Reason: "exceeds_balance"})
	}
	left := in.AmountCents
	out := []Allocation{}
	for _, st := range chosen {
		if left == 0 {
			break
		}
		if st.BalanceCents <= 0 {
			continue
		}
		part := min(st.BalanceCents, left)
		out = append(out, Allocation{ChargeID: st.ID, Cents: part})
		left -= part
	}
	return out, nil
}

// CheckAdjustment confere um desconto ou isenção (AJ-01, AJ-02).
func (b Book) CheckAdjustment(chargeID string, amount int64, reason string) error {
	st, ok := b.State(chargeID)
	if !ok {
		return lessonplan.NotFound("mensalidade não encontrada")
	}
	var fe []lessonplan.FieldError
	if strings.TrimSpace(reason) == "" {
		fe = append(fe, lessonplan.FieldError{Field: "reason", Reason: "required"})
	} else if utf8.RuneCountInString(reason) > MaxMovementNote {
		fe = append(fe, lessonplan.FieldError{Field: "reason", Reason: "too_long"})
	}
	if amount <= 0 {
		fe = append(fe, lessonplan.FieldError{Field: "amount_cents", Reason: "required"})
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os dados do ajuste", fe...)
	}
	if st.Cancelled() {
		return lessonplan.Invalid("mensalidade cancelada não recebe ajuste",
			lessonplan.FieldError{Field: "charge_id", Reason: "cancelled"})
	}
	if amount > st.BalanceCents {
		return lessonplan.Invalid("o ajuste não pode passar do que falta na mensalidade: no máximo "+FormatBRL(max(st.BalanceCents, 0)),
			lessonplan.FieldError{Field: "amount_cents", Reason: "exceeds_balance"})
	}
	return nil
}

// CheckReversal confere o estorno de um pagamento ou ajuste (PG-06, AJ-03).
// Estornar nunca deixa saldo negativo: tira dinheiro recebido ou devolve
// valor devido.
func (b Book) CheckReversal(kind, id string) (Entry, error) {
	for _, e := range b.Entries {
		if e.ID != id || e.Kind != kind {
			continue
		}
		if b.reversed[id] {
			return e, lessonplan.Conflict("este lançamento já foi estornado")
		}
		return e, nil
	}
	return Entry{}, lessonplan.NotFound("lançamento não encontrado")
}

// EditPlan diz o que uma edição do contrato faz nas mensalidades (ED-02..ED-04).
type EditPlan struct {
	// Update: mensalidades com valor ou vencimento novo (inclui as
	// canceladas que voltam ao estender o fim).
	Update []Charge
	// Kept: ficariam com valor novo, mas têm pagamento ou ajuste; voltam
	// com PriceKept para gravar a marca.
	Kept []Charge
	// Added: meses novos ao estender o fim.
	Added []Charge
	// Cancel: meses que saem ao encurtar o fim.
	Cancel []Charge
	// Blocked: meses que sairiam, mas têm pagamento ou ajuste (409).
	Blocked []Charge
}

// PlanEdit compara a versão vigente com a próxima a partir do mês from
// (AAAA-MM). Mensalidade com pagamento ou ajuste nunca muda de valor.
func (b Book) PlanEdit(next Contract, from, today string, now time.Time) EditPlan {
	var p EditPlan
	want := map[string]Charge{}
	last := ""
	for _, ch := range next.Schedule(now) {
		want[ch.Period] = ch
		last = ch.Period
	}
	have := map[string]bool{}
	for _, st := range b.States {
		if st.ContractID != next.ID {
			continue
		}
		have[st.Period] = true
		w, inRange := want[st.Period]
		switch {
		case st.Cancelled():
			if inRange {
				ch := st.Charge
				ch.CancelledOn, ch.CancelReason = "", ""
				ch.AmountCents, ch.DueOn, ch.ContractVersion = w.AmountCents, w.DueOn, next.Version
				p.Update = append(p.Update, ch)
			}
		case st.Period > last:
			ch := st.Charge
			ch.CancelledOn, ch.CancelReason = today, "fim do contrato alterado para "+next.EndsOn
			if st.Moved {
				p.Blocked = append(p.Blocked, st.Charge)
			} else {
				p.Cancel = append(p.Cancel, ch)
			}
		case inRange && st.Period >= from && (st.AmountCents != w.AmountCents || st.DueOn != w.DueOn):
			ch := st.Charge
			if st.Moved {
				ch.PriceKept = true
				p.Kept = append(p.Kept, ch)
				continue
			}
			ch.AmountCents, ch.DueOn, ch.ContractVersion, ch.PriceKept = w.AmountCents, w.DueOn, next.Version, false
			p.Update = append(p.Update, ch)
		}
	}
	for _, ch := range next.Schedule(now) {
		if !have[ch.Period] {
			p.Added = append(p.Added, ch)
		}
	}
	return p
}

// EndInput é o encerramento antes do fim (EN-01).
type EndInput struct {
	EndedOn string
	Reason  string
}

// PlanEnd confere o encerramento e devolve as mensalidades a cancelar:
// as de meses depois do mês da data (EN-02). Mensalidade a cancelar com
// pagamento ou ajuste barra o encerramento (EN-03).
func (b Book) PlanEnd(c Contract, in EndInput) ([]Charge, error) {
	var fe []lessonplan.FieldError
	if _, err := time.Parse(time.DateOnly, in.EndedOn); err != nil {
		fe = append(fe, lessonplan.FieldError{Field: "ended_on", Reason: "invalid"})
	} else if in.EndedOn < c.StartsOn || in.EndedOn > c.EndsOn {
		fe = append(fe, lessonplan.FieldError{Field: "ended_on", Reason: "out_of_range"})
	} else if in.EndedOn > b.Today {
		// Encerrar vale já: a escola fica sem contrato hoje. Fim no futuro é
		// editar o fim da vigência (ED-04), que cancela os meses que sobram
		// e mantém o contrato vigente até lá (achado do QA, TC-09).
		fe = append(fe, lessonplan.FieldError{Field: "ended_on", Reason: "future"})
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		fe = append(fe, lessonplan.FieldError{Field: "reason", Reason: "required"})
	} else if utf8.RuneCountInString(reason) > MaxMovementNote {
		fe = append(fe, lessonplan.FieldError{Field: "reason", Reason: "too_long"})
	}
	if len(fe) > 0 {
		return nil, lessonplan.Invalid("confira os dados do encerramento", fe...)
	}
	month := in.EndedOn[:7]
	var cancel []Charge
	var blocked []string
	for _, st := range b.States {
		if st.ContractID != c.ID || st.Cancelled() || st.Period <= month {
			continue
		}
		if st.Moved {
			blocked = append(blocked, st.Period)
			continue
		}
		ch := st.Charge
		ch.CancelledOn, ch.CancelReason = b.Today, "contrato encerrado: "+reason
		cancel = append(cancel, ch)
	}
	if len(blocked) > 0 {
		slices.Sort(blocked)
		return nil, BlockedCharges(blocked)
	}
	return cancel, nil
}

// BlockedCharges: mensalidades com pagamento ou ajuste que teriam de sair
// (EN-03, ED-04). O operador estorna antes.
func BlockedCharges(periods []string) *lessonplan.Error {
	return lessonplan.Conflict("estas mensalidades têm pagamento ou ajuste e não podem ser canceladas; estorne antes: " +
		strings.Join(periods, ", "))
}

// RenewInput são os termos da renovação (RV-02). Edit.EndsOn é ignorado:
// a vigência sai de Months.
type RenewInput struct {
	Edit   Edit
	Months int
}

// CanRenew: vencido ou vencendo em até 30 dias (RV-01).
func (c Contract) CanRenew(today string) bool {
	return c.Status == StatusCurrent && (c.Expired(today) || c.Expiring(today))
}

// Renew monta o contrato novo da renovação: termos da vigente com as
// mudanças, começando no dia seguinte ao fim (RV-02, RV-03). O ID é dado
// por quem grava.
func (c Contract) Renew(in RenewInput) (Contract, error) {
	months := in.Months
	if months == 0 {
		months = proposal.DefaultMonths
	}
	if months < 1 || months > proposal.MaxMonths {
		return Contract{}, lessonplan.Invalid("meses de vigência fora do limite",
			lessonplan.FieldError{Field: "months", Reason: "out_of_range"})
	}
	end, err := time.Parse(time.DateOnly, c.EndsOn)
	if err != nil {
		return Contract{}, lessonplan.Invalid("fim do contrato inválido", lessonplan.FieldError{Field: "ends_on", Reason: "invalid"})
	}
	e := in.Edit
	e.EndsOn = nil
	n, err := c.Apply(e)
	if err != nil {
		return Contract{}, err
	}
	start := end.AddDate(0, 0, 1)
	n.Version, n.Status, n.RenewedFrom = 1, StatusCurrent, c.ID
	// Renovação não repete implantação nem condição de piloto.
	n.SetupFeeCents, n.PilotMonths, n.PilotDiscountPct = 0, 0, 0
	// Nem comissão: ela vale só para os primeiros meses do contrato novo
	// (DIDAX-COM-005 §8, "sem comissão recorrente automática na renovação").
	n.CommissionPct, n.CommissionMonths = 0, 0
	n.StartsOn = start.Format(time.DateOnly)
	n.EndsOn = start.AddDate(0, months, -1).Format(time.DateOnly)
	n.EndedOn, n.EndReason = "", ""
	return n, n.Validate()
}

// FormatBRL escreve centavos como "R$ 1.234,56".
func FormatBRL(cents int64) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	reais := fmt.Sprint(cents / 100)
	var b strings.Builder
	for i, r := range reais {
		if i > 0 && (len(reais)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	s := fmt.Sprintf("R$ %s,%02d", b.String(), cents%100)
	if neg {
		return "-" + s
	}
	return s
}
