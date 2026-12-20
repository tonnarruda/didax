package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
)

func attemptKey(assessmentID, studentID string) string {
	return assessmentID + ":" + studentID
}

// InsertAssessment grava a avaliação.
func (s *Store) InsertAssessment(_ context.Context, value assessment.Assessment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assessments[value.ID] = value
	return nil
}

// UpdateAssessment substitui a avaliação.
func (s *Store) UpdateAssessment(_ context.Context, value assessment.Assessment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.assessments[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.assessments[value.ID] = value
	return nil
}

// FindAssessment busca a avaliação na escola.
func (s *Store) FindAssessment(_ context.Context, tenantID, id string) (assessment.Assessment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.assessments[id]
	if !ok || value.TenantID != tenantID {
		return assessment.Assessment{}, ErrNotFound
	}
	return value, nil
}

// ListAssessments lista as avaliações da escola.
func (s *Store) ListAssessments(_ context.Context, tenantID string) ([]assessment.Assessment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []assessment.Assessment{}
	for _, value := range s.assessments {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeleteAssessment apaga a avaliação.
func (s *Store) DeleteAssessment(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.assessments[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.assessments, id)
	return nil
}

// UpsertAttempt grava a tentativa do aluno.
func (s *Store) UpsertAttempt(_ context.Context, value assessment.Attempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attempts[attemptKey(value.AssessmentID, value.StudentID)] = value
	return nil
}

// FindAttempt busca a tentativa do aluno.
func (s *Store) FindAttempt(_ context.Context, tenantID, assessmentID, studentID string) (assessment.Attempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.attempts[attemptKey(assessmentID, studentID)]
	if !ok || value.TenantID != tenantID {
		return assessment.Attempt{}, ErrNotFound
	}
	return value, nil
}

// ListAttempts lista as tentativas da avaliação.
func (s *Store) ListAttempts(_ context.Context, tenantID, assessmentID string) ([]assessment.Attempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []assessment.Attempt{}
	for _, value := range s.attempts {
		if value.TenantID == tenantID && value.AssessmentID == assessmentID {
			out = append(out, value)
		}
	}
	return out, nil
}

// InsertSheet grava a folha impressa.
func (s *Store) InsertSheet(_ context.Context, value assessment.Sheet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sheets[value.Token] = value
	return nil
}

// ListSheets lista as folhas da avaliação.
func (s *Store) ListSheets(_ context.Context, tenantID, assessmentID string) ([]assessment.Sheet, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []assessment.Sheet{}
	for _, value := range s.sheets {
		if value.AssessmentID == assessmentID {
			out = append(out, value)
		}
	}
	_ = tenantID
	return out, nil
}
