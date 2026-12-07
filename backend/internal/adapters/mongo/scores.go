package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// bulkReadBatch é o lote das leituras grandes dos indicadores (correções e
// avaliações da escola inteira). Cada lote é uma ida ao banco, ~180 ms com o
// Atlas longe da API: com lote de 2.000, 8 MB de correções viravam 6 idas em
// sequência. O servidor corta o lote em 16 MB de qualquer jeito, então um
// número alto só quer dizer "o quanto couber". Sem batchSize, o primeiro
// lote do find seria de 101 documentos.
const bulkReadBatch = 100_000

// ListScores lê os envios das avaliações, só com os campos dos indicadores
// (F1-08). Usa o índice tenant_id+assessment_id.
func (r *Repo) ListScores(ctx context.Context, tenantID string, assessmentIDs []string) ([]ports.ScoreRow, error) {
	if len(assessmentIDs) == 0 {
		return []ports.ScoreRow{}, nil
	}
	cur, err := r.submissions.Find(ctx,
		bson.M{"tenant_id": tenantID, "assessment_id": bson.M{"$in": assessmentIDs}},
		options.Find().SetProjection(bson.M{"_id": 1, "assessment_id": 1, "class_id": 1, "student_id": 1, "student_name": 1, "status": 1, "score": 1}).
			SetBatchSize(bulkReadBatch))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := []ports.ScoreRow{}
	for cur.Next(ctx) {
		var d struct {
			ID           string            `bson:"_id"`
			AssessmentID string            `bson:"assessment_id"`
			ClassID      string            `bson:"class_id"`
			StudentID    string            `bson:"student_id"`
			StudentName  string            `bson:"student_name"`
			Status       correction.Status `bson:"status"`
			Score        *float64          `bson:"score"`
		}
		if err := cur.Decode(&d); err != nil {
			return nil, err
		}
		out = append(out, ports.ScoreRow{ID: d.ID, AssessmentID: d.AssessmentID, ClassID: d.ClassID, StudentID: d.StudentID,
			StudentName: d.StudentName, Status: d.Status, Score: d.Score})
	}
	return out, cur.Err()
}
