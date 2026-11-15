package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
)

// GradebookRepository guarda fechamentos e as fotos do boletim (SPEC-017).
type GradebookRepository interface {
	// GetClosure devolve NotFound quando a turma nunca fechou o período.
	GetClosure(ctx context.Context, tenantID, classID, periodID string) (*gradebook.Closure, error)
	UpsertClosure(ctx context.Context, c *gradebook.Closure) error
	ListClosures(ctx context.Context, tenantID string, classIDs []string) ([]*gradebook.Closure, error)
	// InsertResults grava a foto de uma versão; versões antigas ficam como histórico.
	InsertResults(ctx context.Context, results []gradebook.StudentResult) error
	ListStudentResults(ctx context.Context, tenantID, studentID string) ([]gradebook.StudentResult, error)
}
