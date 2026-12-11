package memrepo

import (
	"context"
	"maps"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneLitIntervention(i *literacy.Intervention) *literacy.Intervention {
	out := *i
	out.History = append([]literacy.InterventionEvent(nil), i.History...)
	out.StudentIDs = append([]string(nil), i.StudentIDs...)
	out.ActivityIDs = append([]string(nil), i.ActivityIDs...)
	out.Concluded = append([]string(nil), i.Concluded...)
	if i.Baseline != nil {
		out.Baseline = maps.Clone(i.Baseline)
	}
	return &out
}

func (r *Repo) InsertLiteracyIntervention(_ context.Context, i *literacy.Intervention) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.interventions[planKey(i.TenantID, i.ID)] = cloneLitIntervention(i)
	return nil
}

func (r *Repo) UpdateLiteracyIntervention(_ context.Context, i *literacy.Intervention) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(i.TenantID, i.ID)
	if _, ok := s.interventions[key]; !ok {
		return lessonplan.NotFound("intervenção não encontrada")
	}
	s.interventions[key] = cloneLitIntervention(i)
	return nil
}

func (r *Repo) FindLiteracyIntervention(_ context.Context, tenantID, id string) (*literacy.Intervention, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.interventions[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("intervenção não encontrada")
	}
	return cloneLitIntervention(i), nil
}

func (r *Repo) ListLiteracyInterventions(_ context.Context, tenantID string, f ports.LiteracyInterventionFilter) ([]*literacy.Intervention, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Intervention{}
	for _, i := range s.interventions {
		if i.TenantID != tenantID || (f.StudentID != "" && !i.Has(f.StudentID)) || (f.ClassID != "" && i.ClassID != f.ClassID) ||
			(f.ActivityID != "" && !slices.Contains(i.ActivityIDs, f.ActivityID)) {
			continue
		}
		out = append(out, cloneLitIntervention(i))
	}
	sort.Slice(out, func(a, b int) bool { return out[a].CreatedAt.After(out[b].CreatedAt) })
	return out, nil
}
