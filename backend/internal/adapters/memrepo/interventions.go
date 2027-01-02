package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneIntervention(it *intervention.Intervention) *intervention.Intervention {
	c := *it
	c.SkillCodes = append([]string(nil), it.SkillCodes...)
	c.StudentIDs = append([]string(nil), it.StudentIDs...)
	c.ActivityIDs = append([]string(nil), it.ActivityIDs...)
	c.Baseline = it.Baseline.Clone()
	c.Final = it.Final.Clone()
	c.Plan = it.Plan.Clone()
	if it.ClosedAt != nil {
		t := *it.ClosedAt
		c.ClosedAt = &t
	}
	return &c
}

func (r *Repo) InsertIntervention(_ context.Context, it *intervention.Intervention) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.interventions[it.TenantID+"/"+it.ID] = cloneIntervention(it)
	return nil
}

func (r *Repo) UpdateIntervention(_ context.Context, it *intervention.Intervention) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := it.TenantID + "/" + it.ID
	if _, ok := r.interventions[key]; !ok {
		return lessonplan.NotFound("intervenção não encontrada")
	}
	r.interventions[key] = cloneIntervention(it)
	return nil
}

func (r *Repo) FindInterventionByID(_ context.Context, tenantID, id string) (*intervention.Intervention, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	it, ok := r.interventions[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("intervenção não encontrada")
	}
	return cloneIntervention(it), nil
}

func (r *Repo) ListInterventions(_ context.Context, tenantID string, f ports.InterventionFilter) ([]*intervention.Intervention, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	classes := map[string]bool{}
	for _, c := range f.ClassIDs {
		classes[c] = true
	}
	out := []*intervention.Intervention{}
	for _, it := range r.interventions {
		if it.TenantID != tenantID || (f.ClassIDs != nil && !classes[it.ClassID]) || (f.Status != "" && it.Status != f.Status) {
			continue
		}
		out = append(out, cloneIntervention(it))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}
