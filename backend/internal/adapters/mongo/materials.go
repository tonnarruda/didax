package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collMaterials = "materials"

func (s *Store) materialsReady() {
	if s.materials == nil {
		s.materials = s.db.Collection(collMaterials)
	}
}

// EnsureMaterialIndexes cria os índices da Fase 8.
func (s *Store) EnsureMaterialIndexes(ctx context.Context) error {
	s.materialsReady()
	_, err := s.materials.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "ownerid", Value: 1}},
		Options: options.Index().SetName("materials_tenant_owner"),
	})
	return err
}

// DropMaterials apaga a coleção da Fase 8.
func (s *Store) DropMaterials(ctx context.Context) error {
	s.materialsReady()
	return s.materials.Drop(ctx)
}

// InsertMaterial grava o material.
func (s *Store) InsertMaterial(ctx context.Context, value material.Material) error {
	s.materialsReady()
	_, err := s.materials.InsertOne(ctx, value)
	return err
}

// UpdateMaterial substitui o material.
func (s *Store) UpdateMaterial(ctx context.Context, value material.Material) error {
	s.materialsReady()
	res, err := s.materials.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindMaterial busca o material na escola.
func (s *Store) FindMaterial(ctx context.Context, tenantID, id string) (material.Material, error) {
	s.materialsReady()
	var value material.Material
	err := s.materials.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListMaterials lista os materiais da escola.
func (s *Store) ListMaterials(ctx context.Context, tenantID string) ([]material.Material, error) {
	s.materialsReady()
	return findAll[material.Material](ctx, s.materials, bson.M{"tenantid": tenantID})
}

// DeleteMaterial apaga o material.
func (s *Store) DeleteMaterial(ctx context.Context, tenantID, id string) error {
	s.materialsReady()
	res, err := s.materials.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
