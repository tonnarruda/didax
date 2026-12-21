package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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

// CollAICallLog guarda uma linha por chamada ao modelo, com a hora exata:
// {_id, at, tenant_id, user_id, feature, model, ok, partial, priced, cost_micro_usd,
// stop_reason, refusal_category}.
// É o que permite descontar do saldo da Anthropic só o que foi gasto depois de
// um instante (conferência do saldo), não desde o começo do dia.
const CollAICallLog = "ai_call_log"

type aiCallLogDoc struct {
	ID           primitive.ObjectID `bson:"_id"`
	At           time.Time          `bson:"at"`
	TenantID     string             `bson:"tenant_id"`
	UserID       string             `bson:"user_id,omitempty"`
	Feature      string             `bson:"feature"`
	Provider     string             `bson:"provider,omitempty"`
	Model        string             `bson:"model"`
	OK           bool               `bson:"ok"`
	Partial      bool               `bson:"partial,omitempty"`
	Priced       bool               `bson:"priced"`
	InputTokens  int64              `bson:"input_tokens"`
	OutputTokens int64              `bson:"output_tokens"`
	CostMicroUSD int64              `bson:"cost_micro_usd"`
	// Cache de prompt da chamada (P3, RF-06): InputTokens já soma os dois;
	// aqui ficam separados para medir o acerto do cache por chamada.
	CacheReadTokens  int64 `bson:"cache_read_tokens,omitempty"`
	CacheWriteTokens int64 `bson:"cache_write_tokens,omitempty"`
	// Diagnóstico da falha sem ir ao log do servidor: como o modelo parou e,
	// na recusa, a política que a motivou.
	StopReason      string `bson:"stop_reason,omitempty"`
	RefusalCategory string `bson:"refusal_category,omitempty"`
}

type aiUsageDoc struct {
	ID       string `bson:"_id"`
	TenantID string `bson:"tenant_id"`
	Day      string `bson:"day"`
	Feature  string `bson:"feature"`
	Provider string `bson:"provider,omitempty"`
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
	// ErrorCostMicroUSD: parte de CostMicroUSD gasta em chamadas que falharam.
	ErrorCostMicroUSD int64 `bson:"error_cost_micro_usd"`
}

func (r *Repo) ensureUsageIndexes(ctx context.Context) error {
	if _, err := r.aiUsage.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "day", Value: 1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAIUsage, err)
	}
	if _, err := r.aiCallLog.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "at", Value: 1}}}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollAICallLog, err)
	}
	return nil
}

// RecordAICall grava a chamada com a hora exata e soma chamada, tokens e
// custo no total do dia num upsert com $inc (atômico).
func (r *Repo) RecordAICall(ctx context.Context, call ports.AICall) error {
	if _, err := r.aiCallLog.InsertOne(ctx, aiCallLogDoc{
		ID: primitive.NewObjectID(), At: call.At.UTC(), TenantID: call.TenantID, UserID: call.UserID,
		Feature: string(call.Feature), Provider: call.Provider, Model: call.Model, OK: call.OK, Partial: call.Partial, Priced: call.Priced,
		InputTokens: call.Tokens.Input + call.Tokens.CacheRead + call.Tokens.CacheWrite, OutputTokens: call.Tokens.Output,
		CostMicroUSD: call.CostMicroUSD, CacheReadTokens: call.Tokens.CacheRead, CacheWriteTokens: call.Tokens.CacheWrite,
		StopReason: call.StopReason, RefusalCategory: call.RefusalCategory,
	}); err != nil {
		return err
	}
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
		inc["error_cost_micro_usd"] = call.CostMicroUSD
	}
	if !call.Priced {
		inc["unpriced"] = 1
	}
	_, err := r.aiUsage.UpdateOne(ctx,
		bson.M{"_id": call.TenantID + "|" + call.UserID + "|" + day + "|" + string(call.Feature) + "|" + call.Model},
		bson.M{"$inc": inc, "$setOnInsert": bson.M{
			"tenant_id": call.TenantID, "user_id": call.UserID, "day": day, "feature": string(call.Feature), "model": call.Model, "provider": call.Provider,
		}},
		options.Update().SetUpsert(true),
	)
	return err
}

// AIUsageSince devolve os totais por escola, usuário, dia, funcionalidade e modelo a partir de fromDay.
func (r *Repo) AIUsageSince(ctx context.Context, fromDay string) ([]ports.AIUsageDay, error) {
	ctx = CrossTenant(ctx, "painel do backoffice: uso de IA de todas as escolas")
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
			TenantID: d.TenantID, UserID: d.UserID, Day: d.Day, Feature: usage.Feature(d.Feature), Provider: d.Provider, Model: d.Model,
			Count: d.Count, Errors: d.Errors, Unpriced: d.Unpriced, CostMicroUSD: d.CostMicroUSD, ErrorCostMicroUSD: d.ErrorCostMicroUSD,
			Tokens: usage.Tokens{
				Input: d.InputTokens, Output: d.OutputTokens,
				CacheRead: d.CacheReadTokens, CacheWrite: d.CacheWriteTokens,
			},
		})
	}
	return out, cur.Err()
}

// AICostSince soma o custo das chamadas a partir do instante since (inclusive).
func (r *Repo) AICostSince(ctx context.Context, since time.Time) (ports.AICost, error) {
	ctx = CrossTenant(ctx, "conciliação do custo de IA da Didax, todas as escolas")
	cur, err := r.aiCallLog.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"at": bson.M{"$gte": since.UTC()}}}},
		{{Key: "$group", Value: bson.M{
			"_id":      nil,
			"calls":    bson.M{"$sum": 1},
			"cost":     bson.M{"$sum": "$cost_micro_usd"},
			"partial":  bson.M{"$sum": bson.M{"$cond": bson.A{"$partial", 1, 0}}},
			"unpriced": bson.M{"$sum": bson.M{"$cond": bson.A{"$priced", 0, 1}}},
		}}},
	})
	if err != nil {
		return ports.AICost{}, err
	}
	defer cur.Close(ctx)
	var out struct {
		Calls    int   `bson:"calls"`
		Cost     int64 `bson:"cost"`
		Partial  int   `bson:"partial"`
		Unpriced int   `bson:"unpriced"`
	}
	if cur.Next(ctx) {
		if err := cur.Decode(&out); err != nil {
			return ports.AICost{}, err
		}
	}
	return ports.AICost{Calls: out.Calls, CostMicroUSD: out.Cost, Partial: out.Partial, Unpriced: out.Unpriced}, cur.Err()
}
