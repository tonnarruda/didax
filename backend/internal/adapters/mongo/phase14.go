package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// EnsurePhase14Indexes cria os índices da Fase 14.
func (s *Store) EnsurePhase14Indexes(ctx context.Context) error {
	_, err := s.db.Collection("guardian_links").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "guardianid", Value: 1}},
		Options: options.Index().SetName("guardian_links_tenant"),
	})
	return err
}

func (s *Store) InsertGuardianLink(ctx context.Context, value guardian.Link) error {
	return insertLit(ctx, s.db.Collection("guardian_links"), value)
}

func (s *Store) UpdateGuardianLink(ctx context.Context, value guardian.Link) error {
	return replaceLit(ctx, s.db.Collection("guardian_links"), value.ID, value.TenantID, value)
}

func (s *Store) FindGuardianLink(ctx context.Context, tenantID, id string) (guardian.Link, error) {
	return findLit[guardian.Link](ctx, s.db.Collection("guardian_links"), tenantID, id)
}

func (s *Store) ListGuardianLinks(ctx context.Context, tenantID string) ([]guardian.Link, error) {
	return findAll[guardian.Link](ctx, s.db.Collection("guardian_links"), bson.M{"tenantid": tenantID})
}

// DeleteStudent apaga o aluno da escola.
func (s *Store) DeleteStudent(ctx context.Context, tenantID, id string) error {
	s.campusReady()
	res, err := s.students.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
