package app

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/store"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// ManualPlanInput é o POST /ai/lesson-plans (FR-74).
type ManualPlanInput struct {
	ClassGroupID string
	SubjectID    string
	domain.ManualInput
}

// knownSkills são os códigos da série e disciplina, para a BR-49 do plano à mão.
func (s *Service) knownSkills(ctx context.Context, gradeID, subjectID string) (map[string]string, error) {
	all, err := s.Curriculum.ListBnccSkills(ctx, gradeID, subjectID)
	if err != nil {
		return nil, err
	}
	return prompts.Candidates(toSkills(all)), nil
}

// CreateManual grava um plano feito à mão (FR-74): sem IA, sem crédito e sem
// billing; o acesso à disciplina da turma vale como em toda ação.
func (s *Service) CreateManual(ctx context.Context, rc reqctx.RequestContext, in ManualPlanInput) (domain.Plan, error) {
	var f errs.Fields
	f.Check(in.ClassGroupID != "", "classGroupId", errs.ReasonRequired)
	f.Check(in.SubjectID != "", "subjectId", errs.ReasonRequired)
	if err := f.Err(); err != nil {
		return domain.Plan{}, err
	}
	if rc.ActiveSchoolID == "" || !domain.CanUseAI(rc.Role) {
		return domain.Plan{}, errs.NewForbidden(MsgNoAccess)
	}
	acc, err := s.School.ValidateClassSubjectAccess(ctx, rc.ActiveSchoolID, in.ClassGroupID, in.SubjectID, rc.UserID, string(rc.Role))
	if err != nil {
		return domain.Plan{}, err
	}
	m := in.ManualInput
	if m.Kind == "" {
		m.Kind = domain.KindLesson
	}
	if m.Title = strings.TrimSpace(m.Title); m.Title == "" {
		m.Title = domain.DefaultManualTitle
	}
	if m.Kind == domain.KindLesson && m.DurationMinutes == 0 {
		m.DurationMinutes = domain.DefaultDuration
	}
	if m.Kind == domain.KindAnnual {
		m.DurationMinutes = 0
	}
	known, err := s.knownSkills(ctx, acc.GradeLevelID, in.SubjectID)
	if err != nil {
		return domain.Plan{}, err
	}
	if err := domain.CheckManual(m.Kind, m.Title, m.DurationMinutes, m.Content, m.Annual, known); err != nil {
		return domain.Plan{}, err
	}
	now := s.Clock.Now()
	return s.Repo.InsertPlan(ctx, domain.Plan{ID: s.IDs.NewID(), SchoolID: rc.ActiveSchoolID,
		AcademicYearID: acc.AcademicYearID, ClassGroupID: in.ClassGroupID, GradeLevelID: acc.GradeLevelID,
		SubjectID: in.SubjectID, AuthorUserID: rc.UserID, Kind: m.Kind, Origin: domain.OriginManual, Title: m.Title,
		DurationMinutes: m.DurationMinutes, Content: m.Content, Annual: m.Annual, Version: 1, CreatedAt: now, UpdatedAt: now})
}

// PlanQuery é o GET /ai/lesson-plans (FR-75).
type PlanQuery struct {
	ClassGroupID string
	SubjectID    string
	Kind         domain.Kind
	Origin       domain.Origin
	Cursor       string
	Limit        int
}

// PlanItem é um plano da listagem, sem o conteúdo, com o nome do autor.
type PlanItem struct {
	domain.Plan
	AuthorName string
}

// PlanPage é uma página da listagem.
type PlanPage struct {
	Items      []PlanItem
	NextCursor string
}

// ListPlans lista do mais novo para o mais velho (FR-75): o professor vê os
// próprios; admin e coordenador, todos da escola.
func (s *Service) ListPlans(ctx context.Context, rc reqctx.RequestContext, q PlanQuery) (PlanPage, error) {
	var f errs.Fields
	f.Check(q.Limit >= 0 && q.Limit <= store.MaxPageSize, "limit", errs.ReasonOutOfRange)
	f.Check(q.Kind == "" || q.Kind.Valid(), "kind", errs.ReasonNotAllowed)
	f.Check(q.Origin == "" || q.Origin == domain.OriginManual || q.Origin == domain.OriginAI || q.Origin == domain.OriginAdaptation, "origin", errs.ReasonNotAllowed)
	if err := f.Err(); err != nil {
		return PlanPage{}, err
	}
	if rc.ActiveSchoolID == "" || !domain.CanUseAI(rc.Role) {
		return PlanPage{}, errs.NewForbidden(MsgNoAccess)
	}
	return s.listPlans(ctx, rc, store.PlanFilter{ClassGroupID: q.ClassGroupID, SubjectID: q.SubjectID, Kind: q.Kind,
		Origin: q.Origin, Cursor: q.Cursor, Limit: q.Limit})
}

