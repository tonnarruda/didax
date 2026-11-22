package mongo

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollAIUsage guarda um documento por escola, usuário, dia, funcionalidade e
// modelo: {_id: tenant|usuário|dia|funcionalidade|modelo, count, errors,
// tokens, cost_micro_usd, unpriced}. Conta chamadas reais ao modelo. Substitui a coleção ai_usage, que contava requisições na rota e
// não sabia de onde vinham; ela não é mais lida nem escrita.
const CollAIUsage = "ai_calls"

type aiUsageDoc struct {
	ID       string `bson:"_id"`
	TenantID string `bson:"tenant_id"`
	Day      string `bson:"day"`
	Feature  string `bson:"feature"`
	Model    string `bson:"model"`
	UserID   string `bson:"user_id"`
	Count    int    `bson:"count"`
	Errors   int    `bson:"errors"`
	Unpriced int    `bson:"unpriced"`

	InputTokens      int64 `bson:"input_tokens"`
	OutputTokens     int64 `bson:"output_tokens"`
	CacheReadTokens  int64 `bson:"cache_read_tokens"`
	CacheWriteTokens int64 `bson:"cache_write_tokens"`
	CostMicroUSD     int64 `bson:"cost_micro_usd"`
}

func (r *Repo) ensureUsageIndexes(ctx context.Context) error {
	if _, err := r.aiUsage.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "day", Value: 1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAIUsage, err)
	}
	return nil
}

// RecordAICall soma chamada, tokens e custo num upsert com $inc (atômico).
func (r *Repo) RecordAICall(ctx context.Context, call ports.AICall) error {
	day := usage.Day(call.At)
	inc := bson.M{
		"count":              1,
		"input_tokens":       call.Tokens.Input,
		"output_tokens":      call.Tokens.Output,
		"cache_read_tokens":  call.Tokens.CacheRead,
		"cache_write_tokens": call.Tokens.CacheWrite,
		"cost_micro_usd":     call.CostMicroUSD,
	}
	if !call.OK {
		inc["errors"] = 1
	}
	if !call.Priced {
		inc["unpriced"] = 1
	}
	_, err := r.aiUsage.UpdateOne(ctx,
		bson.M{"_id": call.TenantID + "|" + call.UserID + "|" + day + "|" + string(call.Feature) + "|" + call.Model},
		bson.M{"$inc": inc, "$setOnInsert": bson.M{
			"tenant_id": call.TenantID, "user_id": call.UserID, "day": day, "feature": string(call.Feature), "model": call.Model,
		}},
		options.Update().SetUpsert(true),
	)
	return err
}

// AIUsageSince devolve os totais por escola, usuário, dia, funcionalidade e modelo a partir de fromDay.
func (r *Repo) AIUsageSince(ctx context.Context, fromDay string) ([]ports.AIUsageDay, error) {
	cur, err := r.aiUsage.Find(ctx, bson.M{"day": bson.M{"$gte": fromDay}},
		options.Find().SetSort(bson.D{
			{Key: "day", Value: 1}, {Key: "tenant_id", Value: 1}, {Key: "user_id", Value: 1}, {Key: "feature", Value: 1}, {Key: "model", Value: 1},
		}))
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
		out = append(out, ports.AIUsageDay{
			TenantID: d.TenantID, UserID: d.UserID, Day: d.Day, Feature: usage.Feature(d.Feature), Model: d.Model,
			Count: d.Count, Errors: d.Errors, Unpriced: d.Unpriced, CostMicroUSD: d.CostMicroUSD,
			Tokens: usage.Tokens{
				Input: d.InputTokens, Output: d.OutputTokens,
				CacheRead: d.CacheReadTokens, CacheWrite: d.CacheWriteTokens,
			},
		})
	}
	return out, cur.Err()
}
