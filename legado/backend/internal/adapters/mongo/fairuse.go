package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollBackofficeSettings guarda configurações do backoffice que valem para
// todas as escolas (ex.: limite do alerta de uso justo, SPEC-022 UJ-02).
const CollBackofficeSettings = "backoffice_settings"

const fairUseDocID = "fair_use"

var _ ports.FairUseSettings = (*Repo)(nil)

// FairUseThreshold devolve o limite do alerta; 0 se nunca configurado.
func (r *Repo) FairUseThreshold(ctx context.Context) (int64, error) {
	var d struct {
		MicroUSD int64 `bson:"threshold_micro_usd"`
	}
	err := r.schools.Database().Collection(CollBackofficeSettings).FindOne(ctx, bson.M{"_id": fairUseDocID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, nil
	}
	return d.MicroUSD, err
}

// SetFairUseThreshold grava o limite do alerta.
func (r *Repo) SetFairUseThreshold(ctx context.Context, microUSD int64, at time.Time) error {
	_, err := r.schools.Database().Collection(CollBackofficeSettings).UpdateOne(ctx, bson.M{"_id": fairUseDocID},
		bson.M{"$set": bson.M{"threshold_micro_usd": microUSD, "updated_at": at}}, options.Update().SetUpsert(true))
	return err
}
