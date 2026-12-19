package backoffice

import (
	"context"
	"fmt"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// Administradores do backoffice (DIDAX-BACKOFFICE-001 §3.7). Só Super Admin
// chega aqui: a rota exige PermAdmin. Um usuário comum de escola nunca cria
// administrador: operador não é usuário do app e esta rota só aceita token de
// operador (§3.3).

// ListOperators lista os administradores, sem o hash da senha.
func (s *Service) ListOperators(ctx context.Context) ([]*operator.Operator, error) {
	if s.operators == nil {
		return nil, lessonplan.Internal("backoffice não configurado", nil)
	}
	list, err := s.operators.ListOperators(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range list {
		o.PasswordHash = ""
		o.Role = o.EffectiveRole()
	}
	return list, nil
}

// AddOperator cria um administrador pela tela e audita. A senha temporária
// volta uma única vez e não entra na auditoria.
func (s *Service) AddOperator(ctx context.Context, email, name string, role operator.Role) (*operator.Operator, string, error) {
	o, password, err := s.CreateOperatorWithRole(ctx, email, name, role)
	if err != nil {
		return nil, "", err
	}
	return o, password, s.record(ctx, operator.ActionOperatorCreate, "", o.Email, "perfil="+string(role))
}

// SetOperatorRole troca o perfil. Não deixa o sistema sem Super Admin ativo.
func (s *Service) SetOperatorRole(ctx context.Context, id string, role operator.Role) (*operator.Operator, error) {
	if !role.Valid() {
		return nil, lessonplan.Invalid("perfil de operador inválido", lessonplan.FieldError{Field: "role", Reason: "invalid"})
	}
	o, err := s.operators.FindOperatorByID(ctx, id)
	if err != nil {
		return nil, err
	}
	before := o.EffectiveRole()
	if before == role {
		o.PasswordHash = ""
		o.Role = role
		return o, nil
	}
	if before == operator.RoleSuperAdmin && o.Active() {
		if err := s.keepOneSuperAdmin(ctx, o.ID); err != nil {
			return nil, err
		}
	}
	o.Role = role
	if err := s.operators.UpdateOperator(ctx, o); err != nil {
		return nil, err
	}
	o.PasswordHash = ""
	return o, s.record(ctx, operator.ActionOperatorRole, "", o.Email, fmt.Sprintf("perfil: %s → %s", before, role))
}

// SetOperatorRoleByEmail é SetOperatorRole pelo e-mail (CLI). Grava o perfil
// mesmo quando ele já vale por padrão, para deixá-lo explícito no cadastro.
func (s *Service) SetOperatorRoleByEmail(ctx context.Context, email string, role operator.Role) (*operator.Operator, error) {
	o, err := s.operators.FindOperatorByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if o.Role == "" && role == operator.RoleSuperAdmin {
		o.Role = role
		if err := s.operators.UpdateOperator(ctx, o); err != nil {
			return nil, err
		}
		o.PasswordHash = ""
		return o, s.record(ctx, operator.ActionOperatorRole, "", o.Email, "perfil: (padrão) → super_admin")
	}
	return s.SetOperatorRole(ctx, o.ID, role)
}

// SetOperatorStatusByID desativa ou reativa um administrador pela tela. Ninguém
// desativa a própria conta, e o último Super Admin ativo não sai.
func (s *Service) SetOperatorStatusByID(ctx context.Context, id string, status operator.Status) (*operator.Operator, error) {
	o, err := s.operators.FindOperatorByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if status == operator.StatusDisabled {
		if OperatorFrom(ctx).ID == o.ID {
			return nil, lessonplan.Conflict("você não pode desativar a própria conta")
		}
		if o.EffectiveRole() == operator.RoleSuperAdmin && o.Active() {
			if err := s.keepOneSuperAdmin(ctx, o.ID); err != nil {
				return nil, err
			}
		}
	}
	if o.Status == status {
		o.PasswordHash = ""
		o.Role = o.EffectiveRole()
		return o, nil
	}
	o.Status = status
	if err := o.Validate(); err != nil {
		return nil, err
	}
	if err := s.operators.UpdateOperator(ctx, o); err != nil {
		return nil, err
	}
	action := operator.ActionOperatorEnable
	if status == operator.StatusDisabled {
		action = operator.ActionOperatorDisable
		// Desativar corta o acesso na hora: verifyOperator confere o cadastro
		// a cada requisição.
	}
	o.PasswordHash = ""
	o.Role = o.EffectiveRole()
	return o, s.record(ctx, action, "", o.Email, "")
}

// RecordDenied audita uma tentativa de acesso sem permissão (§6, §9 fluxo 9).
func (s *Service) RecordDenied(ctx context.Context, route string) {
	_ = s.recordResult(ctx, operator.ActionAccessDenied, "", route, "perfil="+string(OperatorFrom(ctx).Role), operator.ResultDenied)
}

func (s *Service) keepOneSuperAdmin(ctx context.Context, leaving string) error {
	list, err := s.operators.ListOperators(ctx)
	if err != nil {
		return err
	}
	for _, x := range list {
		if x.ID != leaving && x.Active() && x.EffectiveRole() == operator.RoleSuperAdmin {
			return nil
		}
	}
	return lessonplan.Conflict("é preciso manter ao menos um Super Admin ativo")
}
