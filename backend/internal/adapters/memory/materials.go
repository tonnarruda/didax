package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

// InsertMaterial grava o material.
func (s *Store) InsertMaterial(_ context.Context, value material.Material) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.materials[value.ID] = value
	return nil
}

// UpdateMaterial substitui o material.
func (s *Store) UpdateMaterial(_ context.Context, value material.Material) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.materials[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.materials[value.ID] = value
	return nil
}

// FindMaterial busca o material na escola.
func (s *Store) FindMaterial(_ context.Context, tenantID, id string) (material.Material, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.materials[id]
	if !ok || value.TenantID != tenantID {
		return material.Material{}, ErrNotFound
	}
	return value, nil
}

// ListMaterials lista os materiais da escola.
func (s *Store) ListMaterials(_ context.Context, tenantID string) ([]material.Material, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []material.Material{}
	for _, value := range s.materials {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeleteMaterial apaga o material.
func (s *Store) DeleteMaterial(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.materials[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.materials, id)
	return nil
}
