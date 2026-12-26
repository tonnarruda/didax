package memrepo

import (
	"context"
	"slices"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// ListReadingResults lista as leituras aprovadas do período.
func (r *Repo) ListReadingResults(_ context.Context, tenantID string, classIDs []string, from, to time.Time) ([]*literacy.ReadingAttempt, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.ReadingAttempt{}
	for _, t := range s.readingAttempts {
		if t.TenantID == tenantID && t.Status == literacy.ReadingPublished && slices.Contains(classIDs, t.ClassID) &&
			t.SubmittedAt != nil && !t.SubmittedAt.Before(from) && t.SubmittedAt.Before(to) {
			out = append(out, cloneReadingAttempt(t))
		}
	}
	return out, nil
}

// FindReadingActivities acha várias avaliações pelo id.
func (r *Repo) FindReadingActivities(_ context.Context, tenantID string, ids []string) ([]*literacy.ReadingActivity, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.ReadingActivity{}
	for _, a := range s.readingActivities {
		if a.TenantID == tenantID && slices.Contains(ids, a.ID) {
			out = append(out, cloneReadingActivity(a))
		}
	}
	return out, nil
}
