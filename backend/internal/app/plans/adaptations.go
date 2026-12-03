package plans

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Versões adaptadas (P3.3): adaptar para TEA, TDAH ou baixa alfabetização
// cria um plano novo, ligado ao original, em vez de sobrescrever o original.
// O professor dá as duas versões, uma para a turma e outra para quem precisa.

// CreateAdaptation devolve a versão adaptada do plano. Se o professor já tem
// essa adaptação do mesmo plano, devolve a que existe (created = false):
// gerar de novo gastaria IA e duplicaria a versão.
func (s *Service) CreateAdaptation(ctx context.Context, actor lessonplan.Actor, planID string, action lessonplan.AIAction) (*lessonplan.Plan, bool, error) {
	if !lessonplan.IsAdaptation(action) {
		return nil, false, lessonplan.Invalid("adaptação desconhecida",
			lessonplan.FieldError{Field: "action", Reason: "invalid"})
	}
	if !access.Allows(actor, access.Plan, access.Manage) {
		return nil, false, lessonplan.Forbidden("apenas professores criam versões adaptadas")
	}
	src, err := s.load(ctx, actor, planID, lessonplan.CapView)
	if err != nil {
		return nil, false, err
	}
	if src.Kind.OrLesson() != lessonplan.KindLesson || src.Adaptation != nil {
		return nil, false, lessonplan.Invalid("só um plano de aula original pode ser adaptado",
			lessonplan.FieldError{Field: "plan", Reason: "not_adaptable"})
	}
	existing, err := s.ExistingAdaptation(ctx, actor, src.ID, action)
	if err != nil {
		return nil, false, err
	}
	if existing != nil {
		return existing, false, nil
	}

	req := lessonplan.TransformInput{
		Action: action, Section: lessonplan.SectionAll,
		Info: src.Info.Clone(), Content: src.Content.Clone(),
	}
	if err := req.Validate(); err != nil {
		return nil, false, err
	}
	out, err := s.ai.Transform(ctx, req)
	if err != nil {
		return nil, false, wrapAIError(err)
	}
	removed := s.checkBNCC(&out.Content)
	lessonplan.FitStageDurations(out.Content.Stages, src.Info.DurationMinutes)
	if err := out.Validate(); err != nil {
		return nil, false, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}

	info := src.Info.Clone()
	info.Title = src.Info.Title + " (" + lessonplan.AdaptationLabel(action) + ")"
	p, err := lessonplan.NewPlan(s.ids.NewUUID(), actor, lessonplan.OriginAI, info, out.Content, s.clock.Now())
	if err != nil {
		return nil, false, lessonplan.AIInvalidOutput(aiValidationMessage(err), err)
	}
	p.Adaptation = &lessonplan.AdaptationRef{SourcePlanID: src.ID, Action: action}
	p.SearchTerms = lessonplan.SearchTerms(p.Info, p.Content, "")
	if err := s.persistNew(ctx, p, lessonplan.ReasonAdapted, actor); err != nil {
		return nil, false, err
	}
	p.BNCCRemoved = removed
	s.track(ctx, ports.EventCreated, actor, p, map[string]any{"origin": string(p.Origin), "adaptation": string(action)})
	return p, true, nil
}

// Adaptations lista as versões adaptadas do plano que o ator pode ver.
// ExistingAdaptation devolve a versão adaptada que o ator já tem para a ação
// no plano, ou nil. A rota HTTP usa antes de cobrar: devolver a versão
// existente não chama a IA e não pode custar créditos.
func (s *Service) ExistingAdaptation(ctx context.Context, actor lessonplan.Actor, planID string, action lessonplan.AIAction) (*lessonplan.Plan, error) {
	existing, err := s.Adaptations(ctx, actor, planID)
	if err != nil {
		return nil, err
	}
	for _, p := range existing {
		if p.Adaptation.Action == action && p.OwnerID == actor.UserID {
			return p, nil
		}
	}
	return nil, nil
}

func (s *Service) Adaptations(ctx context.Context, actor lessonplan.Actor, planID string) ([]*lessonplan.Plan, error) {
	src, err := s.load(ctx, actor, planID, lessonplan.CapView)
	if err != nil {
		return nil, err
	}
	page, err := s.List(ctx, actor, lessonplan.Query{Limit: lessonplan.MaxLimit}.Normalize())
	if err != nil {
		return nil, err
	}
	out := []*lessonplan.Plan{}
	for _, p := range page.Items {
		if p.Adaptation != nil && p.Adaptation.SourcePlanID == src.ID {
			out = append(out, p)
		}
	}
	return out, nil
}
