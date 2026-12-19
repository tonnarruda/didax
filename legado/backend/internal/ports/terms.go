package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/term"
)

// TermRepository persiste o ano letivo de cada escola (SPEC-017 BL-01).
type TermRepository interface {
	// GetTerm devolve NotFound quando a escola não configurou o ano.
	GetTerm(ctx context.Context, tenantID string, year int) (*term.Term, error)
	UpsertTerm(ctx context.Context, t *term.Term) error
}
