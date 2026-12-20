// Package catalog lê as escolas cadastradas pelo backoffice atual.
package catalog

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Store grava a escola lida do backoffice.
type Store interface {
	FindSchoolBySlug(ctx context.Context, slug string) (school.School, error)
	InsertSchool(ctx context.Context, value school.School) error
}

type legacySchool struct {
	ID      string          `bson:"_id"`
	Name    string          `bson:"name"`
	Status  school.Status   `bson:"status"`
	Modules []school.Module `bson:"modules"`
}

// SyncLegacy importa para o sistema novo as escolas que o backoffice já cadastrou.
func SyncLegacy(ctx context.Context, store Store, uri, dbName string) error {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return err
	}
	defer client.Disconnect(ctx)
	cur, err := client.Database(dbName).Collection("schools").Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cur.Close(ctx)
	var docs []legacySchool
	if err := cur.All(ctx, &docs); err != nil {
		return err
	}
	for _, doc := range docs {
		slug := school.SlugFromLegacyID(doc.ID)
		if slug == "" {
			continue
		}
		if _, err := store.FindSchoolBySlug(ctx, slug); err == nil {
			continue
		}
		status := doc.Status
		if status == "" {
			status = school.StatusActive
		}
		if err := store.InsertSchool(ctx, school.School{
			ID: sys.NewID(), Slug: slug, Name: doc.Name, Status: status, Modules: doc.Modules,
		}); err != nil {
			return err
		}
	}
	return nil
}
