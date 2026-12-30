package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/nextstep"
)

// NextStepSnoozeRepository guarda os passos adiados pelo professor (F03-5).
// Só o próprio professor lê e grava os dele.
type NextStepSnoozeRepository interface {
	// SaveSnooze grava ou renova o adiamento do passo na turma e disciplina.
	SaveSnooze(context.Context, nextstep.Snooze) error
	// DeleteSnooze retoma o passo. Não havia adiamento: não é erro.
	DeleteSnooze(ctx context.Context, tenantID, userID, classID, subject string, k nextstep.Kind) error
	// ListSnoozes devolve os que ainda valem, de todas as turmas.
	ListSnoozes(ctx context.Context, tenantID, userID string, now time.Time) ([]nextstep.Snooze, error)
}
