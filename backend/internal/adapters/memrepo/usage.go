package memrepo

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// RecordAIUsage soma uma chamada de IA da escola no dia (BO-15).
func (r *Repo) RecordAIUsage(_ context.Context, tenantID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.aiUsage[tenantID+"\x00"+usage.Day(at)]++
	return nil
}

// AIUsageSince devolve os totais por escola e dia a partir de fromDay.
func (r *Repo) AIUsageSince(_ context.Context, fromDay string) ([]ports.AIUsageDay, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ports.AIUsageDay, 0)
	for k, n := range r.aiUsage {
		tenant, day, _ := strings.Cut(k, "\x00")
		if day >= fromDay {
			out = append(out, ports.AIUsageDay{TenantID: tenant, Day: day, Count: n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Day != out[j].Day {
			return out[i].Day < out[j].Day
		}
		return out[i].TenantID < out[j].TenantID
	})
	return out, nil
}
