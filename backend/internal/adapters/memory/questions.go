package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// InsertQuestion grava a questão.
func (s *Store) InsertQuestion(_ context.Context, value question.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.questions[value.ID] = value
	return nil
}

// UpdateQuestion substitui a questão.
func (s *Store) UpdateQuestion(_ context.Context, value question.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.questions[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.questions[value.ID] = value
	return nil
}

// FindQuestion busca a questão na escola.
func (s *Store) FindQuestion(_ context.Context, tenantID, id string) (question.Question, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.questions[id]
	if !ok || value.TenantID != tenantID {
		return question.Question{}, ErrNotFound
	}
	return value, nil
}

// ListQuestions lista as questões da escola.
func (s *Store) ListQuestions(_ context.Context, tenantID string) ([]question.Question, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []question.Question{}
	for _, value := range s.questions {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeleteQuestion apaga a questão.
func (s *Store) DeleteQuestion(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.questions[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.questions, id)
	return nil
}
