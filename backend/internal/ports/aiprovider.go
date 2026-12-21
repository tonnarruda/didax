package ports

import (
	"context"
	"time"
)

const (
	// TopupPurchase é um aporte no saldo pré-pago do provedor: soma ao saldo.
	TopupPurchase = ""
	// TopupBalanceCheck é o saldo lido no Console da Anthropic num instante:
	// substitui o saldo calculado a partir dali (a Anthropic não tem API de saldo).
	TopupBalanceCheck = "conferencia"
)

// AnthropicTopup é um lançamento no saldo pré-pago da Anthropic, informado à
// mão pelo operador: um aporte ou uma conferência do saldo. É a conta da
// Didax com o provedor, não um saldo da escola.
type AnthropicTopup struct {
	ID             string
	Kind           string // TopupPurchase ou TopupBalanceCheck
	AmountMicroUSD int64  // valor do aporte, ou saldo lido no Console
	At             time.Time
	Note           string
	OperatorID     string
}

// AnthropicTopups persiste os aportes na Anthropic.
type AnthropicTopups interface {
	InsertAnthropicTopup(ctx context.Context, t AnthropicTopup) error
	// ListAnthropicTopups devolve os aportes, o mais antigo primeiro.
	ListAnthropicTopups(ctx context.Context) ([]AnthropicTopup, error)
}
