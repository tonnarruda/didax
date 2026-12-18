package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
)

// ModelPriceStore guarda o cadastro de preços dos modelos (DIDAX-RF-001). Só inclusão.
type ModelPriceStore interface {
	AppendModelPrices(ctx context.Context, ps []modelprice.Price) error
	ListModelPrices(ctx context.Context) ([]modelprice.Price, error)
}
