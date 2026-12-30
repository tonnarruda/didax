package memrepo

import (
	"context"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
)

func snoozeKey(tenantID, userID, classID, subject string, k nextstep.Kind) string {
	return strings.Join([]string{tenantID, userID, classID, subject, string(k)}, "|")
}

func (r *Repo) SaveSnooze(_ context.Context, z nextstep.Snooze) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.snoozes[snoozeKey(z.TenantID, z.UserID, z.ClassID, z.Subject, z.Kind)] = z
	return nil
}

func (r *Repo) DeleteSnooze(_ context.Context, tenantID, userID, classID, subject string, k nextstep.Kind) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.snoozes, snoozeKey(tenantID, userID, classID, subject, k))
	return nil
}

func (r *Repo) ListSnoozes(_ context.Context, tenantID, userID string, now time.Time) ([]nextstep.Snooze, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []nextstep.Snooze{}
	for _, z := range r.snoozes {
		if z.TenantID == tenantID && z.UserID == userID && z.Active(now) {
			out = append(out, z)
		}
	}
	return out, nil
}
