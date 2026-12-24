package backoffice

import (
	"context"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// ViewAs abre o app da escola com o papel escolhido (admin.didaxedu.app), sem
// ser nenhuma pessoa dela. Qualquer operador ativo pode (decisão do Ton, 2026-12-24). A entrada é auditada antes
// de a sessão sair daqui.
func (s *Service) ViewAs(ctx context.Context, schoolID string, role lessonplan.Role) (*appidentity.Session, error) {
	op := OperatorFrom(ctx)
	sess, err := s.identity.SessionAs(ctx, op.ID, op.Name, schoolID, role)
	if err != nil {
		return nil, err
	}
	u := sess.User
	if err := s.record(ctx, operator.ActionViewAs, u.TenantID, u.ID, "papel: "+string(u.Role)); err != nil {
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

// RecordActionAs audita uma alteração feita pelo operador com um papel da escola.
func (s *Service) RecordActionAs(ctx context.Context, actor lessonplan.Actor, route string) error {
	return s.record(ctx, operator.ActionActAs, actor.TenantID, actor.UserID, route+" (papel: "+string(actor.Role)+")")
}
