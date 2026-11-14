package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
)

// AttendanceRepository persiste sessões de frequência.
type AttendanceRepository interface {
	UpsertAttendance(ctx context.Context, session *attendance.AttendanceSession) error
	ListAttendance(ctx context.Context, tenantID, classID string) ([]*attendance.AttendanceSession, error)
	// RelinkAttendanceStudent troca oldID por newID nas marcações da turma
	// sem regravar a sessão inteira, para não sobrescrever uma chamada salva
	// ao mesmo tempo. Se a sessão já tem newID, a marcação de oldID sai.
	// Idempotente: sem oldID, não faz nada.
	RelinkAttendanceStudent(ctx context.Context, tenantID, classID, oldID, newID string, now time.Time) error
}
