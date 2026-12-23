package literacy

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Propostas de produção textual (SPEC-023 Entrega C).

func (s *Service) promptsReady() error {
	if s.prompts == nil || s.rubrics == nil {
		return lessonplan.Internal("propostas do Letramento indisponíveis", nil)
	}
	return nil
}

// canSeePrompt: professor vê as próprias e as compartilhadas aprovadas;
// coordenação, direção e administração veem a escola (LF-12).
func canSeePrompt(actor lessonplan.Actor, p *lit.WritingPrompt) bool {
	if access.ScopeOf(actor.Role, access.Literacy, access.View) == access.Tenant {
		return true
	}
	return p.AuthorID == actor.UserID || (p.Shared && p.Status == lit.PromptApproved)
}

func canChangePrompt(actor lessonplan.Actor, p *lit.WritingPrompt) error {
	switch access.ScopeOf(actor.Role, access.Literacy, access.Manage) {
	case access.Tenant:
		return nil
	case access.Own:
		if p.AuthorID == actor.UserID {
			return nil
		}
	}
	return lessonplan.Forbidden("só quem criou a proposta ou a administração pode alterá-la")
}

// validateSkills recusa código BNCC inexistente digitado pelo professor
// (regra F1-15 do projeto); tolerated são os que a proposta já tinha.
func (s *Service) validateSkills(codes, tolerated []string) ([]string, error) {
	return ports.ValidateSkillCodes(s.catalog, codes, tolerated, "skill_codes")
}

// sanitizeSkills descarta os códigos que a IA inventou (PP-12): só ficam os
// do catálogo. Sem catálogo carregado, passa tudo.
func (s *Service) sanitizeSkills(codes []string) []string {
	official, _ := ports.CheckSkillCodes(s.catalog, codes)
	return official
}

