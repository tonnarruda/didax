package mongo

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
)

const CollBNCC = "bncc_skills"

type bnccDoc struct {
	Code          string `bson:"_id"`
	Stage         string `bson:"stage,omitempty"`
	Description   string `bson:"description"`
	SourcePage    int    `bson:"source_page,omitempty"`
	Years         string `bson:"years,omitempty"`
	YearsLabel    string `bson:"years_label,omitempty"`
	Component     string `bson:"component,omitempty"`
	ComponentName string `bson:"component_name,omitempty"`
	Area          string `bson:"area,omitempty"`
	AreaName      string `bson:"area_name,omitempty"`
	AgeGroup      string `bson:"age_group,omitempty"`
	Field         string `bson:"field,omitempty"`
	FieldName     string `bson:"field_name,omitempty"`
}

// SeedBNCC grava (ou atualiza) o catálogo BNCC a partir do JSON. Idempotente:
// usa upsert por código. Se a coleção já tem a mesma quantidade, não reescreve.
func (r *Repo) SeedBNCC(ctx context.Context, skills []bncc.Skill) (int, error) {
	coll := r.plans.Database().Collection(CollBNCC)

	n, err := coll.CountDocuments(ctx, bson.M{})
	if err != nil {
		return 0, fmt.Errorf("mongo: contar bncc: %w", err)
	}
	if n == int64(len(skills)) && len(skills) > 0 {
		return 0, nil
	}

	models := make([]mongo.WriteModel, 0, len(skills))
	for _, s := range skills {
		doc := bnccDoc{
			Code: s.Code, Stage: s.Stage, Description: s.Description,
			SourcePage: s.SourcePage, Years: s.Years, YearsLabel: s.YearsLabel,
			Component: s.Component, ComponentName: s.ComponentName,
			Area: s.Area, AreaName: s.AreaName,
			AgeGroup: s.AgeGroup, Field: s.Field, FieldName: s.FieldName,
		}
		models = append(models, mongo.NewReplaceOneModel().
			SetFilter(bson.M{"_id": s.Code}).
			SetReplacement(doc).
			SetUpsert(true))
	}

	const batch = 500
	upserted := 0
	for i := 0; i < len(models); i += batch {
		end := i + batch
		if end > len(models) {
			end = len(models)
		}
		res, err := coll.BulkWrite(ctx, models[i:end], options.BulkWrite().SetOrdered(false))
		if err != nil {
			return upserted, fmt.Errorf("mongo: seed bncc: %w", err)
		}
		upserted += int(res.UpsertedCount + res.ModifiedCount + res.InsertedCount)
	}

	_, err = coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "stage", Value: 1}, {Key: "component", Value: 1}, {Key: "years", Value: 1}}},
		{Keys: bson.D{{Key: "stage", Value: 1}, {Key: "area", Value: 1}}},
	})
	if err != nil {
		return upserted, fmt.Errorf("mongo: índices bncc: %w", err)
	}
	return upserted, nil
}
