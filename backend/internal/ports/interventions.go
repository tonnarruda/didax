package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
)

// InterventionFilter recorta a lista. ClassIDs nil é a escola inteira; vazio
// (não nil) é nenhuma turma.
type InterventionFilter struct {
	ClassIDs []string
	Status   intervention.Status
}

// InterventionRepository guarda as intervenções pedagógicas (F2-08).
type InterventionRepository interface {
	InsertIntervention(context.Context, *intervention.Intervention) error
	UpdateIntervention(context.Context, *intervention.Intervention) error
	FindInterventionByID(ctx context.Context, tenantID, id string) (*intervention.Intervention, error)
	// ListInterventions devolve da mais nova para a mais antiga.
	ListInterventions(ctx context.Context, tenantID string, f InterventionFilter) ([]*intervention.Intervention, error)
}
