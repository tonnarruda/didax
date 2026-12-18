package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
)

// AIRouteStore guarda as versões da escolha de provedor e modelo por
// funcionalidade (DIDAX-RF-001). Só inclusão.
type AIRouteStore interface {
	// LatestAIRoutes devolve a versão vigente; nil quando nunca houve.
	LatestAIRoutes(ctx context.Context) (*airoute.Table, error)
	ListAIRoutes(ctx context.Context, limit int) ([]airoute.Table, error)
	// InsertAIRoutes grava uma versão nova; Conflict se a versão já existe.
	InsertAIRoutes(ctx context.Context, t airoute.Table) error
}
