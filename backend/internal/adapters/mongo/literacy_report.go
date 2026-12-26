package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// ListReadingResults lista as leituras aprovadas do período. Deixa no banco o
// que pesa e o relatório não usa (palavras, transcrição, versões, ajustes).
func (r *Repo) ListReadingResults(ctx context.Context, tenantID string, classIDs []string, from, to time.Time) ([]*literacy.ReadingAttempt, error) {
	if len(classIDs) == 0 {
		return []*literacy.ReadingAttempt{}, nil
	}
	cur, err := r.lit.rattempts.Find(ctx, bson.M{"tenant_id": tenantID, "processing_status": string(literacy.ReadingPublished),
		"submitted_at": bson.M{"$gte": from, "$lt": to}, "class_id": bson.M{"$in": classIDs}},
		options.Find().SetProjection(bson.M{"parts.words": 0, "parts.reviewed_words": 0, "parts.analysis.transcript": 0, "versions": 0, "adjustments": 0, "sample_checks": 0}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar leituras do relatório", err)
	}
	var docs []readingAttemptDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler leituras do relatório", err)
	}
	out := make([]*literacy.ReadingAttempt, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromReadingAttemptDoc(d))
	}
	return out, nil
}

// FindReadingActivities acha várias avaliações pelo id.
func (r *Repo) FindReadingActivities(ctx context.Context, tenantID string, ids []string) ([]*literacy.ReadingActivity, error) {
	if len(ids) == 0 {
		return []*literacy.ReadingActivity{}, nil
	}
	cur, err := r.lit.ractivities.Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "tenant_id": tenantID})
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar avaliações de leitura", err)
	}
	var docs []readingActivityDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler avaliações de leitura", err)
	}
	out := make([]*literacy.ReadingActivity, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromReadingActivityDoc(d))
	}
	return out, nil
}
