package memory

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func (s *Store) InsertLiteracyRubric(_ context.Context, value literacy.Rubric) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litRubrics[value.ID] = value
	return nil
}
func (s *Store) UpdateLiteracyRubric(_ context.Context, value literacy.Rubric) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.litRubrics[value.ID]; !ok {
		return ErrNotFound
	}
	s.litRubrics[value.ID] = value
	return nil
}
func (s *Store) FindLiteracyRubric(_ context.Context, tenantID, id string) (literacy.Rubric, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litRubrics[id]
	if !ok || value.TenantID != tenantID {
		return literacy.Rubric{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListLiteracyRubrics(_ context.Context, tenantID string) ([]literacy.Rubric, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.Rubric{}
	for _, value := range s.litRubrics {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

func (s *Store) InsertLiteracyPrompt(_ context.Context, value literacy.Prompt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litPrompts[value.ID] = value
	return nil
}
func (s *Store) UpdateLiteracyPrompt(_ context.Context, value literacy.Prompt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litPrompts[value.ID] = value
	return nil
}
func (s *Store) FindLiteracyPrompt(_ context.Context, tenantID, id string) (literacy.Prompt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litPrompts[id]
	if !ok || value.TenantID != tenantID {
		return literacy.Prompt{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListLiteracyPrompts(_ context.Context, tenantID string) ([]literacy.Prompt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.Prompt{}
	for _, value := range s.litPrompts {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

func (s *Store) InsertLiteracyActivity(_ context.Context, value literacy.Activity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litActivities[value.ID] = value
	return nil
}
func (s *Store) UpdateLiteracyActivity(_ context.Context, value literacy.Activity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litActivities[value.ID] = value
	return nil
}
func (s *Store) FindLiteracyActivity(_ context.Context, tenantID, id string) (literacy.Activity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litActivities[id]
	if !ok || value.TenantID != tenantID {
		return literacy.Activity{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListLiteracyActivities(_ context.Context, tenantID string) ([]literacy.Activity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.Activity{}
	for _, value := range s.litActivities {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

func (s *Store) InsertLiteracySubmission(_ context.Context, value literacy.Submission) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litSubs[value.ID] = value
	return nil
}
func (s *Store) UpdateLiteracySubmission(_ context.Context, value literacy.Submission) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litSubs[value.ID] = value
	return nil
}
func (s *Store) FindLiteracySubmission(_ context.Context, tenantID, id string) (literacy.Submission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litSubs[id]
	if !ok || value.TenantID != tenantID {
		return literacy.Submission{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListLiteracySubmissions(_ context.Context, tenantID string) ([]literacy.Submission, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.Submission{}
	for _, value := range s.litSubs {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

func (s *Store) InsertReadingText(_ context.Context, value literacy.ReadingText) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litTexts[value.ID] = value
	return nil
}
func (s *Store) ListReadingTexts(_ context.Context, tenantID string) ([]literacy.ReadingText, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.ReadingText{}
	for _, value := range s.litTexts {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
func (s *Store) InsertReadingActivity(_ context.Context, value literacy.ReadingActivity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litReadings[value.ID] = value
	return nil
}
func (s *Store) UpdateReadingActivity(_ context.Context, value literacy.ReadingActivity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litReadings[value.ID] = value
	return nil
}
func (s *Store) FindReadingActivity(_ context.Context, tenantID, id string) (literacy.ReadingActivity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litReadings[id]
	if !ok || value.TenantID != tenantID {
		return literacy.ReadingActivity{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListReadingActivities(_ context.Context, tenantID string) ([]literacy.ReadingActivity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.ReadingActivity{}
	for _, value := range s.litReadings {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
func (s *Store) InsertReadingAttempt(_ context.Context, value literacy.ReadingAttempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litAttempts[value.ID] = value
	return nil
}
func (s *Store) UpdateReadingAttempt(_ context.Context, value literacy.ReadingAttempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litAttempts[value.ID] = value
	return nil
}
func (s *Store) FindReadingAttempt(_ context.Context, tenantID, id string) (literacy.ReadingAttempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litAttempts[id]
	if !ok || value.TenantID != tenantID {
		return literacy.ReadingAttempt{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListReadingAttempts(_ context.Context, tenantID string) ([]literacy.ReadingAttempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.ReadingAttempt{}
	for _, value := range s.litAttempts {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
func (s *Store) InsertEnemTopic(_ context.Context, value literacy.EnemTopic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litEnem[value.ID] = value
	return nil
}
func (s *Store) FindEnemTopic(_ context.Context, tenantID, id string) (literacy.EnemTopic, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.litEnem[id]
	if !ok || value.TenantID != tenantID {
		return literacy.EnemTopic{}, ErrNotFound
	}
	return value, nil
}
func (s *Store) ListEnemTopics(_ context.Context, tenantID string) ([]literacy.EnemTopic, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.EnemTopic{}
	for _, value := range s.litEnem {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
func (s *Store) InsertLiteracyIntervention(_ context.Context, value literacy.Intervention) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.litInterventions[value.ID] = value
	return nil
}
func (s *Store) ListLiteracyInterventions(_ context.Context, tenantID string) ([]literacy.Intervention, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []literacy.Intervention{}
	for _, value := range s.litInterventions {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}
