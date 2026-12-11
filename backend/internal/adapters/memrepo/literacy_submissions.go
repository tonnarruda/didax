package memrepo

import (
	"context"
	"slices"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneWritingSubmission(x *literacy.Submission) *literacy.Submission {
	out := *x
	out.FileKeys = append([]string(nil), x.FileKeys...)
	out.FileTypes = append([]string(nil), x.FileTypes...)
	if x.SubmittedAt != nil {
		t := *x.SubmittedAt
		out.SubmittedAt = &t
	}
	if x.StartedAt != nil {
		t := *x.StartedAt
		out.StartedAt = &t
	}
	if x.LastSeenAt != nil {
		t := *x.LastSeenAt
		out.LastSeenAt = &t
	}
	return &out
}

// ListIdleDrafts lista rascunhos digitados sem sinal do aluno desde antes de `before`.
func (r *Repo) ListIdleDrafts(_ context.Context, before time.Time) ([]*literacy.Submission, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Submission{}
	for _, x := range s.submissions {
		if x.Typed() && x.IdleSince().Before(before) {
			out = append(out, cloneWritingSubmission(x))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// InsertWritingSubmission grava uma produção; uma por aluno e atividade.
func (r *Repo) InsertWritingSubmission(_ context.Context, x *literacy.Submission) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.submissions {
		if o.TenantID == x.TenantID && o.ActivityID == x.ActivityID && o.StudentID == x.StudentID {
			return lessonplan.Conflict("o aluno já tem produção nesta atividade")
		}
	}
	s.submissions[planKey(x.TenantID, x.ID)] = cloneWritingSubmission(x)
	return nil
}

// UpdateWritingSubmission substitui uma produção.
func (r *Repo) UpdateWritingSubmission(_ context.Context, x *literacy.Submission) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(x.TenantID, x.ID)
	if _, ok := s.submissions[key]; !ok {
		return lessonplan.NotFound("produção não encontrada")
	}
	s.submissions[key] = cloneWritingSubmission(x)
	return nil
}

// FindWritingSubmission busca uma produção.
func (r *Repo) FindWritingSubmission(_ context.Context, tenantID, id string) (*literacy.Submission, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.submissions[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("produção não encontrada")
	}
	return cloneWritingSubmission(x), nil
}

// FindStudentWritingSubmission acha a produção do aluno na atividade.
func (r *Repo) FindStudentWritingSubmission(_ context.Context, tenantID, activityID, studentID string) (*literacy.Submission, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.submissions {
		if x.TenantID == tenantID && x.ActivityID == activityID && x.StudentID == studentID {
			return cloneWritingSubmission(x), nil
		}
	}
	return nil, lessonplan.NotFound("produção não encontrada")
}

// ListWritingSubmissions lista produções, por nome do aluno.
func (r *Repo) ListWritingSubmissions(_ context.Context, tenantID string, f ports.SubmissionFilter) ([]*literacy.Submission, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Submission{}
	for _, x := range s.submissions {
		if x.TenantID != tenantID || (f.ActivityID != "" && x.ActivityID != f.ActivityID) || (f.StudentID != "" && x.StudentID != f.StudentID) {
			continue
		}
		if len(f.Statuses) > 0 && !slices.Contains(f.Statuses, x.Status) {
			continue
		}
		out = append(out, cloneWritingSubmission(x))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StudentName < out[j].StudentName })
	return out, nil
}

// InsertWritingVersion grava uma versão (imutável).
func (r *Repo) InsertWritingVersion(_ context.Context, v *literacy.Version) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(v.TenantID, v.ID)
	if _, ok := s.versions[key]; ok {
		return lessonplan.Conflict("versão já existe")
	}
	cp := *v
	s.versions[key] = &cp
	return nil
}

// FindWritingVersion busca uma versão.
func (r *Repo) FindWritingVersion(_ context.Context, tenantID, id string) (*literacy.Version, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.versions[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("versão não encontrada")
	}
	cp := *v
	return &cp, nil
}

// ListWritingVersions lista as versões da produção em ordem.
func (r *Repo) ListWritingVersions(_ context.Context, tenantID, submissionID string) ([]*literacy.Version, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Version{}
	for _, v := range s.versions {
		if v.TenantID == tenantID && v.SubmissionID == submissionID {
			cp := *v
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}
