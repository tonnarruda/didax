package memrepo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func closureKey(tenantID, classID, periodID string) string {
	return tenantID + "/" + classID + "/" + periodID
}

func cloneClosure(c *gradebook.Closure) *gradebook.Closure {
	cp := *c
	cp.Reopens = append([]gradebook.Reopen(nil), c.Reopens...)
	if c.ClosedAt != nil {
		at := *c.ClosedAt
		cp.ClosedAt = &at
	}
	return &cp
}

// GetClosure busca o fechamento da turma no período.
func (r *Repo) GetClosure(_ context.Context, tenantID, classID, periodID string) (*gradebook.Closure, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.closures[closureKey(tenantID, classID, periodID)]
	if !ok {
		return nil, lessonplan.NotFound("período sem fechamento")
	}
	return cloneClosure(c), nil
}

// UpsertClosure grava o fechamento.
func (r *Repo) UpsertClosure(_ context.Context, c *gradebook.Closure) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closures[closureKey(c.TenantID, c.ClassID, c.PeriodID)] = cloneClosure(c)
	return nil
}

// ListClosures lista os fechamentos das turmas.
func (r *Repo) ListClosures(_ context.Context, tenantID string, classIDs []string) ([]*gradebook.Closure, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	want := map[string]bool{}
	for _, id := range classIDs {
		want[id] = true
	}
	out := []*gradebook.Closure{}
	for _, c := range r.closures {
		if c.TenantID == tenantID && want[c.ClassID] {
			out = append(out, cloneClosure(c))
		}
	}
	return out, nil
}

// InsertResults grava a foto do fechamento.
func (r *Repo) InsertResults(_ context.Context, results []gradebook.StudentResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range results {
		s.Items = append([]gradebook.ResultItem(nil), s.Items...)
		r.results = append(r.results, s)
	}
	return nil
}

// ListStudentResults lista as fotos do aluno (todas as versões).
func (r *Repo) ListStudentResults(_ context.Context, tenantID, studentID string) ([]gradebook.StudentResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []gradebook.StudentResult{}
	for _, s := range r.results {
		if s.TenantID == tenantID && s.StudentID == studentID {
			s.Items = append([]gradebook.ResultItem(nil), s.Items...)
			out = append(out, s)
		}
	}
	return out, nil
}
