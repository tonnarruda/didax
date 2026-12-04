package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AIContentSince devolve as avaliações e os materiais gerados pela IA a
// partir de since, de todas as escolas, com os envios de cada avaliação
// (F2-10). Só leitura, para o painel do backoffice.
func (r *Repo) AIContentSince(ctx context.Context, since time.Time) ([]ports.AIContent, error) {
	ctx = CrossTenant(ctx, "painel do backoffice: qualidade da IA de todas as escolas")
	q := bson.M{"origin": "ai", "created_at": bson.M{"$gte": since}}
	out := []ports.AIContent{}
	cur, err := r.assessments.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	var asms []assessmentDoc
	if err := cur.All(ctx, &asms); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(asms))
	for _, d := range asms {
		ids = append(ids, d.ID)
	}
	subs := map[string]int{}
	if len(ids) > 0 {
		agg, err := r.submissions.Aggregate(ctx, bson.A{
			bson.M{"$match": bson.M{"assessment_id": bson.M{"$in": ids}}},
			bson.M{"$group": bson.M{"_id": "$assessment_id", "n": bson.M{"$sum": 1}}},
		})
		if err != nil {
			return nil, err
		}
		var rows []struct {
			ID string `bson:"_id"`
			N  int    `bson:"n"`
		}
		if err := agg.All(ctx, &rows); err != nil {
			return nil, err
		}
		for _, row := range rows {
			subs[row.ID] = row.N
		}
	}
	for _, d := range asms {
		a := fromAssessmentDoc(d)
		out = append(out, ports.AIContent{TenantID: a.TenantID, ID: a.ID, Kind: "assessment", Feature: assessmentFeature(a),
			Status: string(a.Status), CreatedAt: a.CreatedAt.UTC(), Track: a.AITrack, Submissions: subs[a.ID]})
	}
	cur, err = r.materials.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	var mats []materialDoc
	if err := cur.All(ctx, &mats); err != nil {
		return nil, err
	}
	for _, d := range mats {
		m := fromMaterialDoc(d)
		out = append(out, ports.AIContent{TenantID: m.TenantID, ID: m.ID, Kind: "material", Feature: usage.FeatureMaterial,
			Status: string(m.Status), CreatedAt: m.CreatedAt.UTC(), Track: m.AITrack})
	}
	return out, nil
}

// assessmentFeature é a funcionalidade de IA da avaliação gerada: a do
// acompanhamento, ou (antes da F2-10) recuperação quando tem a foto.
func assessmentFeature(a *assessment.Assessment) usage.Feature {
	if a.AITrack != nil && a.AITrack.Feature != "" {
		return usage.Feature(a.AITrack.Feature)
	}
	if a.Recovery != nil {
		return usage.FeatureRecovery
	}
	return usage.FeatureAssessment
}

