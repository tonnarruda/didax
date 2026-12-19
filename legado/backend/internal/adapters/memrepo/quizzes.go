package memrepo

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// quizMem guarda quizzes e imagens com trava própria: o quiz não cruza com os
// outros mapas do repositório.
type quizMem struct {
	mu      sync.Mutex
	quizzes map[string]*quiz.Quiz
	images  map[string]*quiz.Image
}

func newQuizMem() *quizMem {
	return &quizMem{quizzes: map[string]*quiz.Quiz{}, images: map[string]*quiz.Image{}}
}

func cloneQuiz(q *quiz.Quiz) *quiz.Quiz {
	out := *q
	out.Questions = make([]quiz.Question, len(q.Questions))
	for i, item := range q.Questions {
		item.Choices = append([]string(nil), item.Choices...)
		item.SkillCodes = append([]string(nil), item.SkillCodes...)
		out.Questions[i] = item
	}
	if q.DeletedAt != nil {
		t := *q.DeletedAt
		out.DeletedAt = &t
	}
	out.AITrack = q.AITrack.Clone()
	return &out
}

// InsertQuiz grava um quiz novo.
func (r *Repo) InsertQuiz(_ context.Context, q *quiz.Quiz) error {
	m := r.quizzes
	m.mu.Lock()
	defer m.mu.Unlock()
	key := planKey(q.TenantID, q.ID)
	if _, ok := m.quizzes[key]; ok {
		return lessonplan.Conflict("quiz já existe")
	}
	m.quizzes[key] = cloneQuiz(q)
	return nil
}

// UpdateQuiz grava o quiz se a versão gravada ainda é prevVersion.
func (r *Repo) UpdateQuiz(_ context.Context, q *quiz.Quiz, prevVersion int) error {
	m := r.quizzes
	m.mu.Lock()
	defer m.mu.Unlock()
	key := planKey(q.TenantID, q.ID)
	cur, ok := m.quizzes[key]
	if !ok {
		return lessonplan.NotFound("quiz não encontrado")
	}
	if cur.Version != prevVersion {
		return quizVersionConflict()
	}
	m.quizzes[key] = cloneQuiz(q)
	return nil
}

// FindQuizByID busca um quiz da escola.
func (r *Repo) FindQuizByID(_ context.Context, tenantID, id string) (*quiz.Quiz, error) {
	m := r.quizzes
	m.mu.Lock()
	defer m.mu.Unlock()
	q, ok := m.quizzes[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("quiz não encontrado")
	}
	return cloneQuiz(q), nil
}

// ListQuizzes lista os quizzes, o mais recente primeiro.
func (r *Repo) ListQuizzes(_ context.Context, tenantID, ownerID string, filter ports.QuizFilter) ([]*quiz.Quiz, error) {
	m := r.quizzes
	m.mu.Lock()
	defer m.mu.Unlock()
	text := strings.ToLower(strings.TrimSpace(filter.Text))
	out := make([]*quiz.Quiz, 0)
	for _, q := range m.quizzes {
		if q.TenantID != tenantID || (ownerID != "" && q.OwnerID != ownerID) || q.Trashed() != filter.Trashed {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(q.Title), text) {
			continue
		}
		out = append(out, cloneQuiz(q))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

// InsertQuizImage grava a imagem de uma pergunta.
func (r *Repo) InsertQuizImage(_ context.Context, img *quiz.Image) error {
	m := r.quizzes
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *img
	cp.Data = append([]byte(nil), img.Data...)
	m.images[planKey(img.TenantID, img.ID)] = &cp
	return nil
}

// FindQuizImage busca a imagem de uma pergunta.
func (r *Repo) FindQuizImage(_ context.Context, tenantID, id string) (*quiz.Image, error) {
	m := r.quizzes
	m.mu.Lock()
	defer m.mu.Unlock()
	img, ok := m.images[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("imagem não encontrada")
	}
	cp := *img
	cp.Data = append([]byte(nil), img.Data...)
	return &cp, nil
}

func quizVersionConflict() error {
	return &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: "o quiz foi alterado em outra aba: recarregue para ver a versão atual"}
}
