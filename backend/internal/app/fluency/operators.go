package fluency

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// UserLister lista os usuários da escola.
type UserLister interface {
	ListUsersByTenant(ctx context.Context, tenantID string) ([]*identity.User, error)
}

type operatorAccess struct{ users UserLister }

// OperatorsFrom adapta o diretório de usuários ao aviso de operação.
func OperatorsFrom(users UserLister) OperatorDirectory {
	return operatorAccess{users: users}
}

func (o operatorAccess) SchoolOperators(ctx context.Context, tenantID string) ([]string, error) {
	list, err := o.users.ListUsersByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, u := range list {
		if u == nil {
			continue
		}
		if u.Role == lessonplan.RoleAdmin || u.Role == lessonplan.RoleDirector {
			ids = append(ids, u.ID)
		}
	}
	return ids, nil
}
