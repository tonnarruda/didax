package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func classKey(tenantID, id string) string { return tenantID + "/" + id }

// InsertClass grava uma turma nova.
func (r *Repo) InsertClass(_ context.Context, c *classroom.Class) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.classes == nil {
		r.classes = map[string]*classroom.Class{}
	}
	key := classKey(c.TenantID, c.ID)
	if _, exists := r.classes[key]; exists {
		return lessonplan.Conflict("turma já existe")
	}
	r.classes[key] = cloneClass(c)
	return nil
}

// UpdateClass substitui a turma.
func (r *Repo) UpdateClass(_ context.Context, c *classroom.Class) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := classKey(c.TenantID, c.ID)
	if _, ok := r.classes[key]; !ok {
		return lessonplan.NotFound("turma não encontrada")
	}
	r.classes[key] = cloneClass(c)
	return nil
}

// FindClassByID devolve a turma do tenant.
func (r *Repo) FindClassByID(_ context.Context, tenantID, id string) (*classroom.Class, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.classes[classKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	return cloneClass(c), nil
}

// ListClasses lista as turmas do professor no tenant (ownerID vazio = tenant inteiro).
func (r *Repo) ListClasses(_ context.Context, tenantID, ownerID string) ([]*classroom.Class, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*classroom.Class, 0)
	for _, c := range r.classes {
		if c.TenantID != tenantID {
			continue
		}
		if ownerID != "" && c.OwnerID != ownerID {
			continue
		}
		out = append(out, cloneClass(c))
	}
	// ordem estável por nome
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Name < out[i].Name {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

// DeleteClass remove a turma.
func (r *Repo) DeleteClass(_ context.Context, tenantID, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := classKey(tenantID, id)
	if _, ok := r.classes[key]; !ok {
		return lessonplan.NotFound("turma não encontrada")
	}
	delete(r.classes, key)
	return nil
}

func cloneClass(c *classroom.Class) *classroom.Class {
	if c == nil {
		return nil
	}
	cp := *c
	if c.Students != nil {
		cp.Students = append([]classroom.Student(nil), c.Students...)
	} else {
		cp.Students = []classroom.Student{}
	}
	return &cp
}
