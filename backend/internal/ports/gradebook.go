package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/gradebook"
)

// GradebookRepository guarda fechamentos e as fotos do boletim (SPEC-017).
type GradebookRepository interface {
	// GetClosure devolve NotFound quando a disciplina da turma nunca fechou o
	// período (por disciplina desde a F1-02).
	GetClosure(ctx context.Context, tenantID, classID, subject, periodID string) (*gradebook.Closure, error)
	UpsertClosure(ctx context.Context, c *gradebook.Closure) error
	ListClosures(ctx context.Context, tenantID string, classIDs []string) ([]*gradebook.Closure, error)
	// InsertResults grava a foto de uma versão; versões antigas ficam como histórico.
	InsertResults(ctx context.Context, results []gradebook.StudentResult) error
	ListStudentResults(ctx context.Context, tenantID, studentID string) ([]gradebook.StudentResult, error)
}

// ClassSubjectRenamer leva a chamada, o fechamento e a foto do boletim de uma
// disciplina para o nome novo, quando a disciplina da turma é renomeada
// (F1-02): sem isso, o histórico ficaria preso ao nome antigo.
type ClassSubjectRenamer interface {
	RenameClassSubject(ctx context.Context, tenantID, classID, from, to string) error
}
