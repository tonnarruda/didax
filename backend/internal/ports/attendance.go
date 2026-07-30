package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
)

// AttendanceRepository persiste sessões de frequência.
type AttendanceRepository interface {
	UpsertAttendance(ctx context.Context, session *attendance.AttendanceSession) error
	ListAttendance(ctx context.Context, tenantID, classID string) ([]*attendance.AttendanceSession, error)
}
