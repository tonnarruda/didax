package app

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/llm"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Busca de habilidades (FR-67).
const (
	SkillSearchDefault  = 20
	SkillSearchMax      = 100
	SkillSearchMaxCodes = 100
)

// SkillQuery é o GET /ai/bncc-skills.
type SkillQuery struct {
	ClassGroupID string
	SubjectID    string
	Q            string
	Codes        []string
	Limit        int
}

// SearchSkills devolve habilidades da série e disciplina da turma (FR-67): por
// lista de códigos, ou por busca sem acento no código e na descrição.
func (s *Service) SearchSkills(ctx context.Context, rc reqctx.RequestContext, q SkillQuery) ([]prompts.Skill, error) {
	var f errs.Fields
	f.Check(q.ClassGroupID != "", "classGroupId", errs.ReasonRequired)
	f.Check(q.SubjectID != "", "subjectId", errs.ReasonRequired)
	f.Check(q.Limit >= 0 && q.Limit <= SkillSearchMax, "limit", errs.ReasonOutOfRange)
	f.Check(len(q.Codes) <= SkillSearchMaxCodes, "codes", "too_many")
	if err := f.Err(); err != nil {
		return nil, err
	}
	if q.Limit == 0 {
		q.Limit = SkillSearchDefault
	}
	acc, err := s.authorize(ctx, rc, q.ClassGroupID, q.SubjectID)
	if err != nil {
		return nil, err
	}
	all, err := s.Curriculum.ListBnccSkills(ctx, acc.GradeLevelID, q.SubjectID)
	if err != nil {
		return nil, err
	}
	codes := map[string]bool{}
	for _, c := range q.Codes {
		if c = strings.ToUpper(strings.TrimSpace(c)); c != "" {
			codes[c] = true
		}
	}
	term := prompts.Fold(strings.TrimSpace(q.Q))
	out := []prompts.Skill{}
	for _, sk := range toSkills(all) {
		if len(out) == q.Limit {
			break
		}
		switch {
		case len(codes) > 0:
			if !codes[sk.Code] {
				continue
			}
		case term != "":
			if !strings.Contains(prompts.Fold(sk.Code+" "+sk.Description), term) {
				continue
			}
		}
		out = append(out, sk)
	}
	return out, nil
}

// prepared é uma ação com o briefing validado e o acesso conferido.
type prepared struct {
	target
	briefing  domain.Briefing
	preferred []prompts.Skill
}

// prepare aplica, nesta ordem, a validação do briefing (FR-63, FR-64), o
// limite de uso (BR-46) e o acesso (FR-65). A assinatura e o catálogo vêm
// depois, em prepareCharge, para que a repetição idempotente não dependa deles.
func (s *Service) prepare(ctx context.Context, rc reqctx.RequestContext, in domain.Briefing, key string) (domain.Briefing, error) {
	b := in.Normalize()
	if err := b.Validate(); err != nil {
		return b, err
	}
	if err := checkKey(key); err != nil {
		return b, err
	}
	if rc.ActiveSchoolID == "" || !domain.CanUseAI(rc.Role) {
		return b, errs.NewForbidden(MsgNoAccess)
	}
	return b, s.Limits.Allow(rc.UserID, rc.ActiveSchoolID, s.Clock.Now())
}

// prepareCharge confere a assinatura (D-31), carrega o catálogo e as
// habilidades pedidas (FR-65) e confirma que a IA está ligada.
func (s *Service) prepareCharge(ctx context.Context, rc reqctx.RequestContext, b domain.Briefing, t target) (prepared, error) {
	if err := s.canConsume(ctx, rc.ActiveSchoolID); err != nil {
		return prepared{}, err
	}
	t, err := s.loadTarget(ctx, rc, t.access, b.SubjectID)
	if err != nil {
		return prepared{}, err
	}
	pref, err := t.preferred(b.PreferredSkills)
	if err != nil {
		return prepared{}, err
	}
	if _, err := s.generator(); err != nil {
		return prepared{}, err
	}
	return prepared{target: t, briefing: b, preferred: pref}, nil
}

// ClarifyResult é a resposta do esclarecimento (FR-66).
type ClarifyResult struct {
	Questions   []domain.ClarifyQuestion
	CreditsUsed int
	Available   int
}

// Clarify devolve até 3 perguntas sobre o briefing (FR-66). Plano anual não
// passa pelo esclarecimento: lista vazia, sem IA e sem cobrar.
func (s *Service) Clarify(ctx context.Context, rc reqctx.RequestContext, in domain.Briefing) (ClarifyResult, error) {
	b, err := s.prepare(ctx, rc, in, "")
	if err != nil {
		return ClarifyResult{}, err
	}
	acc, err := s.School.ValidateClassSubjectAccess(ctx, rc.ActiveSchoolID, b.ClassGroupID, b.SubjectID, rc.UserID, string(rc.Role))
	if err != nil {
		return ClarifyResult{}, err
	}
	if domain.SkipsClarify(b) {
		return ClarifyResult{Questions: []domain.ClarifyQuestion{}, Available: s.available(ctx, rc.ActiveSchoolID)}, nil
	}
	p, err := s.prepareCharge(ctx, rc, b, target{access: acc})
	if err != nil {
		return ClarifyResult{}, err
	}
	r, err := s.reserve(ctx, rc, domain.ActionClarify, "")
	if err != nil {
		return ClarifyResult{}, err
	}
	actx, cancel := s.actionCtx(ctx)
	defer cancel()
	qs, call, err := s.Generator.Clarify(actx, prompts.ClarifyMessage(b, p.ctx, p.preferred))
	s.recordCall(ctx, rc, r.OperationID, domain.ActionClarify, call)
	if err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		return ClarifyResult{}, err
	}
	qs = domain.CleanQuestions(qs)
	return ClarifyResult{Questions: qs, CreditsUsed: r.Total(), Available: s.settle(ctx, rc, r, "")}, nil
}

