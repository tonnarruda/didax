package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollAppSecrets guarda segredos gerados pela própria API (hoje, a chave do
// QR das folhas de resposta). Um documento por segredo, _id = nome.
const CollAppSecrets = "app_secrets"

const sheetKeyID = "sheet_token_key"

type appSecretDoc struct {
	ID        string    `bson:"_id"`
	Value     []byte    `bson:"value"`
	CreatedAt time.Time `bson:"created_at"`
}

// LoadOrCreateSheetKey grava candidate se não houver chave e devolve a gravada.
// Insert com _id fixo: na corrida entre instâncias, a segunda leva chave
// duplicada e lê a da primeira.
func (r *Repo) LoadOrCreateSheetKey(ctx context.Context, candidate []byte) ([]byte, error) {
	coll := r.plans.Database().Collection(CollAppSecrets)
	_, err := coll.InsertOne(ctx, appSecretDoc{ID: sheetKeyID, Value: candidate, CreatedAt: time.Now().UTC()})
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return nil, fmt.Errorf("mongo: gravar chave das folhas: %w", err)
	}
	var d appSecretDoc
	if err := coll.FindOne(ctx, bson.M{"_id": sheetKeyID}).Decode(&d); err != nil {
		return nil, fmt.Errorf("mongo: ler chave das folhas: %w", err)
	}
	if len(d.Value) != 32 {
		return nil, fmt.Errorf("mongo: chave das folhas inválida (%d bytes)", len(d.Value))
	}
	return d.Value, nil
}

var _ ports.SheetKeyStore = (*Repo)(nil)
