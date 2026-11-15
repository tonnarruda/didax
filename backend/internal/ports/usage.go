package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// AIUsageDay é o total de chamadas de IA de uma escola num dia (BO-15).
type AIUsageDay struct {
	TenantID string
	Day      string // AAAA-MM-DD, horário de Brasília
	Count    int
}

// AIUsageRecorder conta as chamadas às rotas de IA por escola e dia.
type AIUsageRecorder interface {
	RecordAIUsage(ctx context.Context, tenantID string, at time.Time) error
}

// AIUsageReader lê os totais a partir de um dia (inclusive).
type AIUsageReader interface {
	AIUsageSince(ctx context.Context, fromDay string) ([]AIUsageDay, error)
}

// ExpiringInvites lista convites ainda utilizáveis que vencem no intervalo (BO-15).
type ExpiringInvites interface {
	ListUsableInvitesExpiring(ctx context.Context, from, to time.Time) ([]identity.Invite, error)
}
