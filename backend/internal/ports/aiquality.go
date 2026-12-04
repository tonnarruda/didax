package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// AIContent é um conteúdo gerado pela IA, para os indicadores de qualidade
// (F2-10). Track é nil no que foi gerado antes da F2-10.
type AIContent struct {
	TenantID  string
	ID        string
	Kind      string // "assessment" ou "material"
	Feature   usage.Feature
	Status    string
	CreatedAt time.Time
	Track     *aiquality.Track
	// Submissions são os envios dos alunos (só avaliação).
	Submissions int
}

// AIContentReader lê o conteúdo gerado pela IA de todas as escolas, criado a
// partir de since (painel do backoffice).
type AIContentReader interface {
	AIContentSince(ctx context.Context, since time.Time) ([]AIContent, error)
}
