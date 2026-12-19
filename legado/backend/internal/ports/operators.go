package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// OperatorRepository persiste as contas de operador Didax (SPEC-016).
type OperatorRepository interface {
	InsertOperator(ctx context.Context, o *operator.Operator) error
	UpdateOperator(ctx context.Context, o *operator.Operator) error
	FindOperatorByEmail(ctx context.Context, email string) (*operator.Operator, error)
	FindOperatorByID(ctx context.Context, id string) (*operator.Operator, error)
	// ListOperators devolve todos os operadores, por nome (§3.7 Administradores).
	ListOperators(ctx context.Context) ([]*operator.Operator, error)
}

// AuditFilter filtra a leitura do log de auditoria.
type AuditFilter struct {
	SchoolID   string
	OperatorID string
	Action     string
	Limit      int
}

// AuditLog é o registro só de inclusão das ações do operador (SPEC-016).
type AuditLog interface {
	AppendAudit(ctx context.Context, e operator.AuditEntry) error
	ListAudit(ctx context.Context, f AuditFilter) ([]operator.AuditEntry, error)
}
