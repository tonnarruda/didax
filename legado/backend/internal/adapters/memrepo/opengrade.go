package memrepo

import (
	"context"
	"sort"
	"sync"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
)

// Cache de resultado e jobs da correção por questão (P3), em memória, com
// trava própria (criados na primeira chamada).
type openGradeStore struct {
	mu    sync.Mutex
	cache map[string]opengrade.Entry // chave: tenantID + "/" + hash
	jobs  map[string]*opengrade.Job  // chave: tenantID + "/" + jobID
}

var openGradeStores sync.Map // *Repo → *openGradeStore

func (r *Repo) openGrade() *openGradeStore {
	v, _ := openGradeStores.LoadOrStore(r, &openGradeStore{cache: map[string]opengrade.Entry{}, jobs: map[string]*opengrade.Job{}})
	return v.(*openGradeStore)
}

func (r *Repo) FindOpenGrades(_ context.Context, tenantID string, keys []string) (map[string]opengrade.Entry, error) {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	out := map[string]opengrade.Entry{}
	for _, k := range keys {
		if e, ok := st.cache[tenantID+"/"+k]; ok {
			out[k] = e
		}
	}
	return out, nil
}

func (r *Repo) SaveOpenGrades(_ context.Context, entries []opengrade.Entry) error {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, e := range entries {
		k := e.TenantID + "/" + e.Key
		if old, ok := st.cache[k]; ok && !opengrade.Prefer(old, e) {
			continue
		}
		st.cache[k] = e
	}
	return nil
}

func (r *Repo) DeleteOpenGradesByAssessment(_ context.Context, tenantID, assessmentID string) error {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	for k, e := range st.cache {
		if e.TenantID == tenantID && e.AssessmentID == assessmentID {
			delete(st.cache, k)
		}
	}
	return nil
}

// OpenGradeCacheSize conta as notas guardadas (testes).
func (r *Repo) OpenGradeCacheSize() int {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	return len(st.cache)
}

func cloneOpenGradeJob(j *opengrade.Job) *opengrade.Job {
	c := *j
	c.Parts = make([]opengrade.JobPart, len(j.Parts))
	for i, p := range j.Parts {
		p.Numbers = func() map[int]string {
			m := make(map[int]string, len(p.Numbers))
			for k, v := range p.Numbers {
				m[k] = v
			}
			return m
		}()
		c.Parts[i] = p
	}
	return &c
}

func (r *Repo) InsertOpenGradeJob(_ context.Context, j *opengrade.Job) error {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	st.jobs[j.TenantID+"/"+j.ID] = cloneOpenGradeJob(j)
	return nil
}

func (r *Repo) UpdateOpenGradeJob(_ context.Context, j *opengrade.Job) error {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	k := j.TenantID + "/" + j.ID
	if _, ok := st.jobs[k]; !ok {
		return lessonplan.NotFound("correção em segundo plano não encontrada")
	}
	st.jobs[k] = cloneOpenGradeJob(j)
	return nil
}

func (r *Repo) FindOpenGradeJob(_ context.Context, tenantID, id string) (*opengrade.Job, error) {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	j, ok := st.jobs[tenantID+"/"+id]
	if !ok {
		return nil, lessonplan.NotFound("correção em segundo plano não encontrada")
	}
	return cloneOpenGradeJob(j), nil
}

func (r *Repo) LatestOpenGradeJob(_ context.Context, tenantID, assessmentID, classID string) (*opengrade.Job, error) {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	var best *opengrade.Job
	for _, j := range st.jobs {
		if j.TenantID != tenantID || j.AssessmentID != assessmentID || j.ClassID != classID {
			continue
		}
		if best == nil || j.CreatedAt.After(best.CreatedAt) || (j.CreatedAt.Equal(best.CreatedAt) && j.ID > best.ID) {
			best = j
		}
	}
	if best == nil {
		return nil, nil
	}
	return cloneOpenGradeJob(best), nil
}

func (r *Repo) RunningOpenGradeJobs(_ context.Context, limit int) ([]*opengrade.Job, error) {
	st := r.openGrade()
	st.mu.Lock()
	defer st.mu.Unlock()
	var out []*opengrade.Job
	for _, j := range st.jobs {
		if j.Status == opengrade.JobRunning {
			out = append(out, cloneOpenGradeJob(j))
		}
	}
	sort.Slice(out, func(i, k int) bool { return out[i].UpdatedAt.Before(out[k].UpdatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
