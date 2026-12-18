package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/fx"
)

// CollFXRates é o histórico de câmbio do backoffice (§3.6). Só inclusão.
const CollFXRates = "fx_rates"

type fxRateDoc struct {
	ID             string    `bson:"_id"`
	BRLPerUSDCents int64     `bson:"brl_per_usd_cents"`
	ValidFrom      string    `bson:"valid_from"`
	Note           string    `bson:"note,omitempty"`
	CreatedAt      time.Time `bson:"created_at"`
	CreatedBy      string    `bson:"created_by"`
}

// AppendFXRate inclui uma cotação.
func (r *Repo) AppendFXRate(ctx context.Context, x fx.Rate) error {
	_, err := r.fxRates.InsertOne(ctx, fxRateDoc{
		ID: x.ID, BRLPerUSDCents: x.BRLPerUSDCents, ValidFrom: x.ValidFrom, Note: x.Note,
		CreatedAt: x.CreatedAt, CreatedBy: x.CreatedBy,
	})
	return err
}

// ListFXRates devolve todas as cotações, na ordem de vigência.
func (r *Repo) ListFXRates(ctx context.Context) ([]fx.Rate, error) {
	cur, err := r.fxRates.Find(ctx, bson.M{},
		options.Find().SetSort(bson.D{{Key: "valid_from", Value: 1}, {Key: "created_at", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]fx.Rate, 0)
	for cur.Next(ctx) {
		var d fxRateDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, fx.Rate{ID: d.ID, BRLPerUSDCents: d.BRLPerUSDCents, ValidFrom: d.ValidFrom, Note: d.Note,
			CreatedAt: d.CreatedAt.UTC(), CreatedBy: d.CreatedBy})
	}
	return out, cur.Err()
}