func (s *Service) listPlans(ctx context.Context, rc reqctx.RequestContext, f store.PlanFilter) (PlanPage, error) {
	f.SchoolID = rc.ActiveSchoolID
	if !domain.SeesAllPlans(rc.Role) {
		f.AuthorUserID = rc.UserID
	}
	plans, next, err := s.Repo.ListPlans(ctx, f)
	if err != nil {
		return PlanPage{}, err
	}
	names, err := s.authorNames(ctx, plans)
	if err != nil {
		return PlanPage{}, err
	}
	items := make([]PlanItem, len(plans))
	for i, p := range plans {
		items[i] = PlanItem{Plan: p, AuthorName: names[p.AuthorUserID]}
	}
	return PlanPage{Items: items, NextCursor: next}, nil
}

// authorNames busca os nomes dos autores da página de uma vez (NF-13).
func (s *Service) authorNames(ctx context.Context, plans []domain.Plan) (map[string]string, error) {
	out := map[string]string{}
	if len(plans) == 0 {
		return out, nil
	}
	seen := map[string]bool{}
	var ids []string
	for _, p := range plans {
		if !seen[p.AuthorUserID] {
			seen[p.AuthorUserID] = true
			ids = append(ids, p.AuthorUserID)
		}
	}
	users, err := s.Identity.GetUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for id, u := range users {
		out[id] = u.Name
	}
	return out, nil
}

// Adaptations lista as adaptações de um plano que o usuário vê (FR-73).
func (s *Service) Adaptations(ctx context.Context, rc reqctx.RequestContext, planID string) (PlanPage, error) {
	if _, err := s.visiblePlan(ctx, rc, planID); err != nil {
		return PlanPage{}, err
	}
	return s.listPlans(ctx, rc, store.PlanFilter{SourcePlanID: planID, Origin: domain.OriginAdaptation, Limit: store.MaxPageSize})
}

// GetPlan devolve o plano completo; fora do que o usuário vê → 404 (FR-75).
func (s *Service) GetPlan(ctx context.Context, rc reqctx.RequestContext, id string) (domain.Plan, error) {
	return s.visiblePlan(ctx, rc, id)
}

// UpdatePlan é a edição manual do autor (FR-76): sem crédito, códigos BNCC da
// série e disciplina, versão conferida.
func (s *Service) UpdatePlan(ctx context.Context, rc reqctx.RequestContext, id string, e domain.Edit, expectedVersion int) (domain.Plan, error) {
	p, err := s.visiblePlan(ctx, rc, id)
	if err != nil {
		return domain.Plan{}, err
	}
	if err := domain.CheckAuthor(rc.Role, rc.UserID, p); err != nil {
		return domain.Plan{}, err
	}
	known, err := s.knownSkills(ctx, p.GradeLevelID, p.SubjectID)
	if err != nil {
		return domain.Plan{}, err
	}
	if err := p.Apply(e, expectedVersion, known, s.Clock.Now()); err != nil {
		return domain.Plan{}, err
	}
	if err := s.Repo.UpdatePlan(ctx, p, expectedVersion); err != nil {
		return domain.Plan{}, err
	}
	return p, nil
}

// DeletePlan apaga o plano (FR-76): o autor, ou o admin da escola em qualquer
// plano. O débito no ledger fica.
func (s *Service) DeletePlan(ctx context.Context, rc reqctx.RequestContext, id string) error {
	p, err := s.visiblePlan(ctx, rc, id)
	if err != nil {
		return err
	}
	if err := domain.CheckDelete(rc.Role, rc.UserID, p); err != nil {
		return err
	}
	return s.Repo.DeletePlan(ctx, rc.ActiveSchoolID, id)
}
