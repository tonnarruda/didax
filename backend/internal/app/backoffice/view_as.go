package backoffice

import (
	"context"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// ViewAs abre o app como a pessoa escolhida (admin.didaxedu.app). Qualquer
// operador ativo pode (decisão do Ton, 2026-12-24). A entrada é auditada antes
// de a sessão sair daqui.
func (s *Service) ViewAs(ctx context.Context, userID string) (*appidentity.Session, error) {
	sess, err := s.identity.SessionAs(ctx, OperatorFrom(ctx).ID, userID)
	if err != nil {
		return nil, err
	}
	u := sess.User
	if err := s.record(ctx, operator.ActionViewAs, u.TenantID, u.ID, u.Name+" ("+string(u.Role)+")"); err != nil {
		return nil, err
	}
	return sess, nil
}

// ActiveOperator lê o operador por trás de uma sessão ViewAs: desativar a conta
// dele corta o acesso ao app na hora, como no backoffice (BO-03).
func (s *Service) ActiveOperator(ctx context.Context, id string) (OperatorRef, error) {
	if s.operators == nil {
		return OperatorRef{}, errOperatorUnauthorized()
	}
	o, err := s.operators.FindOperatorByID(ctx, id)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return OperatorRef{}, errOperatorUnauthorized()
	}
	if err != nil {
		return OperatorRef{}, lessonplan.Internal("não foi possível verificar o operador", err)
	}
	if !o.Active() {
		return OperatorRef{}, errOperatorUnauthorized()
	}
	return OperatorRef{ID: o.ID, Email: o.Email, Name: o.Name, Role: o.EffectiveRole()}, nil
}

// RecordActionAs audita uma alteração feita pelo operador como outra pessoa.
// Os registros da escola ficam no nome dela; é aqui que se sabe quem foi.
func (s *Service) RecordActionAs(ctx context.Context, actor lessonplan.Actor, route string) error {
	return s.record(ctx, operator.ActionActAs, actor.TenantID, actor.UserID, route+" como "+actor.Name+" ("+string(actor.Role)+")")
}
