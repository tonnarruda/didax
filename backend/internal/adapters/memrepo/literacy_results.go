package memrepo

import (
	"context"
	"slices"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneEval(e literacy.Evaluation) literacy.Evaluation {
	out := e
	out.Criteria = make([]literacy.CriterionResult, len(e.Criteria))
	for i, c := range e.Criteria {
		c.Evidence = append([]literacy.Evidence(nil), c.Evidence...)
		out.Criteria[i] = c
	}
	out.Strengths = append([]string(nil), e.Strengths...)
	out.Difficulties = append([]string(nil), e.Difficulties...)
	out.NextSteps = append([]string(nil), e.NextSteps...)
	return out
}

func cloneResult(a *literacy.AssessmentResult) *literacy.AssessmentResult {
	out := *a
	out.AI, out.Final = cloneEval(a.AI), cloneEval(a.Final)
	out.AttentionReasons = append([]string(nil), a.AttentionReasons...)
	out.Revisions = append([]literacy.Revision(nil), a.Revisions...)
	if a.PublishedAt != nil {
		t := *a.PublishedAt
		out.PublishedAt = &t
	}
	if a.EnemTotal != nil {
		v := *a.EnemTotal
		out.EnemTotal = &v
	}
	return &out
}

// InsertLiteracyResult grava uma correção; uma por versão.
func (r *Repo) InsertLiteracyResult(_ context.Context, a *literacy.AssessmentResult) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.results {
		if o.TenantID == a.TenantID && o.VersionID == a.VersionID {
			return lessonplan.Conflict("a versão já tem correção")
		}
	}
	s.results[planKey(a.TenantID, a.ID)] = cloneResult(a)
	return nil
}

// UpdateLiteracyResult substitui uma correção.
func (r *Repo) UpdateLiteracyResult(_ context.Context, a *literacy.AssessmentResult) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(a.TenantID, a.ID)
	if _, ok := s.results[key]; !ok {
		return lessonplan.NotFound("correção não encontrada")
	}
	s.results[key] = cloneResult(a)
	return nil
}

// FindLiteracyResult busca uma correção.
func (r *Repo) FindLiteracyResult(_ context.Context, tenantID, id string) (*literacy.AssessmentResult, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.results[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("correção não encontrada")
	}
	return cloneResult(a), nil
}

// FindLiteracyResultByVersion acha a correção de uma versão.
func (r *Repo) FindLiteracyResultByVersion(_ context.Context, tenantID, versionID string) (*literacy.AssessmentResult, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.results {
		if a.TenantID == tenantID && a.VersionID == versionID {
			return cloneResult(a), nil
		}
	}
	return nil, lessonplan.NotFound("correção não encontrada")
}

// ListLiteracyResults lista correções: as que pedem atenção primeiro, depois
// as mais antigas (fila de revisão, RV-01).
func (r *Repo) ListLiteracyResults(_ context.Context, tenantID string, f ports.ResultFilter) ([]*literacy.AssessmentResult, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.AssessmentResult{}
	for _, a := range s.results {
		if a.TenantID != tenantID || (f.SubmissionID != "" && a.SubmissionID != f.SubmissionID) ||
			(f.StudentID != "" && a.StudentID != f.StudentID) || (f.Status != "" && a.ReviewStatus != f.Status) {
			continue
		}
		if len(f.ActivityIDs) > 0 && !slices.Contains(f.ActivityIDs, a.ActivityID) {
			continue
		}
		out = append(out, cloneResult(a))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].NeedsAttention != out[j].NeedsAttention {
			return out[i].NeedsAttention
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}
