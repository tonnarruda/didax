package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

func (s *Store) InsertQuiz(_ context.Context, value quiz.Quiz) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quizzes[value.ID] = value
	return nil
}
func (s *Store) UpdateQuiz(_ context.Context, value quiz.Quiz) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.quizzes[value.ID]; !ok {
		return ErrNotFound
	}
	s.quizzes[value.ID] = value
	return nil
}
func (s *Store) FindQuiz(_ context.Context, tenantID, id string) (quiz.Quiz, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.quizzes[id]
	if !ok || value.TenantID != tenantID {
		return quiz.Quiz{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListQuizzes(_ context.Context, tenantID string) ([]quiz.Quiz, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []quiz.Quiz{}
	for _, item := range s.quizzes {
		if item.TenantID == tenantID {
			out = append(out, item)
		}
	}
	return out, nil
}
func (s *Store) InsertQuizSession(_ context.Context, value quiz.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quizSessions[value.ID] = value
	return nil
}
func (s *Store) UpdateQuizSession(_ context.Context, value quiz.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.quizSessions[value.ID]; !ok {
		return ErrNotFound
	}
	s.quizSessions[value.ID] = value
	return nil
}
func (s *Store) FindQuizSession(_ context.Context, tenantID, id string) (quiz.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.quizSessions[id]
	if !ok || value.TenantID != tenantID {
		return quiz.Session{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) FindQuizSessionByID(_ context.Context, id string) (quiz.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.quizSessions[id]
	if !ok {
		return quiz.Session{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) FindQuizSessionByCode(_ context.Context, tenantID, code string) (quiz.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.quizSessions {
		if item.TenantID == tenantID && item.Code == code {
			return item, nil
		}
	}
	return quiz.Session{}, ErrNotFound
}
