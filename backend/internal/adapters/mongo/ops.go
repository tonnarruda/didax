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

// CollOpsErrorEvents guarda as falhas da API para o backoffice (F0-07).
const CollOpsErrorEvents = "ops_error_events"

// opsRetention é quanto tempo um evento de erro fica guardado.
const opsRetention = 30 * 24 * time.Hour

type errorEventDoc struct {
	At          time.Time `bson:"at"`
	Fingerprint string    `bson:"fingerprint"`
	RequestID   string    `bson:"request_id"`
	Method      string    `bson:"method"`
	Route       string    `bson:"route"`
	Status      int       `bson:"status"`
	Code        string    `bson:"code"`
	Message     string    `bson:"message,omitempty"`
	CauseType   string    `bson:"cause_type,omitempty"`
	CauseDetail string    `bson:"cause_detail,omitempty"`
	TenantID    string    `bson:"school_id,omitempty"`
	Role        string    `bson:"role,omitempty"`
	Stack       string    `bson:"stack,omitempty"`
}

func (r *Repo) opsEvents() *mongo.Collection { return r.opsErrors }

func (r *Repo) ensureOpsIndexes(ctx context.Context) error {
	_, err := r.opsEvents().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(opsRetention.Seconds()))},
		{Keys: bson.D{{Key: "fingerprint", Value: 1}, {Key: "at", Value: -1}}},
	})
	if err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollOpsErrorEvents, err)
	}
	return nil
}

// InsertErrorEvents grava os eventos de uma vez.
func (r *Repo) InsertErrorEvents(ctx context.Context, events []ops.ErrorEvent) error {
	if len(events) == 0 {
		return nil
	}
	docs := make([]any, 0, len(events))
	for _, e := range events {
		docs = append(docs, errorEventDoc{
			At: e.At.UTC(), Fingerprint: e.Fingerprint(), RequestID: e.RequestID, Method: e.Method, Route: e.Route,
			Status: e.Status, Code: e.Code, Message: e.Message, CauseType: e.CauseType, CauseDetail: e.CauseDetail, TenantID: e.TenantID,
			Role: e.Role, Stack: e.Stack,
		})
	}
	_, err := r.opsEvents().InsertMany(ctx, docs, options.InsertMany().SetOrdered(false))
	return err
}

// ErrorGroups agrupa os eventos desde since por causa.
func (r *Repo) ErrorGroups(ctx context.Context, since time.Time, limit int) ([]ops.ErrorGroup, error) {
	cur, err := r.opsEvents().Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"at": bson.M{"$gte": since.UTC()}}}},
		{{Key: "$sort", Value: bson.D{{Key: "at", Value: 1}}}},
		{{Key: "$group", Value: bson.M{
			"_id":             "$fingerprint",
			"method":          bson.M{"$last": "$method"},
			"route":           bson.M{"$last": "$route"},
			"status":          bson.M{"$last": "$status"},
			"code":            bson.M{"$last": "$code"},
			"message":         bson.M{"$last": "$message"},
			"count":           bson.M{"$sum": 1},
			"schools":         bson.M{"$addToSet": "$school_id"},
			"first_at":        bson.M{"$first": "$at"},
			"last_at":         bson.M{"$last": "$at"},
			"last_request_id": bson.M{"$last": "$request_id"},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "last_at", Value: -1}}}},
		{{Key: "$limit", Value: limit}},
	})
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Fingerprint   string    `bson:"_id"`
		Method        string    `bson:"method"`
		Route         string    `bson:"route"`
		Status        int       `bson:"status"`
		Code          string    `bson:"code"`
		Message       string    `bson:"message"`
		Count         int       `bson:"count"`
		Schools       []any     `bson:"schools"`
		FirstAt       time.Time `bson:"first_at"`
		LastAt        time.Time `bson:"last_at"`
		LastRequestID string    `bson:"last_request_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := make([]ops.ErrorGroup, 0, len(rows))
	for _, x := range rows {
		schools := 0
		for _, s := range x.Schools {
			if v, ok := s.(string); ok && v != "" {
				schools++
			}
		}
		out = append(out, ops.ErrorGroup{Fingerprint: x.Fingerprint, Method: x.Method, Route: x.Route, Status: x.Status,
			Code: x.Code, Message: x.Message, Count: x.Count, Schools: schools, FirstAt: x.FirstAt.UTC(), LastAt: x.LastAt.UTC(),
			LastRequestID: x.LastRequestID})
	}
	return out, nil
}

// ErrorEvents lista as ocorrências de uma causa.
func (r *Repo) ErrorEvents(ctx context.Context, fingerprint string, since time.Time, limit int) ([]ops.ErrorEvent, error) {
	cur, err := r.opsEvents().Find(ctx, bson.M{"fingerprint": fingerprint, "at": bson.M{"$gte": since.UTC()}},
		options.Find().SetSort(bson.D{{Key: "at", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	var docs []errorEventDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	out := make([]ops.ErrorEvent, 0, len(docs))
	for _, d := range docs {
		out = append(out, ops.ErrorEvent{At: d.At.UTC(), RequestID: d.RequestID, Method: d.Method, Route: d.Route, Status: d.Status,
			Code: d.Code, Message: d.Message, CauseType: d.CauseType, CauseDetail: d.CauseDetail, TenantID: d.TenantID, Role: d.Role, Stack: d.Stack})
	}
	return out, nil
}

// Ping confere se o banco responde (healthz e backoffice).
func (r *Repo) Ping(ctx context.Context) error {
	return r.opsErrors.Database().Client().Ping(ctx, nil)
}