// GenerateInput é o pedido de geração (FR-68).
type GenerateInput struct {
	Briefing       domain.Briefing
	IdempotencyKey string
	// Progress recebe as seções na ordem em que o modelo as escreve (FR-69). Pode ser nil.
	Progress llm.Progress
}

// PlanResult é a resposta de uma ação que grava ou altera um plano.
type PlanResult struct {
	Plan        domain.Plan
	CreditsUsed int
	Available   int
	BnccRemoved []string
	// Replayed: a mesma Idempotency-Key devolveu o plano já gravado (200, sem cobrar).
	Replayed bool
}

// Generate gera um plano de aula ou anual (FR-68), cobrando só se der certo (BR-43).
func (s *Service) Generate(ctx context.Context, rc reqctx.RequestContext, in GenerateInput) (PlanResult, error) {
	b, err := s.prepare(ctx, rc, in.Briefing, in.IdempotencyKey)
	if err != nil {
		return PlanResult{}, err
	}
	acc, err := s.School.ValidateClassSubjectAccess(ctx, rc.ActiveSchoolID, b.ClassGroupID, b.SubjectID, rc.UserID, string(rc.Role))
	if err != nil {
		return PlanResult{}, err
	}
	if res, ok, err := s.replay(ctx, rc, in.IdempotencyKey); ok || err != nil {
		return res, err
	}
	p, err := s.prepareCharge(ctx, rc, b, target{access: acc})
	if err != nil {
		return PlanResult{}, err
	}
	action := domain.ActionGenerateLesson
	if b.IsAnnual() {
		action = domain.ActionGenerateAnnual
	}
	r, err := s.reserve(ctx, rc, action, opPrefix(rc, in.IdempotencyKey))
	if err != nil {
		return PlanResult{}, err
	}
	plan, removed, err := s.runGenerate(ctx, p, r, action, in.Progress)
	if err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		return PlanResult{}, err
	}
	plan.IdempotencyKey = in.IdempotencyKey
	saved, err := s.Repo.InsertPlan(context.WithoutCancel(ctx), plan)
	if err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		// outra execução com a mesma chave gravou antes: devolve a dela
		if res, ok, rerr := s.replay(ctx, rc, in.IdempotencyKey); ok && rerr == nil {
			return res, nil
		}
		return PlanResult{}, err
	}
	return PlanResult{Plan: saved, CreditsUsed: r.Total(), Available: s.settle(ctx, rc, r, saved.ID), BnccRemoved: removed}, nil
}

// replay devolve o plano já gravado com a Idempotency-Key do autor (FR-70).
func (s *Service) replay(ctx context.Context, rc reqctx.RequestContext, key string) (PlanResult, bool, error) {
	if key == "" {
		return PlanResult{}, false, nil
	}
	p, err := s.Repo.PlanByIdempotencyKey(ctx, rc.ActiveSchoolID, rc.UserID, key)
	if errs.Is(err, errs.NotFound) {
		return PlanResult{}, false, nil
	}
	if err != nil {
		return PlanResult{}, false, err
	}
	return PlanResult{Plan: p, BnccRemoved: p.BnccRemoved, Available: s.available(ctx, rc.ActiveSchoolID), Replayed: true}, true, nil
}

// runGenerate chama o modelo, registra a chamada e pós-processa (BR-50).
func (s *Service) runGenerate(ctx context.Context, p prepared, r domain.Reservation, a domain.Action, progress llm.Progress) (domain.Plan, []string, error) {
	b := p.briefing
	actx, cancel := s.actionCtx(ctx)
	defer cancel()
	g, call, err := s.Generator.Generate(actx, prompts.GenerateMessage(b, p.ctx, p.preferred, p.skills), b.Kind, progress)
	s.recordCall(ctx, p.rc, r.OperationID, a, call)
	if err != nil {
		return domain.Plan{}, nil, err
	}
	removed, err := domain.PostProcess(&g, b, p.candidates())
	if err != nil {
		return domain.Plan{}, nil, err
	}
	now := s.Clock.Now()
	stored := b.Stored()
	return domain.Plan{ID: s.IDs.NewID(), SchoolID: p.rc.ActiveSchoolID, AcademicYearID: p.access.AcademicYearID,
		ClassGroupID: b.ClassGroupID, GradeLevelID: p.access.GradeLevelID, SubjectID: b.SubjectID,
		AuthorUserID: p.rc.UserID, Kind: b.Kind, Origin: domain.OriginAI, Title: g.Title,
		DurationMinutes: b.DurationMinutes, Wizard: &stored, Content: g.Content, Annual: g.Annual,
		BnccRemoved: removed, OperationID: r.OperationID, Version: 1, CreatedAt: now, UpdatedAt: now}, removed, nil
}
