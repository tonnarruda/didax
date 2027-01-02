package mongo

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/tonnarruda/didax/backend/internal/domain/fluency"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// eraseWritings anonimiza o Letramento do aluno: o texto, a foto e tudo o que
// cita o texto (evidências, comentários) saem; o nível, a nota e as datas
// ficam, sob o código. É idempotente.
func (r *Repo) eraseWritings(ctx context.Context, tenantID, studentID, alias string, rep *ports.ErasureReport) error {
	fail := func(err error) error {
		return lessonplan.Internal("falha ao anonimizar as produções do Letramento", err)
	}
	mine := bson.M{"tenant_id": tenantID, "student_id": studentID}
	cur, err := r.lit.submissions.Find(ctx, mine)
	if err != nil {
		return fail(err)
	}
	var subs []writingSubmissionDoc
	if err := cur.All(ctx, &subs); err != nil {
		return fail(err)
	}
	ids := make([]string, 0, len(subs))
	for _, s := range subs {
		ids = append(ids, s.ID)
		rep.WritingFiles = append(rep.WritingFiles, s.FileKeys...)
	}
	rep.Writings = len(subs)
	if len(ids) > 0 {
		bySub := bson.M{"tenant_id": tenantID, "submission_id": bson.M{"$in": ids}}
		// Os trabalhos na fila vão antes: um deles regravaria a leitura do texto.
		if _, err := r.lit.jobs.DeleteMany(ctx, bySub); err != nil {
			return fail(err)
		}
		if _, err := r.lit.versions.UpdateMany(ctx, bySub, bson.M{"$set": bson.M{"content": ""}}); err != nil {
			return fail(err)
		}
		if _, err := r.lit.submissions.UpdateMany(ctx, mine, bson.M{"$set": bson.M{"student_name": alias,
			"draft_content": "", "transcription": "", "file_keys": bson.A{}, "file_types": bson.A{}}}); err != nil {
			return fail(err)
		}
	}
	clean := func(field string) bson.M {
		empty := bson.A{}
		return bson.M{"$mergeObjects": bson.A{"$" + field, bson.M{
			"strengths": empty, "difficulties": empty, "next_steps": empty, "rewrite_guidance": "",
			"criteria": bson.M{"$map": bson.M{"input": bson.M{"$ifNull": bson.A{"$" + field + ".criteria", empty}}, "as": "c",
				"in": bson.M{"$mergeObjects": bson.A{"$$c", bson.M{"evidence": empty, "justification": "", "feedback": ""}}}}},
		}}}
	}
	if _, err := r.lit.results.UpdateMany(ctx, mine, bson.A{bson.M{"$set": bson.M{
		"ai_output": clean("ai_output"), "final": clean("final"), "teacher_comment": ""}}}); err != nil {
		return fail(err)
	}
	// A intervenção só dele cita o texto; a de grupo é registro do grupo.
	if _, err := r.lit.interventions.UpdateMany(ctx,
		bson.M{"tenant_id": tenantID, "$or": bson.A{bson.M{"student_ids": bson.A{studentID}}, bson.M{"student_id": studentID}}},
		bson.M{"$set": bson.M{"evidence": "", "justification": ""}}); err != nil {
		return fail(err)
	}
	return nil
}

// eraseReadings anonimiza a Fluência Leitora: a voz do aluno e o que se ouviu
// dela saem; os indicadores e a classificação ficam. A leitura ainda não
// concluída é cancelada, porque sem o áudio não há o que analisar.
func (r *Repo) eraseReadings(ctx context.Context, tenantID, studentID string, rep *ports.ErasureReport) error {
	fail := func(err error) error { return lessonplan.Internal("falha ao anonimizar as leituras da Fluência", err) }
	list, err := r.ListFluencySessions(ctx, tenantID, ports.FluencySessionFilter{StudentRef: studentID})
	if err != nil {
		return fail(err)
	}
	for _, s := range list {
		if s.AudioMeta.ObjectKey != "" {
			rep.ReadingFiles = append(rep.ReadingFiles, s.AudioMeta.ObjectKey)
		}
		s.AudioMeta = fluency.AudioMeta{DurationS: s.AudioMeta.DurationS}
		s.AIDraft = nil
		for _, a := range []*fluency.Analysis{s.Current, s.FinalSnapshot} {
			if a != nil {
				a.Tokens = []fluency.Token{}
			}
		}
		switch s.State {
		case fluency.StateConsolidated:
			s.State = fluency.StateAudioPurged
		case fluency.StateAudioPurged, fluency.StateCancelled, fluency.StateExpired:
		default:
			s.State = fluency.StateCancelled
		}
		if err := r.UpdateFluencySession(ctx, s); err != nil {
			return fail(err)
		}
	}
	rep.Readings = len(list)
	return nil
}

// letramentoFootprint conta as produções e traz as leituras do aluno.
func (r *Repo) letramentoFootprint(ctx context.Context, tenantID, studentID string, f *ports.StudentFootprint) error {
	n, err := r.lit.submissions.CountDocuments(ctx, bson.M{"tenant_id": tenantID, "student_id": studentID})
	if err != nil {
		return err
	}
	f.Writings = int(n)
	f.Readings, err = r.ListFluencySessions(ctx, tenantID, ports.FluencySessionFilter{StudentRef: studentID})
	return err
}
