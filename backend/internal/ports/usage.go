package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// AIUsageDay é o total de chamadas ao modelo de um usuário de uma escola num
// dia, por funcionalidade e modelo (BO-15).
type AIUsageDay struct {
	TenantID string
	UserID   string // vazio em chamada sem usuário marcado
	Day      string // AAAA-MM-DD, horário de Brasília
	Feature  usage.Feature
	// Provider é o provedor; vazio nos registros antigos (Anthropic).
	Provider     string
	Model        string
	Count        int // chamadas ao modelo, com ou sem sucesso
	Errors       int // das quais falharam (timeout, recusa, limite, saída inválida)
	Tokens       usage.Tokens
	CostMicroUSD int64 // custo estimado pelo preço de lista, em 1e-6 US$
	Unpriced     int   // chamadas de modelo fora da tabela de preços (custo não somado)
	// ErrorCostMicroUSD é a parte de CostMicroUSD gasta em chamadas que
	// falharam (a ação é estornada, o custo fica com a Didax). Só existe para
	// chamadas gravadas depois de 2026-12-09; antes, fica 0.
	ErrorCostMicroUSD int64
}

// AICall é uma chamada real ao modelo de IA.
type AICall struct {
	TenantID string
	UserID   string
	Feature  usage.Feature
	// Provider é o provedor de IA que atendeu (DIDAX-RF-001); vazio em
	// registros anteriores, que eram todos da Anthropic.
	Provider     string
	Model        string
	OK           bool
	At           time.Time
	Tokens       usage.Tokens
	CostMicroUSD int64
	Priced       bool // false quando o modelo não está na tabela de preços
	// Partial marca a chamada interrompida no meio do stream: a API cobra a
	// saída já gerada, mas não informou o total; os tokens de saída são estimados.
	Partial bool
	// StopReason é como o modelo parou, como o provedor escreveu (vazio se o
	// stream caiu antes). RefusalCategory é a política da recusa, quando houve.
	StopReason      string
	RefusalCategory string
}

// AIUsageRecorder soma chamadas, tokens e custo por escola, usuário, dia,
// funcionalidade e modelo.
type AIUsageRecorder interface {
	RecordAICall(ctx context.Context, call AICall) error
}

// AIUsageReader lê os totais a partir de um dia (inclusive).
type AIUsageReader interface {
	AIUsageSince(ctx context.Context, fromDay string) ([]AIUsageDay, error)
	// AICostSince soma o custo das chamadas feitas a partir do instante since
	// (inclusive), pela hora exata de cada chamada, não pelo dia.
	AICostSince(ctx context.Context, since time.Time) (AICost, error)
}

// AICost é o gasto com o modelo a partir de um instante.
type AICost struct {
	Calls        int
	CostMicroUSD int64
	Partial      int // chamadas interrompidas, com saída estimada
	Unpriced     int // chamadas de modelo fora da tabela (custo não somado)
}

// ExpiringInvites lista convites ainda utilizáveis que vencem no intervalo (BO-15).
type ExpiringInvites interface {
	ListUsableInvitesExpiring(ctx context.Context, from, to time.Time) ([]identity.Invite, error)
}

// FairUseSettings guarda o limite do alerta de uso justo de IA (SPEC-022
// UJ-02), igual para todas as escolas. 0 = nunca configurado: vale o padrão.
type FairUseSettings interface {
	FairUseThreshold(ctx context.Context) (int64, error)
	SetFairUseThreshold(ctx context.Context, microUSD int64, at time.Time) error
}
