package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
)

// AssessmentFilter contém os filtros de avaliações.
type AssessmentFilter struct {
	Text    string
	Subject string
	Grade   string
	Status  assessment.Status
	// ClassID lista só as avaliações vinculadas à turma (F1-05).
	ClassID string
}

// AssessmentRepository persiste avaliações.
type AssessmentRepository interface {
	InsertAssessment(ctx context.Context, value *assessment.Assessment) error
	UpdateAssessment(ctx context.Context, value *assessment.Assessment) error
	FindAssessmentByID(ctx context.Context, tenantID, id string) (*assessment.Assessment, error)
	FindAssessmentByIdempotencyKey(ctx context.Context, tenantID, ownerID, key string) (*assessment.Assessment, error)
	ListAssessments(ctx context.Context, tenantID, ownerID string, filter AssessmentFilter) ([]*assessment.Assessment, error)
	DeleteAssessment(ctx context.Context, tenantID, id string) error
}
