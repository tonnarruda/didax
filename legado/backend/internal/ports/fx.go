package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/fx"
)

// FXRateStore guarda o histórico de câmbio (DIDAX-BACKOFFICE-001 §3.6). Só
// inclusão: cotação gravada não muda nem sai.
type FXRateStore interface {
	AppendFXRate(ctx context.Context, r fx.Rate) error
	ListFXRates(ctx context.Context) ([]fx.Rate, error)
}
