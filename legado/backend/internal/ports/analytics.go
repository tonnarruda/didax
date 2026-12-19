package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
)

// ScoreRow é um envio só com o que os indicadores usam (F1-08): sem
// respostas, anexos nem notas por questão, que são o grosso do documento.
type ScoreRow struct {
	ID           string
	AssessmentID string
	ClassID      string
	StudentID    string
	StudentName  string
	Status       correction.Status
	Score        *float64
}

// ScoreReader lê os envios das avaliações pedidas, numa consulta só.
type ScoreReader interface {
	ListScores(ctx context.Context, tenantID string, assessmentIDs []string) ([]ScoreRow, error)
}
