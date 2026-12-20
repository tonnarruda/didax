package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collInterventions = "interventions"

func (s *Store) interventionsReady() {
	if s.interventions == nil {
		s.interventions = s.db.Collection(collInterventions)
	}
}

// EnsurePhase10Indexes cria os índices da Fase 10.
func (s *Store) EnsurePhase10Indexes(ctx context.Context) error {
	s.interventionsReady()
	_, err := s.interventions.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "classid", Value: 1}},
		Options: options.Index().SetName("interventions_tenant_class"),
	})
	return err
}

// InsertIntervention grava a intervenção.
func (s *Store) InsertIntervention(ctx context.Context, value intervention.Intervention) error {
	s.interventionsReady()
	_, err := s.interventions.InsertOne(ctx, value)
	return err
}

// UpdateIntervention substitui a intervenção.
func (s *Store) UpdateIntervention(ctx context.Context, value intervention.Intervention) error {
	s.interventionsReady()
	res, err := s.interventions.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindIntervention busca a intervenção na escola.
func (s *Store) FindIntervention(ctx context.Context, tenantID, id string) (intervention.Intervention, error) {
	s.interventionsReady()
	var value intervention.Intervention
	err := s.interventions.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListInterventions lista as intervenções da escola.
func (s *Store) ListInterventions(ctx context.Context, tenantID string) ([]intervention.Intervention, error) {
	s.interventionsReady()
	return findAll[intervention.Intervention](ctx, s.interventions, bson.M{"tenantid": tenantID})
}
