package memory

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// InsertPlan grava o plano.
func (s *Store) InsertPlan(_ context.Context, value lessonplan.Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.plans[value.ID] = value
	return nil
}

// UpdatePlan substitui o plano.
func (s *Store) UpdatePlan(_ context.Context, value lessonplan.Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.plans[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.plans[value.ID] = value
	return nil
}

// FindPlan busca o plano na escola.
func (s *Store) FindPlan(_ context.Context, tenantID, id string) (lessonplan.Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.plans[id]
	if !ok || value.TenantID != tenantID {
		return lessonplan.Plan{}, ErrNotFound
	}
	return value, nil
}

// ListPlans lista os planos da escola.
func (s *Store) ListPlans(_ context.Context, tenantID string) ([]lessonplan.Plan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []lessonplan.Plan{}
	for _, value := range s.plans {
		if value.TenantID == tenantID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeletePlan apaga o plano.
func (s *Store) DeletePlan(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.plans[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.plans, id)
	return nil
}

// InsertVersion grava o retrato do plano.
func (s *Store) InsertVersion(_ context.Context, value lessonplan.Version) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.planVersions[fmt.Sprintf("%s:%d", value.PlanID, value.Number)] = value
	return nil
}

// ListVersions lista os retratos do plano.
func (s *Store) ListVersions(_ context.Context, _, planID string) ([]lessonplan.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []lessonplan.Version{}
	for _, value := range s.planVersions {
		if value.PlanID == planID {
			out = append(out, value)
		}
	}
	return out, nil
}

// FindVersion busca um retrato.
func (s *Store) FindVersion(_ context.Context, _, planID string, number int) (lessonplan.Version, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.planVersions[fmt.Sprintf("%s:%d", planID, number)]
	if !ok {
		return lessonplan.Version{}, ErrNotFound
	}
	return value, nil
}

// InsertLesson grava a aula agendada.
func (s *Store) InsertLesson(_ context.Context, value lessonplan.Lesson) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lessons[value.ID] = value
	return nil
}

// UpdateLesson substitui a aula.
func (s *Store) UpdateLesson(_ context.Context, value lessonplan.Lesson) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.lessons[value.ID]
	if !ok || current.TenantID != value.TenantID {
		return ErrNotFound
	}
	s.lessons[value.ID] = value
	return nil
}

// FindLesson busca a aula.
func (s *Store) FindLesson(_ context.Context, tenantID, id string) (lessonplan.Lesson, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.lessons[id]
	if !ok || value.TenantID != tenantID {
		return lessonplan.Lesson{}, ErrNotFound
	}
	return value, nil
}

// ListLessons lista as aulas do plano.
func (s *Store) ListLessons(_ context.Context, tenantID, planID string) ([]lessonplan.Lesson, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []lessonplan.Lesson{}
	for _, value := range s.lessons {
		if value.TenantID == tenantID && value.PlanID == planID {
			out = append(out, value)
		}
	}
	return out, nil
}

// DeleteLesson desmarca a aula.
func (s *Store) DeleteLesson(_ context.Context, tenantID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.lessons[id]
	if !ok || value.TenantID != tenantID {
		return ErrNotFound
	}
	delete(s.lessons, id)
	return nil
}
