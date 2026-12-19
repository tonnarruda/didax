package plans

import (
	"context"
	"strings"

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

	// Slides são material: sem o Gestão, a ação não existe (SPEC-022 MD-23).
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
	if section == lessonplan.SectionAll {
		section = in.Action.OutputSection()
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

	// O plano fica intacto quando a IA falha ou a revisão é recusada (FR-34,
	// TC-N01).
	rev, err := s.revise(ctx, req, p.Kind.OrLesson())
	if err != nil {
		return AIResult{}, err
	}
	duration := p.Info.DurationMinutes
	p.Info.DurationMinutes = rev.duration
	if err := p.ApplyContent(rev.content, s.clock.Now()); err != nil {
		p.Info.DurationMinutes = duration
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

	p.BNCCRemoved = rev.removed
	return AIResult{Plan: p, Summary: rev.summary}, nil
}

// maxRevisionAttempts: a revisão que as proteções recusam é pedida de novo. Na
// rodada real de 2026-12-14 o Haiku 5.5 errou cerca de 1 em 3 respostas, de
// forma independente; com três tentativas, a recusa chega ao professor em
// cerca de 1 em 30 ações. Cada chamada custa frações de centavo e o crédito
// do professor é cobrado uma vez só, pela requisição.
const maxRevisionAttempts = 3

// revision é a revisão da IA já conferida e pronta para gravar.
type revision struct {
	content  lessonplan.Content
	duration int
	summary  string
	removed  []string
}

// revise pede a revisão à IA e só a devolve se passar nas proteções:
// nenhuma seção que tinha conteúdo volta vazia, nenhum texto de enchimento
// ("[]"), só a seção pedida muda, e encurtar/ampliar mudam de fato a carga
// horária. Recusada, pede de novo uma vez; a segunda recusa vira erro e o
// plano fica como estava.
func (s *Service) revise(ctx context.Context, req lessonplan.TransformInput, kind lessonplan.Kind) (revision, error) {
	var last error
	for attempt := 1; attempt <= maxRevisionAttempts; attempt++ {
		out, err := s.ai.Transform(ctx, req)
		if err == nil {
			var rev revision
			if rev, err = s.checkRevision(req, kind, out); err == nil {
				return rev, nil
			}
		}
		err = wrapAIError(err)
		if lessonplan.CodeOf(err) != lessonplan.CodeAIInvalidOutput {
			return revision{}, err
		}
		s.log.WarnContext(ctx, "revisão da IA recusada", "action", string(req.Action),
			"section", string(req.Section), "attempt", attempt, "reason", aiValidationMessage(err))
		last = err
	}
	return revision{}, last
}

// checkRevision aplica as proteções sobre uma resposta da IA.
func (s *Service) checkRevision(req lessonplan.TransformInput, kind lessonplan.Kind, out lessonplan.Transformed) (revision, error) {
	out.Content = lessonplan.CleanFiller(req.Content, out.Content)
	if err := out.GuardRevision(req.Content, req.Section, req.Action); err != nil {
		return revision{}, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}
	if req.Section == lessonplan.SectionAll {
		var restored []string
		if out.Content, restored = lessonplan.RestoreEmptied(req.Content, out.Content); len(restored) > 0 {
			s.log.Warn("revisão da IA esqueceu seções; mantidas as originais",
				"action", string(req.Action), "sections", strings.Join(restored, ","))
		}
	}
	out.Content = lessonplan.MergeSection(req.Content, out.Content, req.Section)
	out.Content = lessonplan.KeepTeacherFields(req.Content, out.Content, req.Action)
	if req.Action == lessonplan.ActionRewrite && req.Section == lessonplan.SectionAll &&
		!lessonplan.RewriteChangedEnough(req.Content, out.Content) {
		return revision{}, lessonplan.AIInvalidOutput("a IA não reescreveu o plano: a maior parte do texto ficou igual", nil)
	}
	removed := s.checkBNCC(&out.Content)
	// O filtro não pode deixar sem BNCC um plano que tinha: melhor recusar a
	// ação do que gravar o plano sem habilidades.
	if len(removed) > 0 && len(req.Content.Skills) > 0 && len(out.Content.Skills) == 0 {
		return revision{}, lessonplan.AIInvalidOutput("a IA não devolveu nenhuma habilidade BNCC válida", nil)
	}
	duration := req.Info.DurationMinutes
	if kind == lessonplan.KindLesson {
		d, ok := lessonplan.RevisedDuration(req.Action, duration, req.Content.Stages, out.Content.Stages)
		if !ok {
			return revision{}, lessonplan.DurationNotChanged(req.Action, duration)
		}
		if d != duration {
			out.Summary = lessonplan.DurationSummary(req.Action, duration, d, out.Content.Stages)
		}
		duration = d
		lessonplan.FitStageDurations(out.Content.Stages, duration)
	}
	if err := out.Validate(); err != nil {
		return revision{}, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}
	return revision{content: out.Content, duration: duration, summary: strings.TrimSpace(out.Summary), removed: removed}, nil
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

// slidesModule recusa o handoff para slides sem o Gestão
// (SPEC-022 MD-23). Os outros destinos são do núcleo.
func slidesModule(ctx context.Context, handoffModule string) error {
	if handoffModule == "slides" && !school.ModuleEnabled(ctx, school.ModuleGestao) {
		return school.ErrModuleDisabled(school.ModuleGestao)
	}
	return nil
}
