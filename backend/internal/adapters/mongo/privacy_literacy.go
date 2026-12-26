package mongo

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Letramento na LGPD. O resultado publicado é registro da vida escolar e fica
// sob o código (nota, nível, contagens); o que o aluno escreveu ou leu, os
// comentários sobre ele e os arquivos saem. Trabalho sem resultado publicado
// não é registro escolar e é apagado inteiro.

// literacyWorks são os trabalhos do aluno no Letramento.
type literacyWorks struct {
	submissions   []writingSubmissionDoc
	results       []litResultDoc
	attempts      []readingAttemptDoc
	interventions []litInterventionDoc
}

func (w *literacyWorks) count() int {
	return len(w.submissions) + len(w.attempts) + len(w.interventions)
}

func (r *Repo) literacyWorksOf(ctx context.Context, tenantID, studentID string) (*literacyWorks, error) {
	w := &literacyWorks{}
	own := bson.M{"tenant_id": tenantID, "student_id": studentID}
	for _, q := range []struct {
		coll   *mongo.Collection
		filter bson.M
		out    any
	}{
		{r.lit.submissions, own, &w.submissions},
		{r.lit.results, own, &w.results},
		{r.lit.rattempts, own, &w.attempts},
		{r.lit.interventions, bson.M{"tenant_id": tenantID, "$or": bson.A{bson.M{"student_ids": studentID}, bson.M{"student_id": studentID}}}, &w.interventions},
	} {
		cur, err := q.coll.Find(ctx, q.filter)
		if err == nil {
			err = cur.All(ctx, q.out)
		}
		if err != nil {
			return nil, lessonplan.Internal("falha ao ler o Letramento do aluno", err)
		}
	}
	return w, nil
}

