package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/tonnarruda/didax/backend/internal/domain/modelprice"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// CollModelPrices é o cadastro de preços dos modelos. Só inclusão.
const CollModelPrices = "model_prices"

type ratesDoc struct {
	Input      float64 `bson:"input"`
	Output     float64 `bson:"output"`
	CacheRead  float64 `bson:"cache_read"`
	CacheWrite float64 `bson:"cache_write"`
}

type modelPriceDoc struct {
	ID              string    `bson:"_id"`
	Provider        string    `bson:"provider"`
	Model           string    `bson:"model"`
	Rates           ratesDoc  `bson:"rates"`
	LongPromptAbove int64     `bson:"long_prompt_above,omitempty"`
	LongPrompt      *ratesDoc `bson:"long_prompt,omitempty"`
	ValidFrom       string    `bson:"valid_from"`
	Note            string    `bson:"note,omitempty"`
	CreatedAt       time.Time `bson:"created_at"`
	CreatedBy       string    `bson:"created_by"`
}

func toRatesDoc(r usage.Rates) ratesDoc {
	return ratesDoc{Input: r.Input, Output: r.Output, CacheRead: r.CacheRead, CacheWrite: r.CacheWrite}
}

func (d ratesDoc) domain() usage.Rates {
	return usage.Rates{Input: d.Input, Output: d.Output, CacheRead: d.CacheRead, CacheWrite: d.CacheWrite}
}

// AppendModelPrices inclui preços.
func (r *Repo) AppendModelPrices(ctx context.Context, ps []modelprice.Price) error {
	docs := make([]any, 0, len(ps))
	for _, p := range ps {
		d := modelPriceDoc{ID: p.ID, Provider: p.Provider, Model: p.Model, Rates: toRatesDoc(p.Rates),
			LongPromptAbove: p.LongPromptAbove, ValidFrom: p.ValidFrom, Note: p.Note, CreatedAt: p.CreatedAt, CreatedBy: p.CreatedBy}
		if p.LongPrompt != nil {
			lp := toRatesDoc(*p.LongPrompt)
			d.LongPrompt = &lp
		}
		docs = append(docs, d)
	}
	if len(docs) == 0 {
		return nil
	}
	_, err := r.modelPrices.InsertMany(ctx, docs)
	return err
}

// ListModelPrices devolve todos os preços.
func (r *Repo) ListModelPrices(ctx context.Context) ([]modelprice.Price, error) {
	cur, err := r.modelPrices.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]modelprice.Price, 0)
	for cur.Next(ctx) {
		var d modelPriceDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		p := modelprice.Price{ID: d.ID, Provider: d.Provider, Model: d.Model, Rates: d.Rates.domain(),
			LongPromptAbove: d.LongPromptAbove, ValidFrom: d.ValidFrom, Note: d.Note, CreatedAt: d.CreatedAt.UTC(), CreatedBy: d.CreatedBy}
		if d.LongPrompt != nil {
			lp := d.LongPrompt.domain()
			p.LongPrompt = &lp
		}
		out = append(out, p)
	}
	return out, cur.Err()
}
