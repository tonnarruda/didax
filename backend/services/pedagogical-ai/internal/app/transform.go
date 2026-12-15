package app

import (
	"context"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// TransformInput é o POST /ai/lesson-plans/{id}/ai/{action} (FR-71).
type TransformInput struct {
	PlanID          string
	Action          domain.AIAction
	Section         domain.Section
	Instruction     string
	ExpectedVersion int
}

// TransformResult é a resposta de uma ação de IA sobre o plano.
type TransformResult struct {
	PlanResult
	Summary string
}

// visiblePlan lê o plano da escola ativa; fora do que o usuário vê → 404 (FR-75).
func (s *Service) visiblePlan(ctx context.Context, rc reqctx.RequestContext, id string) (domain.Plan, error) {
	if rc.ActiveSchoolID == "" || !domain.CanUseAI(rc.Role) {
		return domain.Plan{}, errs.NewForbidden(MsgNoAccess)
	}
	p, err := s.Repo.PlanByID(ctx, rc.ActiveSchoolID, id)
	if err != nil {
		return domain.Plan{}, err
	}
	if !domain.CanSee(rc.Role, rc.UserID, p) {
		return domain.Plan{}, errs.NewNotFound(domain.MsgPlanNotFound)
	}
	return p, nil
}

// chargeOnPlan prepara a cobrança de uma ação sobre um plano: limite de uso,
// acesso atual à disciplina, assinatura, catálogo da série e IA ligada.
func (s *Service) chargeOnPlan(ctx context.Context, rc reqctx.RequestContext, p domain.Plan) (target, error) {
	if err := s.Limits.Allow(rc.UserID, rc.ActiveSchoolID, s.Clock.Now()); err != nil {
		return target{}, err
	}
	acc, err := s.School.ValidateClassSubjectAccess(ctx, rc.ActiveSchoolID, p.ClassGroupID, p.SubjectID, rc.UserID, string(rc.Role))
	if err != nil {
		return target{}, err
	}
	if err := s.canConsume(ctx, rc.ActiveSchoolID); err != nil {
		return target{}, err
	}
	t, err := s.loadTarget(ctx, rc, acc, p.SubjectID)
	if err != nil {
		return target{}, err
	}
	if _, err := s.generator(); err != nil {
		return target{}, err
	}
	return t, nil
}

// revise chama o modelo até MaxTransformAttempts vezes enquanto a saída for
// recusada pelas guardas (BR-52, BR-53). Indisponibilidade não tenta de novo
// (o SDK já tentou). Toda chamada vai para ai_calls.
func (s *Service) revise(ctx context.Context, t target, req domain.TransformRequest, title string, r domain.Reservation) (domain.Revision, error) {
	actx, cancel := s.actionCtx(ctx)
	defer cancel()
	msg := prompts.TransformMessage(req, t.ctx, title)
	var last error
	for attempt := 0; attempt < domain.MaxTransformAttempts; attempt++ {
		out, call, err := s.Generator.Transform(actx, msg, req.Kind)
		s.recordCall(ctx, t.rc, r.OperationID, r.Action, call)
		if err == nil {
			var rev domain.Revision
			if rev, err = domain.CheckRevision(req, out, t.candidates()); err == nil {
				return rev, nil
			}
		}
		if !errs.Is(err, errs.BadGateway) {
			return domain.Revision{}, err
		}
		last = err
		s.logger().WarnContext(ctx, "resposta da IA recusada", "operation_id", r.OperationID, "attempt", attempt+1, "err", err)
	}
	return domain.Revision{}, last
}

// Transform aplica uma ação de IA ao plano (FR-71, FR-72): só o autor, versão
// conferida antes de cobrar, um débito para todas as tentativas.
func (s *Service) Transform(ctx context.Context, rc reqctx.RequestContext, in TransformInput) (TransformResult, error) {
	p, err := s.visiblePlan(ctx, rc, in.PlanID)
	if err != nil {
		return TransformResult{}, err
	}
	if err := domain.CheckAuthor(rc.Role, rc.UserID, p); err != nil {
		return TransformResult{}, err
	}
	if in.ExpectedVersion != p.Version {
		return TransformResult{}, errs.NewConflict(domain.MsgVersionConflict)
	}
	req, err := domain.NewTransformRequest(p, in.Action, in.Section, in.Instruction)
	if err != nil {
		return TransformResult{}, err
	}
	t, err := s.chargeOnPlan(ctx, rc, p)
	if err != nil {
		return TransformResult{}, err
	}
	r, err := s.reserve(ctx, rc, domain.ActionTransform, "")
	if err != nil {
		return TransformResult{}, err
	}
	rev, err := s.revise(ctx, t, req, p.Title, r)
	if err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		return TransformResult{}, err
	}
	next := p
	next.Content, next.Annual, next.DurationMinutes, next.BnccRemoved = rev.Content, rev.Annual, rev.DurationMinutes, rev.BnccRemoved
	next.Version, next.UpdatedAt = p.Version+1, s.Clock.Now()
	if err := s.Repo.UpdatePlan(context.WithoutCancel(ctx), next, p.Version); err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		return TransformResult{}, err
	}
	return TransformResult{
		PlanResult: PlanResult{Plan: next, CreditsUsed: r.Total(), Available: s.settle(ctx, rc, r, p.ID), BnccRemoved: rev.BnccRemoved},
		Summary:    rev.Summary,
	}, nil
}

