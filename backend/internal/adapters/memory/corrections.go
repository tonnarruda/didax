package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/scan"
)

// InsertCorrection grava a entrega.
func (s *Store) InsertCorrection(_ context.Context, value correction.Correction) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.corrections[value.ID] = value
	return nil
}

// UpdateCorrection substitui a entrega.
func (s *Store) UpdateCorrection(_ context.Context, value correction.Correction) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.corrections[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.corrections[value.ID] = value
	return nil
}

// FindCorrection busca a entrega na escola.
func (s *Store) FindCorrection(_ context.Context, tenantID, id string) (correction.Correction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.corrections[id]
	if !ok || value.TenantID != tenantID {
		return correction.Correction{}, ErrNotFound
	}
	return value, nil
}

// ListCorrections lista as entregas da escola.
func (s *Store) ListCorrections(_ context.Context, tenantID string) ([]correction.Correction, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []correction.Correction{}
	for _, value := range s.corrections {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// InsertScanBatch grava o lote.
func (s *Store) InsertScanBatch(_ context.Context, value scan.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scanBatches[value.ID] = value
	return nil
}

// FindScanBatch busca o lote na escola.
func (s *Store) FindScanBatch(_ context.Context, tenantID, id string) (scan.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.scanBatches[id]
	if !ok || value.TenantID != tenantID {
		return scan.Batch{}, ErrNotFound
	}
	return value, nil
}

// ListScanBatches lista os lotes da avaliação.
func (s *Store) ListScanBatches(_ context.Context, tenantID, assessmentID string) ([]scan.Batch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []scan.Batch{}
	for _, value := range s.scanBatches {
		if value.TenantID == tenantID && value.AssessmentID == assessmentID {
			out = append(out, value)
		}
	}
	return out, nil
}

// InsertScanPage grava a página.
func (s *Store) InsertScanPage(_ context.Context, value scan.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scanPages[value.ID] = value
	return nil
}

// UpdateScanPage substitui a página.
func (s *Store) UpdateScanPage(_ context.Context, value scan.Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.scanPages[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.scanPages[value.ID] = value
	return nil
}

// FindScanPage busca a página na escola.
func (s *Store) FindScanPage(_ context.Context, tenantID, id string) (scan.Page, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.scanPages[id]
	if !ok || value.TenantID != tenantID {
		return scan.Page{}, ErrNotFound
	}
	return value, nil
}

// ListScanPages lista as páginas do lote.
func (s *Store) ListScanPages(_ context.Context, tenantID, batchID string) ([]scan.Page, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []scan.Page{}
	for _, value := range s.scanPages {
		if value.TenantID == tenantID && value.BatchID == batchID {
			out = append(out, value)
		}
	}
	return out, nil
}
