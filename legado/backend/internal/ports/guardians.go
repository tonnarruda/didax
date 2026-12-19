package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
)

// GuardianLinkFilter filtra os vínculos; vazio não filtra.
type GuardianLinkFilter struct {
	GuardianID string
	StudentID  string
}

// GuardianRepository guarda os vínculos responsável → aluno (F4-02).
type GuardianRepository interface {
	InsertGuardianLink(ctx context.Context, l *guardian.Link) error
	UpdateGuardianLink(ctx context.Context, l *guardian.Link) error
	FindGuardianLink(ctx context.Context, tenantID, id string) (*guardian.Link, error)
	ListGuardianLinks(ctx context.Context, tenantID string, f GuardianLinkFilter) ([]*guardian.Link, error)
}
