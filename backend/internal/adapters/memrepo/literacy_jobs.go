package memrepo

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

func cloneJob(j *literacy.Job) *literacy.Job {
	out := *j
	if j.LeaseUntil != nil {
		t := *j.LeaseUntil
		out.LeaseUntil = &t
	}
	return &out
}

// EnqueueLiteracyJob grava a tarefa, idempotente pela chave.
func (r *Repo) EnqueueLiteracyJob(_ context.Context, j *literacy.Job) (*literacy.Job, bool, error) {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.jobs {
		if o.TenantID == j.TenantID && o.IdempotencyKey == j.IdempotencyKey {
			return cloneJob(o), false, nil
		}
	}
	s.jobs[j.ID] = cloneJob(j)
	return cloneJob(j), true, nil
}

// ClaimLiteracyJob pega a próxima tarefa vencida.
func (r *Repo) ClaimLiteracyJob(_ context.Context, now time.Time, lease time.Duration) (*literacy.Job, error) {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	var ready []*literacy.Job
	for _, j := range s.jobs {
		due := (j.Status == literacy.JobQueued || j.Status == literacy.JobWaitingCredits) && !j.NotBefore.After(now)
		stale := j.Status == literacy.JobProcessing && j.LeaseUntil != nil && !j.LeaseUntil.After(now)
		if due || stale {
			ready = append(ready, j)
		}
	}
	if len(ready) == 0 {
		return nil, nil
	}
	sort.Slice(ready, func(a, b int) bool { return ready[a].CreatedAt.Before(ready[b].CreatedAt) })
	j := ready[0]
	until := now.Add(lease)
	j.Status, j.LeaseUntil, j.UpdatedAt = literacy.JobProcessing, &until, now
	j.Attempts++
	return cloneJob(j), nil
}

// UpdateLiteracyJob grava a tarefa.
func (r *Repo) UpdateLiteracyJob(_ context.Context, j *literacy.Job) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.jobs[j.ID]; !ok {
		return lessonplan.NotFound("tarefa não encontrada")
	}
	s.jobs[j.ID] = cloneJob(j)
	return nil
}

// LatestLiteracyJob é a tarefa mais recente da produção.
func (r *Repo) LatestLiteracyJob(_ context.Context, tenantID, submissionID string) (*literacy.Job, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	var best *literacy.Job
	for _, j := range s.jobs {
		if j.TenantID == tenantID && j.SubmissionID == submissionID && (best == nil || j.CreatedAt.After(best.CreatedAt) ||
			(j.CreatedAt.Equal(best.CreatedAt) && j.ID > best.ID)) {
			best = j
		}
	}
	if best == nil {
		return nil, lessonplan.NotFound("tarefa não encontrada")
	}
	return cloneJob(best), nil
}
