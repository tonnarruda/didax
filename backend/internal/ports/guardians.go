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

// GuardianRepository guarda os vínculos responsável → aluno e o que a escola
// libera no portal (F4-02).
type GuardianRepository interface {
	InsertGuardianLink(ctx context.Context, l *guardian.Link) error
	UpdateGuardianLink(ctx context.Context, l *guardian.Link) error
	FindGuardianLink(ctx context.Context, tenantID, id string) (*guardian.Link, error)
	ListGuardianLinks(ctx context.Context, tenantID string, f GuardianLinkFilter) ([]*guardian.Link, error)
	// GuardianSettings devolve o padrão (desligado) quando a escola nunca salvou.
	GuardianSettings(ctx context.Context, tenantID string) (*guardian.Settings, error)
	SaveGuardianSettings(ctx context.Context, s *guardian.Settings) error
}
