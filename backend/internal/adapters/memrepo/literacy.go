package memrepo

import (
	"context"
	"sort"
	"sync"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// literacyStore guarda o Letramento em memória (testes e modo dev). Fica num
// struct próprio, com trava própria, para não inchar o Repo.
type literacyStore struct {
	mu                sync.RWMutex
	rubrics           map[string]*literacy.Rubric // id da versão → versão
	prompts           map[string]*literacy.WritingPrompt
	activities        map[string]*literacy.Activity
	submissions       map[string]*literacy.Submission
	versions          map[string]*literacy.Version
	jobs              map[string]*literacy.Job
	results           map[string]*literacy.AssessmentResult
	topics            map[string]*literacy.Topic
	readingTexts      map[string]*literacy.ReadingText
	readingActivities map[string]*literacy.ReadingActivity
	readingAttempts   map[string]*literacy.ReadingAttempt
	interventions     map[string]*literacy.Intervention
	readingDraws      []*literacy.ReadingDraw
}

func (r *Repo) lit() *literacyStore {
	r.litOnce.Do(func() {
		r.litStore = &literacyStore{rubrics: map[string]*literacy.Rubric{}, prompts: map[string]*literacy.WritingPrompt{}, activities: map[string]*literacy.Activity{},
			submissions: map[string]*literacy.Submission{}, versions: map[string]*literacy.Version{}, jobs: map[string]*literacy.Job{}, results: map[string]*literacy.AssessmentResult{}, topics: map[string]*literacy.Topic{},
			readingTexts: map[string]*literacy.ReadingText{}, readingActivities: map[string]*literacy.ReadingActivity{}, readingAttempts: map[string]*literacy.ReadingAttempt{}, interventions: map[string]*literacy.Intervention{}}
	})
	return r.litStore
}

func cloneRubric(x *literacy.Rubric) *literacy.Rubric {
	out := *x
	out.Grades = append([]literacy.Grade(nil), x.Grades...)
	out.Genres = append([]literacy.Genre(nil), x.Genres...)
	out.Criteria = make([]literacy.Criterion, len(x.Criteria))
	for i, c := range x.Criteria {
		c.Levels = append([]literacy.Level(nil), c.Levels...)
		out.Criteria[i] = c
	}
	return &out
}

func visibleTo(x *literacy.Rubric, tenantID string) bool {
	return x.TenantID == "" || x.TenantID == tenantID
}

// InsertRubric grava uma versão nova.
func (r *Repo) InsertRubric(_ context.Context, x *literacy.Rubric) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.rubrics[x.ID]; ok {
		return lessonplan.Conflict("versão de rubrica já existe")
	}
	s.rubrics[x.ID] = cloneRubric(x)
	return nil
}

// RetireRubric aposenta uma versão da escola.
func (r *Repo) RetireRubric(_ context.Context, tenantID, id string) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	x, ok := s.rubrics[id]
	if !ok || x.TenantID != tenantID {
		return lessonplan.NotFound("rubrica não encontrada")
	}
	x.Status = literacy.RubricRetired
	return nil
}

// FindRubric acha uma versão visível para a escola.
func (r *Repo) FindRubric(_ context.Context, tenantID, id string) (*literacy.Rubric, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.rubrics[id]
	if !ok || !visibleTo(x, tenantID) {
		return nil, lessonplan.NotFound("rubrica não encontrada")
	}
	return cloneRubric(x), nil
}

// FindRubricVersion acha a versão exata de uma rubrica.
func (r *Repo) FindRubricVersion(_ context.Context, tenantID, rubricID string, version int) (*literacy.Rubric, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.rubrics {
		if x.RubricID == rubricID && x.Version == version && visibleTo(x, tenantID) {
			return cloneRubric(x), nil
		}
	}
	return nil, lessonplan.NotFound("versão de rubrica não encontrada")
}

// ListActiveRubrics lista as versões ativas visíveis para a escola.
func (r *Repo) ListActiveRubrics(_ context.Context, tenantID string, f ports.RubricFilter) ([]*literacy.Rubric, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Rubric{}
	for _, x := range s.rubrics {
		if x.Status != literacy.RubricActive || !visibleTo(x, tenantID) {
			continue
		}
		if f.Stage != "" && x.Stage != f.Stage {
			continue
		}
		if f.Grade != "" && !x.FitsGrade(f.Grade) {
			continue
		}
		if f.Genre != "" && !x.FitsGenre(f.Genre) {
			continue
		}
		out = append(out, cloneRubric(x))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// SeedRubrics grava as rubricas DIDAX que faltam.
func (r *Repo) SeedRubrics(_ context.Context, xs []*literacy.Rubric) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range xs {
		if cur, ok := s.rubrics[x.ID]; !ok {
			s.rubrics[x.ID] = cloneRubric(x)
		} else if cur.CreatedBy == "didax" {
			cur.Genres = append(cur.Genres[:0:0], x.Genres...)
		}
	}
	return nil
}
