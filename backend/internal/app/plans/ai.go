package plans

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AIInput é o payload de uma ação de IA — FR-31 a FR-33.
type AIInput struct {
	Action          lessonplan.AIAction
	Section         lessonplan.Section
	Instruction     string
	ExpectedVersion int
}

// AIResult é o resultado de uma ação de IA.
//
// Ações que alteram o plano devolvem Plan e Summary. Ações delegadas a outros
// módulos devolvem Handoff e deixam o plano intocado (FR-33).
type AIResult struct {
	Plan    *lessonplan.Plan
	Summary string
	Handoff *lessonplan.Handoff
}

// ApplyAI executa uma ação de IA sobre o plano — FR-31 a FR-34.
func (s *Service) ApplyAI(ctx context.Context, actor lessonplan.Actor, id string, in AIInput) (AIResult, error) {
	if !in.Action.Valid() {
		return AIResult{}, lessonplan.Invalid("ação de IA desconhecida",
			lessonplan.FieldError{Field: "action", Reason: "invalid"})
	}

	// Slides são material: sem Engajamento, a ação não existe (SPEC-022 MD-23).
	if err := slidesModule(ctx, in.Action.HandoffModule()); err != nil {
		return AIResult{}, err
	}

	// Ações delegadas só leem o plano — exigem visualizar, não editar (FR-33).
	if in.Action.IsHandoff() {
		return s.handoff(ctx, actor, id, in.Action)
	}

	p, err := s.load(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return AIResult{}, err
	}
	if err := p.EnsureMutable(); err != nil {
		return AIResult{}, err
	}
	if err := s.checkExpectedVersion(p, in.ExpectedVersion); err != nil {
		return AIResult{}, err
	}

	section := in.Section
	if section == "" {
		section = lessonplan.SectionAll
	}
	if p.Kind.OrLesson() == lessonplan.KindAnnual {
		// FR-47: no plano anual valem as ações de reescrita e adaptação, sobre
		// o ano inteiro (as seções são da aula: etapas, tarefa de casa...).
		if !in.Action.AllowedForAnnual() {
			return AIResult{}, lessonplan.Invalid("essa ação de IA é para plano de aula, não para plano anual",
				lessonplan.FieldError{Field: "action", Reason: "not_for_annual"})
		}
		section = lessonplan.SectionAll
	}

	req := lessonplan.TransformInput{
		Action:      in.Action,
		Section:     section,
		Instruction: in.Instruction,
		Info:        p.Info.Clone(),
		Content:     p.Content.Clone(),
	}
	if err := req.Validate(); err != nil {
		return AIResult{}, err
	}

	out, err := s.ai.Transform(ctx, req)
	if err != nil {
		// O plano fica intacto quando a IA falha (FR-34, TC-N01).
		return AIResult{}, wrapAIError(err)
	}
	removed := s.checkBNCC(&out.Content)
	// O filtro não pode deixar sem BNCC um plano que tinha: melhor recusar a
	// ação do que gravar o plano sem habilidades.
	if len(removed) > 0 && len(p.Content.Skills) > 0 && len(out.Content.Skills) == 0 {
		return AIResult{}, lessonplan.AIInvalidOutput("a IA não devolveu nenhuma habilidade BNCC válida", nil)
	}
	if p.Kind.OrLesson() == lessonplan.KindLesson {
		lessonplan.FitStageDurations(out.Content.Stages, p.Info.DurationMinutes)
	}
	if err := out.Validate(); err != nil {
		return AIResult{}, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}

	if err := p.ApplyContent(out.Content, s.clock.Now()); err != nil {
		return AIResult{}, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}
	if err := s.persistChange(ctx, p, true, lessonplan.ReasonAI(in.Action), actor); err != nil {
		return AIResult{}, err
	}

	s.track(ctx, ports.EventUpdated, actor, p, map[string]any{
		"version": p.Version,
		"ai":      string(in.Action),
		"section": string(section),
	})
	s.track(ctx, ports.EventSaved, actor, p, map[string]any{"version": p.Version})

	p.BNCCRemoved = removed
	return AIResult{Plan: p, Summary: out.Summary}, nil
}

// handoff projeta o plano para o módulo de destino sem alterá-lo — FR-33.
func (s *Service) handoff(ctx context.Context, actor lessonplan.Actor, id string, action lessonplan.AIAction) (AIResult, error) {
	p, err := s.load(ctx, actor, id, lessonplan.CapView)
	if err != nil {
		return AIResult{}, err
	}
	if p.Status == lessonplan.StatusTrashed {
		return AIResult{}, lessonplan.Conflict("plano na lixeira não pode gerar novos materiais; restaure-o antes")
	}

	h, err := p.BuildHandoff(action)
	if err != nil {
		return AIResult{}, err
	}
	if s.handoffs != nil {
		if err := s.handoffs.UpsertHandoff(ctx, actor.TenantID, actor.UserID, h.Module, h); err != nil {
			return AIResult{}, err
		}
	}
	return AIResult{Handoff: &h}, nil
}

// GetHandoff devolve a semente persistida do módulo de destino.
func (s *Service) GetHandoff(ctx context.Context, actor lessonplan.Actor, module string) (*lessonplan.Handoff, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.ValidHandoffModule(module) {
		return nil, lessonplan.Invalid("módulo de handoff desconhecido", lessonplan.FieldError{Field: "module", Reason: "invalid"})
	}
	if err := slidesModule(ctx, module); err != nil {
		return nil, err
	}
	if s.handoffs == nil {
		return nil, lessonplan.NotFound("handoff não encontrado")
	}
	return s.handoffs.FindHandoff(ctx, actor.TenantID, actor.UserID, module)
}

// slidesModule recusa o handoff para slides sem o módulo Engajamento
// (SPEC-022 MD-23). Os outros destinos são do núcleo.
func slidesModule(ctx context.Context, handoffModule string) error {
	if handoffModule == "slides" && !school.ModuleEnabled(ctx, school.ModuleEngajamento) {
		return school.ErrModuleDisabled(school.ModuleEngajamento)
	}
	return nil
}
