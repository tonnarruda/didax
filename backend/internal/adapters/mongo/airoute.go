package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// CollAIRoutes são as versões da rota de IA por funcionalidade. O _id é a versão.
const CollAIRoutes = "ai_routes"

type aiRouteDoc struct {
	Provider string `bson:"provider"`
	Model    string `bson:"model"`
}

type aiRouteTableDoc struct {
	Version int                   `bson:"_id"`
	Routes  map[string]aiRouteDoc `bson:"routes"`
	At      time.Time             `bson:"at"`
	By      string                `bson:"by"`
	Note    string                `bson:"note,omitempty"`
}

func (d aiRouteTableDoc) toDomain() airoute.Table {
	m := make(map[string]airoute.Assignment, len(d.Routes))
	for k, v := range d.Routes {
		m[k] = airoute.Assignment{Provider: v.Provider, Model: v.Model}
	}
	return airoute.Table{Version: d.Version, Routes: m, At: d.At.UTC(), By: d.By, Note: d.Note}
}

// LatestAIRoutes devolve a versão vigente.
func (r *Repo) LatestAIRoutes(ctx context.Context) (*airoute.Table, error) {
	var d aiRouteTableDoc
	err := r.aiRoutes.FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "_id", Value: -1}})).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t := d.toDomain()
	return &t, nil
}

// ListAIRoutes devolve as últimas versões, a mais nova primeiro.
func (r *Repo) ListAIRoutes(ctx context.Context, limit int) ([]airoute.Table, error) {
	opts := options.Find().SetSort(bson.D{{Key: "_id", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := r.aiRoutes.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]airoute.Table, 0)
	for cur.Next(ctx) {
		var d aiRouteTableDoc
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, d.toDomain())
	}
	return out, cur.Err()
}

// InsertAIRoutes grava a versão; a versão é o _id, então duas gravações da
// mesma versão não passam as duas.
func (r *Repo) InsertAIRoutes(ctx context.Context, t airoute.Table) error {
	m := make(map[string]aiRouteDoc, len(t.Routes))
	for k, v := range t.Routes {
		m[k] = aiRouteDoc{Provider: v.Provider, Model: v.Model}
	}
	_, err := r.aiRoutes.InsertOne(ctx, aiRouteTableDoc{Version: t.Version, Routes: m, At: t.At, By: t.By, Note: t.Note})
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("outra pessoa salvou a configuração antes: recarregue e confira")
	}
	return err
}
