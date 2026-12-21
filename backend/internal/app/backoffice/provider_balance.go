package backoffice

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Saldo pré-pago da Didax na Anthropic: aportes e conferências informados à
// mão pelo operador, contra o gasto medido. É a conta da Didax com o
// provedor; a escola não tem saldo de IA (DIDAX-COM-001 §8).

// Ações auditadas do saldo do provedor.
const (
	ActionTopup        = operator.ActionAnthropicTopup
	ActionBalanceCheck = operator.ActionAnthropicCheck
)

const (
	maxTopupMicroUSD = 100_000 * 1_000_000 // US$ 100 mil por aporte
	maxNoteLen       = 300
	burnWindowDays   = 30
)

func checkNote(note string) error {
	if len([]rune(note)) > maxNoteLen {
		return lessonplan.Invalid("observação muito longa (máx. 300 caracteres)",
			lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	return nil
}

// AddTopup registra um aporte na Anthropic.
func (s *Service) AddTopup(ctx context.Context, amountMicroUSD int64, note string) (ports.AnthropicTopup, error) {
	if s.topups == nil {
		return ports.AnthropicTopup{}, lessonplan.Internal("aportes da Anthropic não configurados", nil)
	}
	if amountMicroUSD < 1_000_000 || amountMicroUSD > maxTopupMicroUSD {
		return ports.AnthropicTopup{}, lessonplan.Invalid("valor do aporte deve ficar entre US$ 1 e US$ 100.000",
			lessonplan.FieldError{Field: "amount_usd", Reason: "out_of_range"})
	}
	if err := checkNote(note); err != nil {
		return ports.AnthropicTopup{}, err
	}
	t := ports.AnthropicTopup{
		ID: s.ids.NewID("top"), Kind: ports.TopupPurchase, AmountMicroUSD: amountMicroUSD, At: s.clock.Now(),
		Note: strings.TrimSpace(note), OperatorID: OperatorFrom(ctx).ID,
	}
	if err := s.topups.InsertAnthropicTopup(ctx, t); err != nil {
		return ports.AnthropicTopup{}, err
	}
	return t, s.record(ctx, ActionTopup, "", t.ID, fmt.Sprintf("US$ %.2f", float64(amountMicroUSD)/1e6))
}

// AddBalanceCheck registra o saldo lido agora no Console da Anthropic. A
// partir deste instante o disponível é esse saldo, mais os aportes seguintes,
// menos o gasto de cada chamada feita depois dele.
func (s *Service) AddBalanceCheck(ctx context.Context, balanceMicroUSD int64, note string) (ports.AnthropicTopup, error) {
	if s.topups == nil {
		return ports.AnthropicTopup{}, lessonplan.Internal("aportes da Anthropic não configurados", nil)
	}
	if balanceMicroUSD < 0 || balanceMicroUSD > maxTopupMicroUSD {
		return ports.AnthropicTopup{}, lessonplan.Invalid("saldo deve ficar entre US$ 0 e US$ 100.000",
			lessonplan.FieldError{Field: "balance_usd", Reason: "out_of_range"})
	}
	if err := checkNote(note); err != nil {
		return ports.AnthropicTopup{}, err
	}
	t := ports.AnthropicTopup{
		ID: s.ids.NewID("top"), Kind: ports.TopupBalanceCheck, AmountMicroUSD: balanceMicroUSD, At: s.clock.Now(),
		Note: strings.TrimSpace(note), OperatorID: OperatorFrom(ctx).ID,
	}
	if err := s.topups.InsertAnthropicTopup(ctx, t); err != nil {
		return ports.AnthropicTopup{}, err
	}
	return t, s.record(ctx, ActionBalanceCheck, "", t.ID, fmt.Sprintf("saldo no Console US$ %.2f", float64(balanceMicroUSD)/1e6))
}

// ProviderBalance é o saldo pré-pago na Anthropic.
//
// Com uma conferência registrada, o disponível parte do saldo lido no Console
// naquele instante: conferido + aportes depois dele − gasto depois dele, pela
// hora de cada chamada. Sem conferência: comprado − gasto desde o dia do
// primeiro aporte.
type ProviderBalance struct {
	Topups            []ports.AnthropicTopup // aportes e conferências, o mais antigo primeiro
	PurchasedMicroUSD int64                  // soma dos aportes (conferências não entram)
	SpentMicroUSD     int64                  // gasto medido desde a base do saldo
	AvailableMicroUSD int64
	SpentSince        string // dia (AAAA-MM-DD) do primeiro aporte; vazio sem aporte
	// DailyBurnMicroUSD é o gasto médio por dia nos últimos 30 dias e
	// DaysLeft, quantos dias o disponível cobre nesse ritmo (-1 sem gasto).
	DailyBurnMicroUSD int64
	DaysLeft          int
	// Reserve: reserva de IA dos contratos vigentes para o próximo mês e
	// SuggestedTopupMicroUSD, quanto aportar para o disponível cobri-la.
	Reserve                *ReserveSummary
	SuggestedTopupMicroUSD int64
	// Última conferência com o Console; nil sem conferência.
	Check               *ports.AnthropicTopup
	PurchasedAfterCheck int64
	SpentCalls          int
	SpentPartial        int
	SpentUnpriced       int
}

// ProviderBalance calcula o saldo da Didax na Anthropic.
func (s *Service) ProviderBalance(ctx context.Context) (*ProviderBalance, error) {
	a := &ProviderBalance{Topups: []ports.AnthropicTopup{}, DaysLeft: -1}
	var err error
	if s.topups != nil {
		if a.Topups, err = s.topups.ListAnthropicTopups(ctx); err != nil {
			return nil, err
		}
	}
	var firstPurchase *ports.AnthropicTopup
	for i, t := range a.Topups {
		if t.Kind == ports.TopupBalanceCheck {
			a.Check = &a.Topups[i]
			continue
		}
		a.PurchasedMicroUSD += t.AmountMicroUSD
		if firstPurchase == nil {
			firstPurchase = &a.Topups[i]
		}
	}
	switch {
	case a.Check != nil:
		for _, t := range a.Topups {
			if t.Kind != ports.TopupBalanceCheck && t.At.After(a.Check.At) {
				a.PurchasedAfterCheck += t.AmountMicroUSD
			}
		}
		if s.usage != nil {
			c, err := s.usage.AICostSince(ctx, a.Check.At)
			if err != nil {
				return nil, err
			}
			a.SpentMicroUSD, a.SpentCalls, a.SpentPartial, a.SpentUnpriced = c.CostMicroUSD, c.Calls, c.Partial, c.Unpriced
		}
		a.AvailableMicroUSD = a.Check.AmountMicroUSD + a.PurchasedAfterCheck - a.SpentMicroUSD
	default:
		if firstPurchase != nil && s.usage != nil {
			a.SpentSince = usage.Day(firstPurchase.At)
			days, err := s.usage.AIUsageSince(ctx, a.SpentSince)
			if err != nil {
				return nil, err
			}
			for _, d := range days {
				a.SpentMicroUSD += d.CostMicroUSD
			}
		}
		a.AvailableMicroUSD = a.PurchasedMicroUSD - a.SpentMicroUSD
	}
	if a.Reserve, err = s.ReserveSummary(ctx); err != nil {
		return nil, err
	}
	a.SuggestedTopupMicroUSD = max(a.Reserve.MonthlyMicroUSD-a.AvailableMicroUSD, 0)
	if s.usage != nil {
		from := usage.Day(s.clock.Now().AddDate(0, 0, -burnWindowDays))
		days, err := s.usage.AIUsageSince(ctx, from)
		if err != nil {
			return nil, err
		}
		var spent int64
		for _, d := range days {
			spent += d.CostMicroUSD
		}
		a.DailyBurnMicroUSD = spent / burnWindowDays
		if a.DailyBurnMicroUSD > 0 {
			a.DaysLeft = int(max(a.AvailableMicroUSD, 0) / a.DailyBurnMicroUSD)
		}
	}
	return a, nil
}
