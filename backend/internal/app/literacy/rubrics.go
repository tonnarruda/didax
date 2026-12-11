package literacy

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// RubricInput é o que o professor ou a administração editam numa rubrica.
type RubricInput struct {
	Name     string
	Stage    lit.Stage
	Grades   []lit.Grade
	Genres   []lit.Genre
	Criteria []lit.Criterion
}

func (in RubricInput) apply(r *lit.Rubric) {
	r.Name, r.Stage, r.Grades, r.Genres, r.Criteria = in.Name, in.Stage, in.Grades, in.Genres, in.Criteria
}

// ListRubrics lista as rubricas ativas (DIDAX + escola) com filtros.
func (s *Service) ListRubrics(ctx context.Context, actor lessonplan.Actor, f ports.RubricFilter) ([]*lit.Rubric, error) {
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.rubrics.ListActiveRubrics(ctx, actor.TenantID, f)
}

// GetRubric devolve uma versão (inclusive aposentada: avaliação antiga a lê).
func (s *Service) GetRubric(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Rubric, error) {
	if err := canView(actor); err != nil {
		return nil, err
	}
	return s.rubrics.FindRubric(ctx, actor.TenantID, id)
}

// CreateRubric cria uma rubrica da escola, versão 1.
func (s *Service) CreateRubric(ctx context.Context, actor lessonplan.Actor, in RubricInput) (*lit.Rubric, error) {
	if err := canManage(actor); err != nil {
		return nil, err
	}
	rid := s.ids.NewID("rub")
	r := &lit.Rubric{ID: rid + "_v1", RubricID: rid, Version: 1, TenantID: actor.TenantID, Status: lit.RubricActive,
		CreatedBy: actor.UserID, CreatedAt: s.clock.Now()}
	in.apply(r)
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.rubrics.InsertRubric(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

// canEdit: rubrica DIDAX não se edita (duplica-se); professor edita só as
// que criou; a administração, qualquer uma da escola.
func canEdit(actor lessonplan.Actor, r *lit.Rubric) error {
	if r.Global() {
		return lessonplan.Forbidden("rubrica DIDAX não se edita: duplique para a escola e edite a cópia")
	}
	if actor.Role == lessonplan.RoleAdmin {
		return nil
	}
	if actor.Role == lessonplan.RoleProfessor && r.CreatedBy == actor.UserID {
		return nil
	}
	return lessonplan.Forbidden("só quem criou a rubrica ou a administração pode editá-la")
}

// NewRubricVersion grava a edição como versão n+1 e aposenta a atual (RB-03):
// atividade publicada e avaliação feita continuam na versão antiga.
func (s *Service) NewRubricVersion(ctx context.Context, actor lessonplan.Actor, id string, in RubricInput) (*lit.Rubric, error) {
	if err := canManage(actor); err != nil {
		return nil, err
	}
	cur, err := s.rubrics.FindRubric(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if err := canEdit(actor, cur); err != nil {
		return nil, err
	}
	if cur.Status != lit.RubricActive {
		return nil, lessonplan.Conflict("esta versão já foi substituída: edite a versão ativa")
	}
	edited := *cur
	in.apply(&edited)
	edited.Provisional = false
	next := cur.NextVersion(cur.RubricID+"_v"+itoa(cur.Version+1), edited, actor.UserID, s.clock.Now())
	if err := next.Validate(); err != nil {
		return nil, err
	}
	if err := s.rubrics.InsertRubric(ctx, next); err != nil {
		return nil, err
	}
	if err := s.rubrics.RetireRubric(ctx, actor.TenantID, cur.ID); err != nil {
		return nil, err
	}
	return next, nil
}

// DuplicateRubric copia uma rubrica (DIDAX ou da escola) como rubrica nova da
// escola, versão 1, para ser editada (RB-05).
func (s *Service) DuplicateRubric(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Rubric, error) {
	if err := canManage(actor); err != nil {
		return nil, err
	}
	src, err := s.rubrics.FindRubric(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	rid := s.ids.NewID("rub")
	cp := *src
	cp.ID, cp.RubricID, cp.Version, cp.TenantID = rid+"_v1", rid, 1, actor.TenantID
	cp.Name = src.Name + " (cópia)"
	cp.Status, cp.CopiedFrom, cp.CreatedBy, cp.CreatedAt = lit.RubricActive, src.ID, actor.UserID, s.clock.Now()
	if err := s.rubrics.InsertRubric(ctx, &cp); err != nil {
		return nil, err
	}
	return &cp, nil
}

// ResolveRubric acha a versão exata usada por uma atividade ou avaliação.
func (s *Service) ResolveRubric(ctx context.Context, tenantID, rubricID string, version int) (*lit.Rubric, error) {
	return s.rubrics.FindRubricVersion(ctx, tenantID, rubricID, version)
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
