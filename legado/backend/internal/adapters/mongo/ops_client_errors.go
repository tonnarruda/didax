package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/ops"
)

// CollOpsClientErrors guarda a contagem das respostas 4xx por minuto (F0-07).
const CollOpsClientErrors = "ops_client_errors"

func (r *Repo) ensureClientErrorIndexes(ctx context.Context) error {
	_, err := r.opsClientErrors.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "minute", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(opsRetention.Seconds()))},
	})
	if err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollOpsClientErrors, err)
	}
	return nil
}

// AddClientErrors soma os baldes aos já gravados (o mesmo minuto pode chegar
// em mais de uma gravação, ou de mais de uma instância).
func (r *Repo) AddClientErrors(ctx context.Context, buckets []ops.ClientErrorBucket) error {
	if len(buckets) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(buckets))
	for _, b := range buckets {
		schools := b.Schools
		if schools == nil {
			schools = []string{}
		}
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": b.Key()}).
			SetUpdate(bson.M{
				"$setOnInsert": bson.M{"minute": b.Minute.UTC(), "method": b.Method, "route": b.Route, "status": b.Status, "code": b.Code},
				"$inc":         bson.M{"count": b.Count},
				"$addToSet":    bson.M{"schools": bson.M{"$each": schools}},
				"$max":         bson.M{"last_at": b.LastAt.UTC()},
			}).
			SetUpsert(true))
	}
	_, err := r.opsClientErrors.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return err
}

// ClientErrorGroups soma os baldes desde since por rota, status e código.
func (r *Repo) ClientErrorGroups(ctx context.Context, since time.Time, limit int) ([]ops.ClientErrorGroup, int, error) {
	cur, err := r.opsClientErrors.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"minute": bson.M{"$gte": since.UTC().Truncate(time.Minute)}}}},
		{{Key: "$facet", Value: bson.M{
			"groups": bson.A{
				bson.M{"$group": bson.M{
					"_id":     bson.M{"method": "$method", "route": "$route", "status": "$status", "code": "$code"},
					"count":   bson.M{"$sum": "$count"},
					"schools": bson.M{"$push": "$schools"},
					"last_at": bson.M{"$max": "$last_at"},
				}},
				bson.M{"$sort": bson.D{{Key: "count", Value: -1}, {Key: "last_at", Value: -1}}},
				bson.M{"$limit": limit},
			},
			"total": bson.A{bson.M{"$group": bson.M{"_id": nil, "n": bson.M{"$sum": "$count"}}}},
		}}},
	})
	if err != nil {
		return nil, 0, err
	}
	var rows []struct {
		Groups []struct {
			ID struct {
				Method string `bson:"method"`
				Route  string `bson:"route"`
				Status int    `bson:"status"`
				Code   string `bson:"code"`
			} `bson:"_id"`
			Count   int        `bson:"count"`
			Schools [][]string `bson:"schools"`
			LastAt  time.Time  `bson:"last_at"`
		} `bson:"groups"`
		Total []struct {
			N int `bson:"n"`
		} `bson:"total"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		return nil, 0, nil
	}
	out := make([]ops.ClientErrorGroup, 0, len(rows[0].Groups))
	for _, g := range rows[0].Groups {
		seen := map[string]bool{}
		for _, list := range g.Schools {
			for _, s := range list {
				if s != "" {
					seen[s] = true
				}
			}
		}
		out = append(out, ops.ClientErrorGroup{Method: g.ID.Method, Route: g.ID.Route, Status: g.ID.Status, Code: g.ID.Code,
			Count: g.Count, Schools: len(seen), LastAt: g.LastAt.UTC()})
	}
	total := 0
	if len(rows[0].Total) > 0 {
		total = rows[0].Total[0].N
	}
	return out, total, nil
}
