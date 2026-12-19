package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/airoute"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func cloneRoutes(t airoute.Table) airoute.Table {
	m := make(map[string]airoute.Assignment, len(t.Routes))
	for k, v := range t.Routes {
		m[k] = v
	}
	t.Routes = m
	return t
}

// LatestAIRoutes devolve a versão vigente.
func (r *Repo) LatestAIRoutes(_ context.Context) (*airoute.Table, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.aiRoutes) == 0 {
		return nil, nil
	}
	t := cloneRoutes(r.aiRoutes[len(r.aiRoutes)-1])
	return &t, nil
}

// ListAIRoutes devolve as versões, a mais nova primeiro.
func (r *Repo) ListAIRoutes(_ context.Context, limit int) ([]airoute.Table, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]airoute.Table, 0, len(r.aiRoutes))
	for i := len(r.aiRoutes) - 1; i >= 0; i-- {
		out = append(out, cloneRoutes(r.aiRoutes[i]))
		if limit > 0 && len(out) == limit {
			break
		}
	}
	return out, nil
}

// InsertAIRoutes grava a versão; Conflict se ela já existe.
func (r *Repo) InsertAIRoutes(_ context.Context, t airoute.Table) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.aiRoutes {
		if x.Version == t.Version {
			return lessonplan.Conflict("outra pessoa salvou a configuração antes: recarregue e confira")
		}
	}
	r.aiRoutes = append(r.aiRoutes, cloneRoutes(t))
	sort.SliceStable(r.aiRoutes, func(i, j int) bool { return r.aiRoutes[i].Version < r.aiRoutes[j].Version })
	return nil
}
