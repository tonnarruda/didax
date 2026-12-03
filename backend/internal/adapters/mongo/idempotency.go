package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollIdempotentRequests guarda as requisições de IA com Idempotency-Key. O
// índice TTL em expires_at apaga as chaves vencidas.
const CollIdempotentRequests = "idempotent_requests"

type idempotentDoc struct {
	ID          string    `bson:"_id"`
	State       string    `bson:"state"`
	StartedAt   time.Time `bson:"started_at"`
	ExpiresAt   time.Time `bson:"expires_at"`
	Status      int       `bson:"status,omitempty"`
	ContentType string    `bson:"content_type,omitempty"`
	Body        []byte    `bson:"body,omitempty"`
}

func (r *Repo) ensureIdempotencyIndexes(ctx context.Context) error {
	if _, err := r.idempotent.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "expires_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollIdempotentRequests, err)
	}
	return nil
}

// BeginIdempotent insere a chave como pendente; se já existe, devolve o estado.
func (r *Repo) BeginIdempotent(ctx context.Context, key string, now, expiresAt time.Time) (*ports.IdempotentRecord, bool, error) {
	_, err := r.idempotent.InsertOne(ctx, idempotentDoc{ID: key, State: ports.IdempotentPending, StartedAt: now, ExpiresAt: expiresAt})
	if err == nil {
		return nil, true, nil
	}
	if !mongo.IsDuplicateKeyError(err) {
		return nil, false, err
	}
	var d idempotentDoc
	if err := r.idempotent.FindOne(ctx, bson.M{"_id": key}).Decode(&d); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			// Apagada entre o insert e a leitura (a outra falhou): tenta de novo.
			return r.BeginIdempotent(ctx, key, now, expiresAt)
		}
		return nil, false, err
	}
	return &ports.IdempotentRecord{Key: d.ID, State: d.State, StartedAt: d.StartedAt.UTC(),
		Status: d.Status, ContentType: d.ContentType, Body: d.Body}, false, nil
}

// TakeOverIdempotent assume a chave pendente parada desde startedAt (atômico).
func (r *Repo) TakeOverIdempotent(ctx context.Context, key string, startedAt, now time.Time) (bool, error) {
	res, err := r.idempotent.UpdateOne(ctx,
		bson.M{"_id": key, "state": ports.IdempotentPending, "started_at": startedAt},
		bson.M{"$set": bson.M{"started_at": now}})
	if err != nil {
		return false, err
	}
	return res.ModifiedCount == 1, nil
}

// CompleteIdempotent guarda a resposta de sucesso.
func (r *Repo) CompleteIdempotent(ctx context.Context, key string, status int, contentType string, body []byte) error {
	_, err := r.idempotent.UpdateOne(ctx, bson.M{"_id": key},
		bson.M{"$set": bson.M{"state": ports.IdempotentDone, "status": status, "content_type": contentType, "body": body}})
	return err
}

// AbortIdempotent apaga a chave pendente.
func (r *Repo) AbortIdempotent(ctx context.Context, key string) error {
	_, err := r.idempotent.DeleteOne(ctx, bson.M{"_id": key, "state": ports.IdempotentPending})
	return err
}
