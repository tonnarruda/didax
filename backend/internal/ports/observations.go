package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/observation"
)

// ObservationRepository guarda as observações pedagógicas (F2-05).
type ObservationRepository interface {
	InsertObservation(context.Context, *observation.Observation) error
	UpdateObservation(context.Context, *observation.Observation) error
	DeleteObservation(ctx context.Context, tenantID, id string) error
	FindObservationByID(ctx context.Context, tenantID, id string) (*observation.Observation, error)
	// ListObservations devolve as observações do aluno na turma, da mais
	// nova para a mais antiga.
	ListObservations(ctx context.Context, tenantID, classID, studentID string) ([]*observation.Observation, error)
}