// Adapt cria a adaptação de um plano de aula original (FR-73): uma por autor,
// ação e plano de origem; a que já existe volta sem cobrar.
func (s *Service) Adapt(ctx context.Context, rc reqctx.RequestContext, planID string, action domain.AIAction) (TransformResult, error) {
	src, err := s.visiblePlan(ctx, rc, planID)
	if err != nil {
		return TransformResult{}, err
	}
	if err := domain.CheckAdaptable(src, action); err != nil {
		return TransformResult{}, err
	}
	if res, ok, err := s.existingAdaptation(ctx, rc, src.ID, action); ok || err != nil {
		return res, err
	}
	req, err := domain.NewTransformRequest(src, action, domain.SectionAll, "")
	if err != nil {
		return TransformResult{}, err
	}
	t, err := s.chargeOnPlan(ctx, rc, src)
	if err != nil {
		return TransformResult{}, err
	}
	r, err := s.reserve(ctx, rc, domain.ActionAdapt, opPrefix(rc, "adapt:"+src.ID+":"+string(action)))
	if err != nil {
		return TransformResult{}, err
	}
	rev, err := s.revise(ctx, t, req, src.Title, r)
	if err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		return TransformResult{}, err
	}
	now := s.Clock.Now()
	p := domain.Plan{ID: s.IDs.NewID(), SchoolID: src.SchoolID, AcademicYearID: t.access.AcademicYearID,
		ClassGroupID: src.ClassGroupID, GradeLevelID: t.access.GradeLevelID, SubjectID: src.SubjectID,
		AuthorUserID: rc.UserID, Kind: src.Kind, Origin: domain.OriginAdaptation, SourcePlanID: src.ID,
		Adaptation: string(action), Title: src.Title + " (" + domain.AdaptationLabel(action) + ")",
		DurationMinutes: rev.DurationMinutes, Wizard: src.Wizard, Content: rev.Content, BnccRemoved: rev.BnccRemoved,
		OperationID: r.OperationID, Version: 1, CreatedAt: now, UpdatedAt: now}
	saved, err := s.Repo.InsertPlan(context.WithoutCancel(ctx), p)
	if err != nil {
		s.release(ctx, rc.ActiveSchoolID, r.OperationID)
		if res, ok, rerr := s.existingAdaptation(ctx, rc, src.ID, action); ok && rerr == nil {
			return res, nil
		}
		return TransformResult{}, err
	}
	return TransformResult{
		PlanResult: PlanResult{Plan: saved, CreditsUsed: r.Total(), Available: s.settle(ctx, rc, r, saved.ID), BnccRemoved: rev.BnccRemoved},
		Summary:    rev.Summary,
	}, nil
}

func (s *Service) existingAdaptation(ctx context.Context, rc reqctx.RequestContext, sourceID string, action domain.AIAction) (TransformResult, bool, error) {
	p, err := s.Repo.AdaptationOf(ctx, rc.ActiveSchoolID, sourceID, string(action), rc.UserID)
	if errs.Is(err, errs.NotFound) {
		return TransformResult{}, false, nil
	}
	if err != nil {
		return TransformResult{}, false, err
	}
	return TransformResult{PlanResult: PlanResult{Plan: p, BnccRemoved: p.BnccRemoved,
		Available: s.available(ctx, rc.ActiveSchoolID), Replayed: true}}, true, nil
}