// stopLiteracyJobs tira da fila o que falta processar do aluno. Tarefa em
// andamento regravaria o nome e o texto por cima da anonimização, então a
// operação espera ela terminar.
func (r *Repo) stopLiteracyJobs(ctx context.Context, tenantID string, w *literacyWorks) error {
	ids := []string{}
	for _, s := range w.submissions {
		ids = append(ids, s.ID)
	}
	for _, a := range w.attempts {
		ids = append(ids, a.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	running := func() error {
		n, err := r.lit.jobs.CountDocuments(ctx, bson.M{"tenant_id": tenantID, "submission_id": bson.M{"$in": ids},
			"status": string(literacy.JobProcessing), "lease_until": bson.M{"$gt": time.Now()}})
		if err != nil {
			return lessonplan.Internal("falha ao ler a fila do Letramento", err)
		}
		if n > 0 {
			return lessonplan.Conflict("há uma redação ou leitura deste aluno sendo processada; tente de novo em alguns minutos")
		}
		return nil
	}
	if err := running(); err != nil {
		return err
	}
	if _, err := r.lit.jobs.DeleteMany(ctx, bson.M{"tenant_id": tenantID, "submission_id": bson.M{"$in": ids},
		"$nor": bson.A{bson.M{"status": string(literacy.JobProcessing), "lease_until": bson.M{"$gt": time.Now()}}}}); err != nil {
		return lessonplan.Internal("falha ao limpar a fila do Letramento", err)
	}
	return running() // uma tarefa pode ter começado entre a conferência e a limpeza
}

// anonymizeLiteracy apaga o conteúdo do Letramento e devolve os alvos do
// histórico em que o nome do aluno aparece.
func (r *Repo) anonymizeLiteracy(ctx context.Context, tenantID, studentID, name, alias string, w *literacyWorks, rep *ports.ErasureReport) ([]string, error) {
	fail := func(what string, err error) ([]string, error) {
		return nil, lessonplan.Internal("falha ao anonimizar "+what, err)
	}
	byID := func(id string) bson.M { return bson.M{"_id": id, "tenant_id": tenantID} }
	var targets []string
	var notices []string // avisos ao professor que levam o nome

	published := map[string]bool{}
	for _, res := range w.results {
		targets = append(targets, "literacy_result:"+res.ID)
		if res.ReviewStatus != string(literacy.ReviewPublished) {
			if _, err := r.lit.results.DeleteOne(ctx, byID(res.ID)); err != nil {
				return fail("as correções de redação", err)
			}
			continue
		}
		published[res.SubmissionID] = true
		for i := range res.Revisions {
			res.Revisions[i].Reason = ""
		}
		if _, err := r.lit.results.UpdateOne(ctx, byID(res.ID), bson.M{"$set": bson.M{"ai_output": bareEvaluation(res.AI), "final": bareEvaluation(res.Final),
			"teacher_comment": "", "attention_reasons": bson.A{}, "revisions": nonNilSlice(res.Revisions)}}); err != nil {
			return fail("as correções de redação", err)
		}
	}

	for _, s := range w.submissions {
		rep.HandwritingFiles = append(rep.HandwritingFiles, s.FileKeys...)
		notices = append(notices, "literacy_failed:"+s.ID)
		own := bson.M{"tenant_id": tenantID, "submission_id": s.ID}
		var err error
		if published[s.ID] {
			if _, err = r.lit.versions.UpdateMany(ctx, own, bson.M{"$set": bson.M{"content": ""}}); err == nil {
				_, err = r.lit.submissions.UpdateOne(ctx, byID(s.ID), bson.M{
					"$set":   bson.M{"student_name": alias, "status": string(literacy.SubmissionCompleted), "draft_content": "", "file_keys": bson.A{}, "file_types": bson.A{}},
					"$unset": bson.M{"transcription": "", "failure_reason": "", "rewriting": ""}})
			}
		} else if _, err = r.lit.versions.DeleteMany(ctx, own); err == nil {
			_, err = r.lit.submissions.DeleteOne(ctx, byID(s.ID))
		}
		if err != nil {
			return fail("as redações", err)
		}
		rep.Writings++
	}

	for _, a := range w.attempts {
		rep.ReadingAudioFiles = append(rep.ReadingAudioFiles, readingAudioKeys(a)...)
		notices = append(notices, "literacy_reading_reanalysis_failed:"+a.ID, "literacy_reading_returned:"+a.ID)
		targets = append(targets, "reading:"+a.ID)
		for i := range a.Checks {
			a.Checks[i].Note = ""
		}
		var err error
		if a.Status == string(literacy.ReadingPublished) {
			_, err = r.lit.rattempts.UpdateOne(ctx, byID(a.ID), bson.M{
				"$set": bson.M{"diagnosis": bareDiagnosis(a.Diagnosis), "student_name": alias, "parts": bareReadingParts(a.Parts), "comprehension_answers": bareReadingAnswers(a.Answers),
					"adjustments": bareAdjustments(a.Adjustments), "sample_checks": nonNilSlice(a.Checks)},
				"$unset": bson.M{"versions": ""}})
		} else {
			_, err = r.lit.rattempts.DeleteOne(ctx, byID(a.ID))
		}
		if err != nil {
			return fail("as leituras", err)
		}
		rep.Readings++
	}

	for _, iv := range w.interventions {
		swap := func(s string) string { return replaceName(s, name, alias) }
		// A recomendação cita um trecho da redação do aluno na evidência.
		evidence, _, _ := strings.Cut(iv.Evidence, literacy.EvidenceQuotePrefix)
		for i := range iv.History {
			iv.History[i].Note = swap(iv.History[i].Note)
		}
		if _, err := r.lit.interventions.UpdateOne(ctx, byID(iv.ID), bson.M{"$set": bson.M{"evidence": swap(evidence), "justification": swap(iv.Justification),
			"activity": swap(iv.Activity), "goal": swap(iv.Goal), "history": nonNilSlice(iv.History)}}); err != nil {
			return fail("as intervenções do Letramento", err)
		}
	}

	if err := r.renameInNotices(ctx, tenantID, notices, name, alias); err != nil {
		return fail("os avisos", err)
	}
	return targets, nil
}

// renameInNotices troca o nome nos avisos ao professor sobre os trabalhos do
// aluno. A busca é pela chave do aviso, para não mexer num homônimo.
func (r *Repo) renameInNotices(ctx context.Context, tenantID string, keys []string, name, alias string) error {
	if len(keys) == 0 || name == "" || name == alias {
		return nil
	}
	match := bson.A{}
	for _, k := range keys {
		match = append(match, bson.M{"key": bson.M{"$regex": "^" + regexQuote(k)}})
	}
	cur, err := r.notifications.Find(ctx, bson.M{"tenant_id": tenantID, "$or": match})
	if err != nil {
		return err
	}
	var docs []notificationDoc
	if err := cur.All(ctx, &docs); err != nil {
		return err
	}
	for _, d := range docs {
		if _, err := r.notifications.UpdateOne(ctx, bson.M{"_id": d.ID, "tenant_id": tenantID},
			bson.M{"$set": bson.M{"body": replaceName(d.Body, name, alias)}}); err != nil {
			return err
		}
	}
	return nil
}

func replaceName(s, name, alias string) string {
	if name == "" {
		return s
	}
	return strings.ReplaceAll(s, name, alias)
}

func nonNilSlice[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

// bareEvaluation mantém o nível e os pontos de cada critério, sem os textos.
func bareEvaluation(e litEvaluationDoc) litEvaluationDoc {
	out := litEvaluationDoc{Criteria: []litCriterionResultDoc{}, Strengths: []string{}, Difficulties: []string{}, NextSteps: []string{}, OffTopic: e.OffTopic, OffGenre: e.OffGenre}
	for _, c := range e.Criteria {
		out.Criteria = append(out.Criteria, litCriterionResultDoc{Key: c.Key, Name: c.Name, LevelCode: c.LevelCode, LevelLabel: c.LevelLabel, Points: c.Points,
			Confidence: c.Confidence, Insufficient: c.Insufficient, Evidence: []litEvidenceDoc{}})
	}
	return out
}

func readingAudioKeys(a readingAttemptDoc) []string {
	var keys []string
	seen := map[string]bool{"": true}
	add := func(parts []readingPartDoc) {
		for _, p := range parts {
			if !seen[p.AudioKey] { // a nova análise usa a mesma gravação da versão anterior
				seen[p.AudioKey] = true
				keys = append(keys, p.AudioKey)
			}
		}
	}
	add(a.Parts)
	for _, v := range a.Versions {
		add(v.Parts)
	}
	return keys
}

// bareReadingParts mantém as medidas e a origem da análise, sem a transcrição,
// as palavras e o áudio.
func bareReadingParts(parts []readingPartDoc) []readingPartDoc {
	out := []readingPartDoc{}
	for _, p := range parts {
		b := readingPartDoc{Part: p.Part, AudioSeconds: p.AudioSeconds, Words: []recognizedWordDoc{}, Metrics: p.Metrics, Adjusted: p.Adjusted}
		if p.Analysis != nil {
			b.Analysis = &readingAnalysisDoc{Model: p.Analysis.Model, Version: p.Analysis.Version, At: p.Analysis.At}
		}
		out = append(out, b)
	}
	return out
}

// bareReadingAnswers mantém só o acerto, que dá a nota de compreensão.
func bareReadingAnswers(answers []readingAnswerDoc) []readingAnswerDoc {
	out := []readingAnswerDoc{}
	for _, a := range answers {
		out = append(out, readingAnswerDoc{QuestionID: a.QuestionID, Correct: a.Correct})
	}
	return out
}

// bareAdjustments mantém quem mudou o quê e quando; o antes, o depois e o
// motivo podem trazer o que a criança leu.
func bareAdjustments(list []adjustmentDoc) []adjustmentDoc {
	out := []adjustmentDoc{}
	for _, a := range list {
		out = append(out, adjustmentDoc{At: a.At, By: a.By, Field: a.Field})
	}
	return out
}
