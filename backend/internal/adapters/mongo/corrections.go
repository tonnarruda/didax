package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	collCorrections = "corrections"
	collScanBatches = "scan_batches"
	collScanPages   = "scan_pages"
)

func (s *Store) correctionsReady() {
	if s.corrections == nil {
		s.corrections = s.db.Collection(collCorrections)
	}
	if s.scanBatches == nil {
		s.scanBatches = s.db.Collection(collScanBatches)
	}
	if s.scanPages == nil {
		s.scanPages = s.db.Collection(collScanPages)
	}
}

// EnsureCorrectionIndexes cria os índices da Fase 7.
func (s *Store) EnsureCorrectionIndexes(ctx context.Context) error {
	s.correctionsReady()
	_, err := s.corrections.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "assessmentid", Value: 1}, {Key: "studentid", Value: 1}},
		Options: options.Index().SetName("corrections_tenant_assessment_student").SetUnique(true),
	})
	if err != nil {
		return err
	}
	_, err = s.scanBatches.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "assessmentid", Value: 1}},
		Options: options.Index().SetName("scan_batches_tenant_assessment"),
	})
	if err != nil {
		return err
	}
	_, err = s.scanPages.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "batchid", Value: 1}},
		Options: options.Index().SetName("scan_pages_tenant_batch"),
	})
	return err
}

// DropCorrections apaga as coleções da Fase 7.
func (s *Store) DropCorrections(ctx context.Context) error {
	s.correctionsReady()
	for _, coll := range []*mongo.Collection{s.corrections, s.scanBatches, s.scanPages} {
		if err := coll.Drop(ctx); err != nil {
			return err
		}
	}
	return nil
}

// InsertCorrection grava a entrega.
func (s *Store) InsertCorrection(ctx context.Context, value correction.Correction) error {
	s.correctionsReady()
	_, err := s.corrections.InsertOne(ctx, value)
	return err
}

// UpdateCorrection substitui a entrega.
func (s *Store) UpdateCorrection(ctx context.Context, value correction.Correction) error {
	s.correctionsReady()
	res, err := s.corrections.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindCorrection busca a entrega na escola.
func (s *Store) FindCorrection(ctx context.Context, tenantID, id string) (correction.Correction, error) {
	s.correctionsReady()
	var value correction.Correction
	err := s.corrections.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListCorrections lista as entregas da escola.
func (s *Store) ListCorrections(ctx context.Context, tenantID string) ([]correction.Correction, error) {
	s.correctionsReady()
	return findAll[correction.Correction](ctx, s.corrections, bson.M{"tenantid": tenantID})
}

// InsertScanBatch grava o lote.
func (s *Store) InsertScanBatch(ctx context.Context, value scan.Batch) error {
	s.correctionsReady()
	_, err := s.scanBatches.InsertOne(ctx, value)
	return err
}

// FindScanBatch busca o lote na escola.
func (s *Store) FindScanBatch(ctx context.Context, tenantID, id string) (scan.Batch, error) {
	s.correctionsReady()
	var value scan.Batch
	err := s.scanBatches.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListScanBatches lista os lotes da avaliação.
func (s *Store) ListScanBatches(ctx context.Context, tenantID, assessmentID string) ([]scan.Batch, error) {
	s.correctionsReady()
	return findAll[scan.Batch](ctx, s.scanBatches, bson.M{"tenantid": tenantID, "assessmentid": assessmentID})
}

// InsertScanPage grava a página.
func (s *Store) InsertScanPage(ctx context.Context, value scan.Page) error {
	s.correctionsReady()
	_, err := s.scanPages.InsertOne(ctx, value)
	return err
}

// UpdateScanPage substitui a página.
func (s *Store) UpdateScanPage(ctx context.Context, value scan.Page) error {
	s.correctionsReady()
	res, err := s.scanPages.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindScanPage busca a página na escola.
func (s *Store) FindScanPage(ctx context.Context, tenantID, id string) (scan.Page, error) {
	s.correctionsReady()
	var value scan.Page
	err := s.scanPages.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListScanPages lista as páginas do lote.
func (s *Store) ListScanPages(ctx context.Context, tenantID, batchID string) ([]scan.Page, error) {
	s.correctionsReady()
	return findAll[scan.Page](ctx, s.scanPages, bson.M{"tenantid": tenantID, "batchid": batchID})
}
