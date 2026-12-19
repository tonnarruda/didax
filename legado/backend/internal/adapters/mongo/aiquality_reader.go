package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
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
	// Planos de aula gerados pela IA: só os campos do painel, sem o conteúdo.
	cur, err = r.plans.Find(ctx, q, options.Find().SetProjection(bson.M{
		"_id": 1, "tenant_id": 1, "status": 1, "kind": 1, "created_at": 1, "ai_track": 1,
	}))
	if err != nil {
		return nil, err
	}
	var plans []planDoc
	if err := cur.All(ctx, &plans); err != nil {
		return nil, err
	}
	for _, d := range plans {
		t := fromAITrackDoc(d.AITrack)
		out = append(out, ports.AIContent{TenantID: d.TenantID, ID: d.ID, Kind: "plan", Feature: planFeature(t, d.Kind),
			Status: d.Status, CreatedAt: d.CreatedAt.UTC(), Track: t})
	}
	quizzes, err := r.aiQuizzesSince(ctx, since)
	if err != nil {
		return nil, err
	}
	return append(out, quizzes...), nil
}

// planFeature é a funcionalidade do plano gerado: a do acompanhamento, ou
// (planos de antes dele) anual ou de aula pelo tipo.
func planFeature(t *aiquality.Track, kind string) usage.Feature {
	if t != nil && t.Feature != "" {
		return usage.Feature(t.Feature)
	}
	if kind == "anual" {
		return usage.FeaturePlanAnnual
	}
	return usage.FeaturePlanGenerate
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

// aiQuizzesSince lê os quizzes gerados pela IA a partir de since. O quiz não
// tem publicação: a primeira partida faz esse papel (aprovação e edição,
// comparando as perguntas dela com as geradas) e as respostas dos alunos
// nas partidas são o uso efetivo. Calculado na leitura, sem gravar nada na
// partida.
func (r *Repo) aiQuizzesSince(ctx context.Context, since time.Time) ([]ports.AIContent, error) {
	cur, err := r.quizzes.Find(ctx, bson.M{"ai_track": bson.M{"$ne": nil}, "created_at": bson.M{"$gte": since}},
		options.Find().SetProjection(bson.M{"_id": 1, "tenant_id": 1, "deleted_at": 1, "created_at": 1, "ai_track": 1}))
	if err != nil {
		return nil, err
	}
	var docs []quizDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(docs))
	for _, d := range docs {
		ids = append(ids, d.ID)
	}
	scur, err := r.liveSessions.Find(ctx, bson.M{"quiz_id": bson.M{"$in": ids}},
		options.Find().SetProjection(bson.M{"_id": 1, "quiz_id": 1, "questions": 1, "created_at": 1}).SetSort(bson.D{{Key: "created_at", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var sessions []liveSessionDoc
	if err := scur.All(ctx, &sessions); err != nil {
		return nil, err
	}
	first := map[string]liveSessionDoc{}
	quizOf := map[string]string{}
	sessionIDs := make([]string, 0, len(sessions))
	for _, s := range sessions {
		if _, ok := first[s.QuizID]; !ok {
			first[s.QuizID] = s
		}
		quizOf[s.ID] = s.QuizID
		sessionIDs = append(sessionIDs, s.ID)
	}
	answers := map[string]int{}
	if len(sessionIDs) > 0 {
		agg, err := r.liveAnswers.Aggregate(ctx, bson.A{
			bson.M{"$match": bson.M{"session_id": bson.M{"$in": sessionIDs}}},
			bson.M{"$group": bson.M{"_id": "$session_id", "n": bson.M{"$sum": 1}}},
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
			answers[quizOf[row.ID]] += row.N
		}
	}
	out := make([]ports.AIContent, 0, len(docs))
	for _, d := range docs {
		t := fromAITrackDoc(d.AITrack)
		status := "draft"
		if s, ok := first[d.ID]; ok {
			status = "published"
			t = quizPlayed(t, s)
		}
		if d.DeletedAt != nil {
			status = "trashed"
		}
		out = append(out, ports.AIContent{TenantID: d.TenantID, ID: d.ID, Kind: "quiz", Feature: usage.FeatureQuiz,
			Status: status, CreatedAt: d.CreatedAt.UTC(), Track: t, Submissions: answers[d.ID]})
	}
	return out, nil
}

// quizPlayed registra no acompanhamento (cópia) a primeira partida: as
// perguntas que foram para ela contra as geradas.
func quizPlayed(t *aiquality.Track, s liveSessionDoc) *aiquality.Track {
	if t == nil {
		return nil
	}
	qs := make([]quiz.Question, len(s.Questions))
	for i, item := range s.Questions {
		qs[i] = quiz.Question{Type: quiz.QuestionType(item.Type), Prompt: item.Prompt, Choices: item.Choices, Correct: item.Correct}
	}
	t.Published(quiz.QuestionUnits(qs), s.CreatedAt.UTC())
	return t
}
