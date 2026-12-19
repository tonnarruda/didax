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
	r.seedStudentsLocked(c)
	r.classes[key] = cloneClass(c)
	r.classes[key].Students = nil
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
	r.seedStudentsLocked(c)
	r.classes[key] = cloneClass(c)
	r.classes[key].Students = nil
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
	cp := cloneClass(c)
	r.hydrateLocked(cp)
	return cp, nil
}

// ListClasses lista as turmas do professor no tenant (teacherID vazio = tenant
// inteiro; senão, as turmas em que ele tem algum vínculo).
func (r *Repo) ListClasses(_ context.Context, tenantID, teacherID string) ([]*classroom.Class, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*classroom.Class, 0)
	for _, c := range r.classes {
		if c.TenantID != tenantID {
			continue
		}
		if teacherID != "" && !c.HasTeacher(teacherID) {
			continue
		}
		cp := cloneClass(c)
		r.hydrateLocked(cp)
		out = append(out, cp)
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
	cp.Teachers = append([]classroom.Assignment{}, c.Teachers...)
	cp.Coordinators = append([]string(nil), c.Coordinators...)
	if c.Students != nil {
		cp.Students = append([]classroom.Student(nil), c.Students...)
	} else {
		cp.Students = []classroom.Student{}
	}
	return &cp
}
