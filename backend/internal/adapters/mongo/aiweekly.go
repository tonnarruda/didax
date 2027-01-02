package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CollAIWeeklyActions conta as ações de IA por pessoa e semana:
// {_id: escola|usuário|semana, count}.
const CollAIWeeklyActions = "ai_weekly_actions"

var _ ports.WeeklyAIActions = (*Repo)(nil)

func weeklyID(tenantID, userID, week string) string { return tenantID + "|" + userID + "|" + week }

func (r *Repo) weeklyColl() *mongo.Collection {
	return r.schools.Database().Collection(CollAIWeeklyActions)
}

// AddWeeklyAIAction soma 1 se count < limit. Com o documento já no limite, o
// upsert tenta inserir o mesmo _id e o Mongo recusa (chave duplicada): é o
// "sem saldo", atômico mesmo com duas requisições ao mesmo tempo.
func (r *Repo) AddWeeklyAIAction(ctx context.Context, tenantID, userID, week string, limit int) (bool, error) {
	if limit < 1 {
		return false, nil
	}
	_, err := r.weeklyColl().UpdateOne(ctx,
		bson.M{"_id": weeklyID(tenantID, userID, week), "count": bson.M{"$lt": limit}},
		bson.M{"$inc": bson.M{"count": 1}, "$set": bson.M{"updated_at": time.Now().UTC()},
			"$setOnInsert": bson.M{"tenant_id": tenantID, "user_id": userID, "week": week}},
		options.Update().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}

// UndoWeeklyAIAction desconta 1, sem passar de zero.
func (r *Repo) UndoWeeklyAIAction(ctx context.Context, tenantID, userID, week string) error {
	_, err := r.weeklyColl().UpdateOne(ctx, bson.M{"_id": weeklyID(tenantID, userID, week), "count": bson.M{"$gt": 0}},
		bson.M{"$inc": bson.M{"count": -1}})
	return err
}
