package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func cloneTopic(t *literacy.Topic) *literacy.Topic {
	out := *t
	out.Grades = append([]literacy.Grade(nil), t.Grades...)
	out.MotivatingTexts = append([]literacy.MotivatingText(nil), t.MotivatingTexts...)
	out.SkillCodes = append([]string(nil), t.SkillCodes...)
	return &out
}

// InsertTopic grava um tema.
func (r *Repo) InsertTopic(_ context.Context, t *literacy.Topic) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.topics[t.ID]; ok {
		return lessonplan.Conflict("tema já existe")
	}
	s.topics[t.ID] = cloneTopic(t)
	return nil
}

// FindTopic acha um tema da escola ou DIDAX.
func (r *Repo) FindTopic(_ context.Context, tenantID, id string) (*literacy.Topic, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.topics[id]
	if !ok || (t.TenantID != "" && t.TenantID != tenantID) {
		return nil, lessonplan.NotFound("tema não encontrado")
	}
	return cloneTopic(t), nil
}

// ListTopics lista os temas visíveis para a escola.
func (r *Repo) ListTopics(_ context.Context, tenantID string, f ports.TopicFilter) ([]*literacy.Topic, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.Topic{}
	for _, t := range s.topics {
		if (t.TenantID != "" && t.TenantID != tenantID) || (f.Grade != "" && !t.FitsGrade(f.Grade)) || (f.Area != "" && t.Area != f.Area) || !t.Matches(f.Query) {
			continue
		}
		out = append(out, cloneTopic(t))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Theme < out[j].Theme })
	return out, nil
}

// SeedTopics grava os temas DIDAX que faltam.
func (r *Repo) SeedTopics(_ context.Context, ts []*literacy.Topic) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range ts {
		if _, ok := s.topics[t.ID]; !ok {
			s.topics[t.ID] = cloneTopic(t)
		}
	}
	return nil
}
