package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollAIBudgets guarda a franquia mensal de IA de cada escola ({_id:
// escola|config}) e o consumo de cada mês ({_id: escola|AAAA-MM}).
const CollAIBudgets = "ai_budgets"

const aiBudgetConfig = "config"

var _ ports.AIBudgetStore = (*Repo)(nil)

type aiBudgetDoc struct {
	ID            string    `bson:"_id"`
	TenantID      string    `bson:"tenant_id"`
	Kind          string    `bson:"kind"` // config | month
	MonthlyCents  int64     `bson:"monthly_cents,omitempty"`
	Month         string    `bson:"month,omitempty"`
	SpentMicroUSD int64     `bson:"spent_micro_usd,omitempty"`
	ExtraCents    int64     `bson:"extra_cents,omitempty"`
	UpdatedAt     time.Time `bson:"updated_at"`
	UpdatedBy     string    `bson:"updated_by,omitempty"`
}

func (r *Repo) aiBudgetColl() *mongo.Collection {
	return r.schools.Database().Collection(CollAIBudgets)
}

func aiBudgetID(tenantID, suffix string) string { return tenantID + "|" + suffix }

// FindAIBudget devolve a franquia da escola; ok false se nunca configurada.
func (r *Repo) FindAIBudget(ctx context.Context, tenantID string) (ports.AIBudget, bool, error) {
	var d aiBudgetDoc
	err := r.aiBudgetColl().FindOne(ctx, bson.M{"_id": aiBudgetID(tenantID, aiBudgetConfig)}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ports.AIBudget{TenantID: tenantID}, false, nil
	}
	if err != nil {
		return ports.AIBudget{}, false, err
	}
	return ports.AIBudget{TenantID: tenantID, MonthlyCents: d.MonthlyCents, UpdatedAt: d.UpdatedAt, UpdatedBy: d.UpdatedBy}, true, nil
}

// PutAIBudget grava a franquia da escola.
func (r *Repo) PutAIBudget(ctx context.Context, b ports.AIBudget) error {
	_, err := r.aiBudgetColl().UpdateOne(ctx, bson.M{"_id": aiBudgetID(b.TenantID, aiBudgetConfig)},
		bson.M{"$set": bson.M{"tenant_id": b.TenantID, "kind": "config", "monthly_cents": b.MonthlyCents,
			"updated_at": b.UpdatedAt.UTC(), "updated_by": b.UpdatedBy}},
		options.Update().SetUpsert(true))
	return err
}

// ListAIBudgets lista as franquias de todas as escolas.
func (r *Repo) ListAIBudgets(ctx context.Context) ([]ports.AIBudget, error) {
	ctx = CrossTenant(ctx, "backoffice: franquias de IA de todas as escolas")
	cur, err := r.aiBudgetColl().Find(ctx, bson.M{"kind": "config"})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []ports.AIBudget{}
	for cur.Next(ctx) {
		var d aiBudgetDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, ports.AIBudget{TenantID: d.TenantID, MonthlyCents: d.MonthlyCents, UpdatedAt: d.UpdatedAt, UpdatedBy: d.UpdatedBy})
	}
	return out, cur.Err()
}

// AIBudgetMonth devolve o consumo do mês; zerado se não houve.
func (r *Repo) AIBudgetMonth(ctx context.Context, tenantID, month string) (ports.AIBudgetMonth, error) {
	out := ports.AIBudgetMonth{TenantID: tenantID, Month: month}
	var d aiBudgetDoc
	err := r.aiBudgetColl().FindOne(ctx, bson.M{"_id": aiBudgetID(tenantID, month)}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.SpentMicroUSD, out.ExtraCents = d.SpentMicroUSD, d.ExtraCents
	return out, nil
}

// AddAIBudgetSpend soma custo ao mês com $inc (atômico).
func (r *Repo) AddAIBudgetSpend(ctx context.Context, tenantID, month string, microUSD int64) error {
	return r.incAIBudgetMonth(ctx, tenantID, month, "spent_micro_usd", microUSD)
}

// AddAIBudgetExtra soma valor extra liberado no mês com $inc (atômico).
func (r *Repo) AddAIBudgetExtra(ctx context.Context, tenantID, month string, cents int64) error {
	return r.incAIBudgetMonth(ctx, tenantID, month, "extra_cents", cents)
}

func (r *Repo) incAIBudgetMonth(ctx context.Context, tenantID, month, field string, v int64) error {
	if strings.TrimSpace(tenantID) == "" {
		return nil
	}
	_, err := r.aiBudgetColl().UpdateOne(ctx, bson.M{"_id": aiBudgetID(tenantID, month)},
		bson.M{"$inc": bson.M{field: v}, "$set": bson.M{"updated_at": time.Now().UTC()},
			"$setOnInsert": bson.M{"tenant_id": tenantID, "kind": "month", "month": month}},
		options.Update().SetUpsert(true))
	return err
}
