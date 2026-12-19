package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SchoolAuditFilter filtra o histórico de uma escola.
type SchoolAuditFilter struct {
	// ClassIDs restringe às alterações dessas turmas mais as da escola toda
	// (calendário). Nil: sem restrição de turma.
	ClassIDs []string
	// Actions restringe às ações; vazio: todas.
	Actions []string
	Since   time.Time
	Limit   int
}

// SchoolAuditLog guarda o histórico de alterações da escola (F0-06). Só
// inclusão.
type SchoolAuditLog interface {
	AppendSchoolAudit(ctx context.Context, e audit.Entry) error
	ListSchoolAudit(ctx context.Context, tenantID string, f SchoolAuditFilter) ([]audit.Entry, error)
}

// AuditRecorder registra uma alteração feita pelo ator. Não devolve erro: a
// alteração já foi gravada quando ele é chamado, e uma falha da auditoria vira
// log de erro em vez de dizer ao professor que a nota não salvou.
type AuditRecorder interface {
	Record(ctx context.Context, actor lessonplan.Actor, e audit.Entry)
}
