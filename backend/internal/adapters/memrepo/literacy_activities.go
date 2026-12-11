package memrepo

import (
	"context"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneActivity(a *literacy.Activity) *literacy.Activity {
	out := *a
	out.ClassIDs = append([]string(nil), a.ClassIDs...)
	out.StudentIDs = append([]string(nil), a.StudentIDs...)
	out.Modes = append([]literacy.Mode(nil), a.Modes...)
	out.Prompt = *clonePrompt(&a.Prompt)
	return &out
}

// InsertActivity grava uma atividade.
func (r *Repo) InsertActivity(_ context.Context, a *literacy.Activity) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := s.activities[key]; ok {
		return lessonplan.Conflict("atividade já existe")
	}
	s.activities[key] = cloneActivity(a)
	return nil
}

// UpdateActivity substitui uma atividade.
func (r *Repo) UpdateActivity(_ context.Context, a *literacy.Activity) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := s.activities[key]; !ok {
		return lessonplan.NotFound("atividade não encontrada")
	}
	s.activities[key] = cloneActivity(a)
	return nil
}

// FindActivity busca uma atividade.
func (r *Repo) FindActivity(_ context.Context, tenantID, id string) (*literacy.Activity, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.activities[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("atividade não encontrada")
	}
	return cloneActivity(a), nil
}

// ListActivities lista atividades, mais recentes primeiro.
func (r *Repo) ListActivities(_ context.Context, tenantID string, f ports.ActivityFilter) ([]*literacy.Activity, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Activity{}
	for _, a := range s.activities {
		if a.TenantID != tenantID || (f.AuthorID != "" && a.AuthorID != f.AuthorID) || (f.Status != "" && a.Status != f.Status) ||
			(f.PromptID != "" && a.PromptID != f.PromptID) {
			continue
		}
		if len(f.AnyClassIDs) > 0 && !slices.ContainsFunc(a.ClassIDs, func(c string) bool { return slices.Contains(f.AnyClassIDs, c) }) {
			continue
		}
		out = append(out, cloneActivity(a))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}
