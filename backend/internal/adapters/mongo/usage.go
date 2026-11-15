package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollAIUsage guarda um documento por escola e dia: {_id: tenant|dia, count}.
const CollAIUsage = "ai_usage"

type aiUsageDoc struct {
	ID       string `bson:"_id"`
	TenantID string `bson:"tenant_id"`
	Day      string `bson:"day"`
	Count    int    `bson:"count"`
}

func (r *Repo) ensureUsageIndexes(ctx context.Context) error {
	if _, err := r.aiUsage.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "day", Value: 1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAIUsage, err)
	}
	return nil
}

// RecordAIUsage soma uma chamada num upsert com $inc (atômico).
func (r *Repo) RecordAIUsage(ctx context.Context, tenantID string, at time.Time) error {
	day := usage.Day(at)
	_, err := r.aiUsage.UpdateOne(ctx,
		bson.M{"_id": tenantID + "|" + day},
		bson.M{"$inc": bson.M{"count": 1}, "$setOnInsert": bson.M{"tenant_id": tenantID, "day": day}},
		options.Update().SetUpsert(true),
	)
	return err
}

// AIUsageSince devolve os totais por escola e dia a partir de fromDay.
func (r *Repo) AIUsageSince(ctx context.Context, fromDay string) ([]ports.AIUsageDay, error) {
	cur, err := r.aiUsage.Find(ctx, bson.M{"day": bson.M{"$gte": fromDay}},
		options.Find().SetSort(bson.D{{Key: "day", Value: 1}, {Key: "tenant_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]ports.AIUsageDay, 0)
	for cur.Next(ctx) {
		var d aiUsageDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, ports.AIUsageDay{TenantID: d.TenantID, Day: d.Day, Count: d.Count})
	}
	return out, cur.Err()
}
