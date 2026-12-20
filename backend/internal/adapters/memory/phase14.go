package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
)

func (s *Store) ensurePhase14() {
	if s.guardianLinks == nil {
		s.guardianLinks = map[string]guardian.Link{}
	}
}

// InsertGuardianLink grava o vínculo.
func (s *Store) InsertGuardianLink(_ context.Context, value guardian.Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePhase14()
	s.guardianLinks[value.ID] = value
	return nil
}

// UpdateGuardianLink substitui o vínculo.
func (s *Store) UpdateGuardianLink(_ context.Context, value guardian.Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensurePhase14()
	if _, ok := s.guardianLinks[value.ID]; !ok {
		return ErrNotFound
	}
	s.guardianLinks[value.ID] = value
	return nil
}

// FindGuardianLink busca o vínculo na escola.
func (s *Store) FindGuardianLink(_ context.Context, tenantID, id string) (guardian.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.guardianLinks == nil {
		return guardian.Link{}, ErrNotFound
	}
	value, ok := s.guardianLinks[id]
	if !ok || value.TenantID != tenantID {
		return guardian.Link{}, ErrNotFound
	}
	return value, nil
}

// ListGuardianLinks lista os vínculos da escola.
func (s *Store) ListGuardianLinks(_ context.Context, tenantID string) ([]guardian.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []guardian.Link{}
	for _, item := range s.guardianLinks {
		if item.TenantID == tenantID {
			out = append(out, item)
		}
	}
	return out, nil
}

// DeleteStudent apaga o aluno da escola.
func (s *Store) DeleteStudent(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.students[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.students, id)
	return nil
}
