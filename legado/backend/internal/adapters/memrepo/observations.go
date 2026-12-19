package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/observation"
)

func cloneObservation(o *observation.Observation) *observation.Observation {
	c := *o
	return &c
}

func (r *Repo) InsertObservation(_ context.Context, o *observation.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.observations[o.TenantID+"/"+o.ID] = cloneObservation(o)
	return nil
}

func (r *Repo) UpdateObservation(_ context.Context, o *observation.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := o.TenantID + "/" + o.ID
	if _, ok := r.observations[key]; !ok {
		return lessonplan.NotFound("observação não encontrada")
	}
	r.observations[key] = cloneObservation(o)
	return nil
}

func (r *Repo) DeleteObservation(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := tenantID + "/" + id
	if _, ok := r.observations[key]; !ok {
		return lessonplan.NotFound("observação não encontrada")
	}
	delete(r.observations, key)
	return nil
}

func (r *Repo) FindObservationByID(_ context.Context, tenantID, id string) (*observation.Observation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.observations[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("observação não encontrada")
	}
	return cloneObservation(o), nil
}

func (r *Repo) ListObservations(_ context.Context, tenantID, classID, studentID string) ([]*observation.Observation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []*observation.Observation{}
	for _, o := range r.observations {
		if o.TenantID == tenantID && o.ClassID == classID && o.StudentID == studentID {
			out = append(out, cloneObservation(o))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}
