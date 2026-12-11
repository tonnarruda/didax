package memrepo

import (
	"context"
	"sort"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

func clonePrompt(p *literacy.WritingPrompt) *literacy.WritingPrompt {
	out := *p
	out.SkillCodes = append([]string(nil), p.SkillCodes...)
	out.SuggestedSkillCodes = append([]string(nil), p.SuggestedSkillCodes...)
	out.MotivatingTexts = append([]literacy.MotivatingText(nil), p.MotivatingTexts...)
	return &out
}

// InsertPrompt grava uma proposta.
func (r *Repo) InsertPrompt(_ context.Context, p *literacy.WritingPrompt) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(p.TenantID, p.ID)
	if _, ok := s.prompts[key]; ok {
		return lessonplan.Conflict("proposta já existe")
	}
	s.prompts[key] = clonePrompt(p)
	return nil
}

// UpdatePrompt grava com controle de versão.
func (r *Repo) UpdatePrompt(_ context.Context, p *literacy.WritingPrompt, prevVersion int) error {
	s := r.lit()
	s.mu.Lock()
	defer s.mu.Unlock()
	key := planKey(p.TenantID, p.ID)
	cur, ok := s.prompts[key]
	if !ok {
		return lessonplan.NotFound("proposta não encontrada")
	}
	if cur.Version != prevVersion {
		return lessonplan.VersionConflict(prevVersion, cur.Version)
	}
	s.prompts[key] = clonePrompt(p)
	return nil
}

// FindPrompt busca uma proposta da escola.
func (r *Repo) FindPrompt(_ context.Context, tenantID, id string) (*literacy.WritingPrompt, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.prompts[planKey(tenantID, id)]
	if !ok {
		return nil, lessonplan.NotFound("proposta não encontrada")
	}
	return clonePrompt(p), nil
}

// ListPrompts lista a biblioteca, mais recentes primeiro.
func (r *Repo) ListPrompts(_ context.Context, tenantID string, f ports.PromptFilter) ([]*literacy.WritingPrompt, error) {
	s := r.lit()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []*literacy.WritingPrompt{}
	for _, p := range s.prompts {
		if p.TenantID != tenantID || !promptMatches(p, f) {
			continue
		}
		out = append(out, clonePrompt(p))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func promptMatches(p *literacy.WritingPrompt, f ports.PromptFilter) bool {
	if f.AuthorID != "" && p.AuthorID != f.AuthorID && !(f.IncludeShared && p.Shared && p.Status == literacy.PromptApproved) {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.Status == "" && p.Status == literacy.PromptArchived {
		return false
	}
	if f.Grade != "" && p.Grade != f.Grade {
		return false
	}
	if f.Genre != "" && p.Genre != f.Genre {
		return false
	}
	if f.Origin != "" && p.Origin != f.Origin {
		return false
	}
	if f.SkillCode != "" && !p.HasSkill(f.SkillCode) {
		return false
	}
	return p.Matches(f.Query)
}
