package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneFluencyTask(t *fluency.Task) *fluency.Task {
	if t == nil {
		return nil
	}
	out := *t
	out.ClassIDs = append([]string(nil), t.ClassIDs...)
	out.Words = append([]string(nil), t.Words...)
	return &out
}

func cloneFluencyAttempt(a *fluency.Attempt) *fluency.Attempt {
	if a == nil {
		return nil
	}
	out := *a
	out.Errors = append([]string(nil), a.Errors...)
	if a.Score != nil {
		s := *a.Score
		out.Score = &s
	}
	return &out
}

// InsertFluencyTask grava uma tarefa nova.
func (r *Repo) InsertFluencyTask(_ context.Context, t *fluency.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(t.TenantID, t.ID)
	if _, ok := r.fluencyTasks[key]; ok {
		return lessonplan.Conflict("tarefa já existe")
	}
	r.fluencyTasks[key] = cloneFluencyTask(t)
	return nil
}

// UpdateFluencyTask substitui uma tarefa.
func (r *Repo) UpdateFluencyTask(_ context.Context, t *fluency.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(t.TenantID, t.ID)
	if _, ok := r.fluencyTasks[key]; !ok {
		return lessonplan.NotFound("tarefa não encontrada")
	}
	r.fluencyTasks[key] = cloneFluencyTask(t)
	return nil
}

// FindFluencyTaskByID busca uma tarefa.
func (r *Repo) FindFluencyTaskByID(_ context.Context, tenantID, id string) (*fluency.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.fluencyTasks[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	return cloneFluencyTask(t), nil
}

// ListFluencyTasks lista tarefas (ownerID vazio = tenant).
func (r *Repo) ListFluencyTasks(_ context.Context, tenantID, ownerID string, filter ports.FluencyTaskFilter) ([]*fluency.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*fluency.Task, 0)
	for _, t := range r.fluencyTasks {
		if t.TenantID != tenantID {
			continue
		}
		if ownerID != "" && t.OwnerID != ownerID {
			continue
		}
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Modality != "" && t.Modality != filter.Modality {
			continue
		}
		if filter.ClassID != "" {
			found := false
			for _, id := range t.ClassIDs {
				if id == filter.ClassID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, cloneFluencyTask(t))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// InsertFluencyAttempt grava uma tentativa.
func (r *Repo) InsertFluencyAttempt(_ context.Context, a *fluency.Attempt) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := r.fluencyAttempts[key]; ok {
		return lessonplan.Conflict("tentativa já existe")
	}
	r.fluencyAttempts[key] = cloneFluencyAttempt(a)
	return nil
}

// UpdateFluencyAttempt substitui uma tentativa.
func (r *Repo) UpdateFluencyAttempt(_ context.Context, a *fluency.Attempt) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := r.fluencyAttempts[key]; !ok {
		return lessonplan.NotFound("tentativa não encontrada")
	}
	r.fluencyAttempts[key] = cloneFluencyAttempt(a)
	return nil
}

// FindFluencyAttemptByID busca uma tentativa.
func (r *Repo) FindFluencyAttemptByID(_ context.Context, tenantID, id string) (*fluency.Attempt, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.fluencyAttempts[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("tentativa não encontrada")
	}
	return cloneFluencyAttempt(a), nil
}

// ListFluencyAttempts lista tentativas do tenant.
func (r *Repo) ListFluencyAttempts(_ context.Context, tenantID string, filter ports.FluencyAttemptFilter) ([]*fluency.Attempt, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*fluency.Attempt, 0)
	for _, a := range r.fluencyAttempts {
		if a.TenantID != tenantID {
			continue
		}
		if filter.TaskID != "" && a.TaskID != filter.TaskID {
			continue
		}
		if filter.StudentID != "" && a.StudentID != filter.StudentID {
			continue
		}
		if filter.Status != "" && a.Status != filter.Status {
			continue
		}
		out = append(out, cloneFluencyAttempt(a))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}
