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
	// IDs lê só estas, numa consulta só (nil não filtra).
	IDs []string
	// ForAnalytics pede só o que os indicadores e o diagnóstico usam: as
	// publicadas e arquivadas, sem enunciado, alternativas, gabarito,
	// rubrica, trilha de IA e recuperação (os pontos das questões ficam).
	// A lista volta mais leve, não serve para mostrar ou editar avaliação.
	// Repositório que ignorar o campo devolve a lista completa, o que também
	// está certo: os indicadores filtram o status de novo.
	ForAnalytics bool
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
