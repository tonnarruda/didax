package mongo

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// ensureSkillFactIndexes cria os índices das correções usados pelo desempenho
// por habilidade (F2-01), um por recorte do diagnóstico. O recorte por
// avaliação usa o índice tenant_id+assessment_id dos indicadores (F1-08).
func (r *Repo) ensureSkillFactIndexes(ctx context.Context) error {
	_, err := r.submissions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		// Por turma: habilidades abaixo do critério.
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "class_id", Value: 1}}},
		// Por aluno: histórico de cada habilidade.
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "student_id", Value: 1}}},
		// Na escola: turmas com a mesma dificuldade (índice multichave).
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "item_scores.skill_codes", Value: 1}}},
	})
	return err
}

// skillFactSubmissionDoc é a correção só com a nota por questão: sem
// respostas, anexos, devolutiva nem comentários, que são o grosso do documento.
type skillFactSubmissionDoc struct {
	ID            string            `bson:"_id"`
	TenantID      string            `bson:"tenant_id"`
	AssessmentID  string            `bson:"assessment_id"`
	ClassID       string            `bson:"class_id"`
	StudentID     string            `bson:"student_id"`
	Status        correction.Status `bson:"status"`
	DetailVersion int               `bson:"detail_version"`
	UpdatedAt     time.Time         `bson:"updated_at"`
	Items         []struct {
		ItemIndex  int      `bson:"item_index"`
		Points     float64  `bson:"points"`
		Max        float64  `bson:"max"`
		QuestionID string   `bson:"question_id"`
		SkillCodes []string `bson:"skill_codes"`
	} `bson:"item_scores"`
}

var skillFactProjection = bson.M{
	"_id": 1, "tenant_id": 1, "assessment_id": 1, "class_id": 1, "student_id": 1,
	"status": 1, "detail_version": 1, "updated_at": 1,
	"item_scores.item_index": 1, "item_scores.points": 1, "item_scores.max": 1,
	"item_scores.question_id": 1, "item_scores.skill_codes": 1,
}

// ListSkillFacts monta os fatos de desempenho por habilidade a partir das
// correções do recorte, numa consulta só. Os fatos não são gravados: são lidos
// sempre da correção, e por isso nunca ficam desatualizados (medição na F2-01:
// 25 ms no p95 para uma turma, numa escola de 1.020 alunos).
func (r *Repo) ListSkillFacts(ctx context.Context, tenantID string, f ports.SkillFactFilter) ([]correction.SkillFact, error) {
	q := bson.M{"tenant_id": tenantID, "status": correction.StatusGraded,
		"detail_version": bson.M{"$gte": correction.DetailWithSnapshot}}
	in := func(field string, values []string) {
		if len(values) > 0 {
			q[field] = bson.M{"$in": values}
		}
	}
	in("assessment_id", f.AssessmentIDs)
	in("class_id", f.ClassIDs)
	in("student_id", f.StudentIDs)
	in("item_scores.skill_codes", f.SkillCodes)
	cur, err := r.submissions.Find(ctx, q, options.Find().SetProjection(skillFactProjection).SetBatchSize(bulkReadBatch))
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler o desempenho por habilidade", err)
	}
	defer cur.Close(ctx)
	out := []correction.SkillFact{}
	for cur.Next(ctx) {
		var d skillFactSubmissionDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar correção", err)
		}
		s := &correction.Submission{ID: d.ID, TenantID: d.TenantID, AssessmentID: d.AssessmentID, ClassID: d.ClassID,
			StudentID: d.StudentID, Status: d.Status, DetailVersion: d.DetailVersion, UpdatedAt: d.UpdatedAt,
			ItemScores: make([]correction.ItemScore, 0, len(d.Items))}
		for _, it := range d.Items {
			s.ItemScores = append(s.ItemScores, correction.ItemScore{ItemIndex: it.ItemIndex, Points: it.Points,
				Max: it.Max, QuestionID: it.QuestionID, SkillCodes: it.SkillCodes})
		}
		for _, fact := range correction.SkillFacts(s) {
			// A correção vem inteira; das questões dela, só as da habilidade pedida.
			if len(f.SkillCodes) == 0 || slices.Contains(f.SkillCodes, fact.SkillCode) {
				out = append(out, fact)
			}
		}
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao ler o desempenho por habilidade", err)
	}
	return out, nil
}
