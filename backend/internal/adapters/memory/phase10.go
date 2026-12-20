package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
)

// InsertIntervention grava a intervenção.
func (s *Store) InsertIntervention(_ context.Context, value intervention.Intervention) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interventions[value.ID] = value
	return nil
}

// UpdateIntervention substitui a intervenção.
func (s *Store) UpdateIntervention(_ context.Context, value intervention.Intervention) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.interventions[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.interventions[value.ID] = value
	return nil
}

// FindIntervention busca a intervenção na escola.
func (s *Store) FindIntervention(_ context.Context, tenantID, id string) (intervention.Intervention, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.interventions[id]
	if !ok || value.TenantID != tenantID {
		return intervention.Intervention{}, ErrNotFound
	}
	return value, nil
}

// ListInterventions lista as intervenções da escola.
func (s *Store) ListInterventions(_ context.Context, tenantID string) ([]intervention.Intervention, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []intervention.Intervention{}
	for _, value := range s.interventions {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