// CreatePrompt cria um rascunho manual.
func (s *Service) CreatePrompt(ctx context.Context, actor lessonplan.Actor, in lit.PromptInput) (*lit.WritingPrompt, error) {
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	if err := s.requirePart(ctx, actor.TenantID, in.RubricID); err != nil {
		return nil, err
	}
	codes, err := s.validateSkills(in.SkillCodes, nil)
	if err != nil {
		return nil, err
	}
	in.SkillCodes = codes
	p, err := lit.NewPrompt(s.ids.NewID("wpr"), actor.TenantID, actor.UserID, in, lit.OriginManual, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.prompts.InsertPrompt(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetPrompt devolve uma proposta visível ao ator.
func (s *Service) GetPrompt(ctx context.Context, actor lessonplan.Actor, id string) (*lit.WritingPrompt, error) {
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	p, err := s.prompts.FindPrompt(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if !canSeePrompt(actor, p) {
		return nil, lessonplan.NotFound("proposta não encontrada")
	}
	return p, nil
}

// ListPrompts é a biblioteca (PP-20).
func (s *Service) ListPrompts(ctx context.Context, actor lessonplan.Actor, f ports.PromptFilter) ([]*lit.WritingPrompt, error) {
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canView(actor); err != nil {
		return nil, err
	}
	if access.ScopeOf(actor.Role, access.Literacy, access.View) != access.Tenant {
		f.AuthorID, f.IncludeShared = actor.UserID, true
	}
	return s.prompts.ListPrompts(ctx, actor.TenantID, f)
}

// UpdatePrompt edita com controle de versão (PP-03).
func (s *Service) UpdatePrompt(ctx context.Context, actor lessonplan.Actor, id string, in lit.PromptInput, expectedVersion int) (*lit.WritingPrompt, error) {
	p, err := s.loadForChange(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := s.requirePart(ctx, actor.TenantID, in.RubricID); err != nil {
		return nil, err
	}
	codes, err := s.validateSkills(in.SkillCodes, append(append([]string{}, p.SkillCodes...), p.SuggestedSkillCodes...))
	if err != nil {
		return nil, err
	}
	in.SkillCodes = codes
	prev := p.Version
	if err := p.Update(in, expectedVersion, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.prompts.UpdatePrompt(ctx, p, prev); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) loadForChange(ctx context.Context, actor lessonplan.Actor, id string) (*lit.WritingPrompt, error) {
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	p, err := s.prompts.FindPrompt(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if !canSeePrompt(actor, p) {
		return nil, lessonplan.NotFound("proposta não encontrada")
	}
	if err := canChangePrompt(actor, p); err != nil {
		return nil, err
	}
	return p, nil
}

// activeRubric acha a versão ativa da rubrica escolhida na proposta.
func (s *Service) activeRubric(ctx context.Context, tenantID, rubricID string) (*lit.Rubric, error) {
	list, err := s.rubrics.ListActiveRubrics(ctx, tenantID, ports.RubricFilter{})
	if err != nil {
		return nil, err
	}
	for _, r := range list {
		if r.RubricID == rubricID {
			return r, nil
		}
	}
	return nil, lessonplan.Invalid("rubrica não encontrada ou aposentada", lessonplan.FieldError{Field: "rubric_id", Reason: "invalid"})
}

// ApprovePrompt libera a proposta para publicar (PRD §6.3).
func (s *Service) ApprovePrompt(ctx context.Context, actor lessonplan.Actor, id string) (*lit.WritingPrompt, error) {
	p, err := s.loadForChange(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	var r *lit.Rubric
	if p.RubricID != "" {
		if r, err = s.activeRubric(ctx, actor.TenantID, p.RubricID); err != nil {
			return nil, err
		}
	}
	prev := p.Version
	if err := p.Approve(r, s.clock.Now()); err != nil {
		return nil, err
	}
	p.Version++
	if err := s.prompts.UpdatePrompt(ctx, p, prev); err != nil {
		return nil, err
	}
	return p, nil
}

// ArchivePrompt tira a proposta da biblioteca.
func (s *Service) ArchivePrompt(ctx context.Context, actor lessonplan.Actor, id string) (*lit.WritingPrompt, error) {
	p, err := s.loadForChange(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	prev := p.Version
	p.Archive(s.clock.Now())
	p.Version++
	if err := s.prompts.UpdatePrompt(ctx, p, prev); err != nil {
		return nil, err
	}
	return p, nil
}

// CopyPrompt reutiliza uma proposta visível como rascunho próprio (PP-21).
func (s *Service) CopyPrompt(ctx context.Context, actor lessonplan.Actor, id string) (*lit.WritingPrompt, error) {
	if err := canManage(actor); err != nil {
		return nil, err
	}
	src, err := s.GetPrompt(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	cp := src.Copy(s.ids.NewID("wpr"), actor.TenantID, actor.UserID, s.clock.Now())
	if err := s.prompts.InsertPrompt(ctx, cp); err != nil {
		return nil, err
	}
	return cp, nil
}

// GenerateInput é o pedido de proposta gerada por IA (PP-10).
type GenerateInput struct {
	Grade      lit.Grade
	Genre      lit.Genre
	Goal       string
	Theme      string
	SkillCodes []string
	RubricID   string
}

// GeneratePrompt pede um rascunho à IA e o grava como proposta "ai" em
// rascunho: nada é publicado sem aprovação (PRD §6.3). Gênero e série são os
// pedidos, não os que a IA devolver; código BNCC inventado é descartado e as
// sugestões da IA ficam pendentes de aceite (PP-12, PP-23).
func (s *Service) GeneratePrompt(ctx context.Context, actor lessonplan.Actor, in GenerateInput) (*lit.WritingPrompt, error) {
	if err := s.promptsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	if err := s.requirePart(ctx, actor.TenantID, in.RubricID); err != nil {
		return nil, err
	}
	if !in.Grade.Valid() || !in.Genre.AllowedForGrade(in.Grade) {
		return nil, lessonplan.Invalid("escolha série e gênero válidos", lessonplan.FieldError{Field: "genre", Reason: "not_allowed_for_stage"})
	}
	chosen, err := s.validateSkills(in.SkillCodes, nil)
	if err != nil {
		return nil, err
	}
	g, err := s.ai.GenerateWritingPrompt(ctx, ports.PromptGenerationInput{Grade: in.Grade.Label(), Stage: string(in.Grade.Stage()),
		Genre: in.Genre.Label(), Goal: strings.TrimSpace(in.Goal), Theme: strings.TrimSpace(in.Theme), SkillCodes: chosen,
		AllowedSkills: ports.WritingSkillOptions(s.catalog, chosen, in.Grade.Label())})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	// As habilidades da IA saem da lista oficial da série (A-38) e entram
	// vinculadas, como no banco de questões; antes ficavam como sugestão a
	// aceitar (decisão do Ton, 2026-12-16). O professor remove as que não quiser.
	linked := append([]string{}, chosen...)
	isChosen := map[string]bool{}
	for _, c := range chosen {
		isChosen[strings.ToUpper(c)] = true
	}
	for _, c := range s.sanitizeSkills(g.SkillCodes) {
		if !isChosen[strings.ToUpper(c)] {
			isChosen[strings.ToUpper(c)] = true
			linked = append(linked, c)
		}
	}
	var suggested []string
	texts := make([]lit.MotivatingText, 0, len(g.MotivatingTexts))
	for _, t := range g.MotivatingTexts {
		if strings.TrimSpace(t.Body) == "" {
			continue
		}
		texts = append(texts, lit.MotivatingText{Title: t.Title, Body: t.Body, Source: lit.AIMotivatingSource})
		if len(texts) == lit.MaxMotivatingTexts {
			break
		}
	}
	minW, maxW := g.MinWords, g.MaxWords
	if minW < 0 || maxW <= 0 || minW > maxW || maxW > 5000 {
		minW, maxW = 0, 0
	}
	pin := lit.PromptInput{Title: g.Title, Theme: g.Theme, Description: g.Description, Grade: in.Grade, Genre: in.Genre,
		Goal: g.Goal, Instructions: g.Instructions, MinWords: minW, MaxWords: maxW, SkillCodes: linked,
		SuggestedSkillCodes: suggested, RubricID: in.RubricID, MotivatingTexts: texts}
	// Sem rubrica escolhida, a DIDAX do tipo de texto que a IA escreveu: carta
	// argumentativa vai para a rubrica de opinião, não para a de narrar (A-39).
	if pin.RubricID == "" {
		if id := lit.DefaultRubricFor(in.Grade, in.Genre, g.Argumentative); id != "" {
			if _, err := s.activeRubric(ctx, actor.TenantID, id); err == nil {
				pin.RubricID = id
			}
		}
	}
	if strings.TrimSpace(pin.Title) == "" {
		pin.Title = "Proposta de " + strings.ToLower(in.Genre.Label())
	}
	p, err := lit.NewPrompt(s.ids.NewID("wpr"), actor.TenantID, actor.UserID, pin, lit.OriginAI, s.clock.Now())
	if err != nil {
		return nil, lessonplan.AIInvalidOutput("a proposta gerada não passou na validação", err)
	}
	if err := s.prompts.InsertPrompt(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}
