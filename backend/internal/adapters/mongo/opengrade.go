package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
)

// Coleções da correção de discursiva por questão (PRD
// correcao-discursiva-por-questao, P3).
const (
	// CollOpenGradeCache é o cache de resultado por escola: nota e comentário
	// por hash de escola + questão + resposta normalizada. Sem o texto da
	// resposta (RN-P3-12).
	CollOpenGradeCache = "open_grade_cache"
	// CollOpenGradeJobs são as correções em segundo plano (fila de lote).
	CollOpenGradeJobs = "open_grade_jobs"
)

// openGradeCacheTTL é quanto uma nota guardada vive sem ser regravada: um ano
// letivo e um pouco (RN-P3-17). Reaplicar a prova no ano seguinte regrava.
const openGradeCacheTTL = 400 * 24 * time.Hour

type openGradeCacheDoc struct {
	ID            string    `bson:"_id"`
	TenantID      string    `bson:"tenant_id"`
	AssessmentID  string    `bson:"assessment_id"`
	ItemIndex     int       `bson:"item_index"`
	Points        float64   `bson:"points"`
	Comment       string    `bson:"comment,omitempty"`
	Source        string    `bson:"source"`
	TeacherID     string    `bson:"teacher_id,omitempty"`
	PromptVersion string    `bson:"prompt_version,omitempty"`
	Model         string    `bson:"model,omitempty"`
	UpdatedAt     time.Time `bson:"updated_at"`
}

type openGradeJobPartDoc struct {
	CustomID  string            `bson:"custom_id"`
	ItemIndex int               `bson:"item_index"`
	Numbers   map[string]string `bson:"numbers"`
	Units     int               `bson:"units"`
	Failed    bool              `bson:"failed,omitempty"`
}

type openGradeJobDoc struct {
	ID             string                `bson:"_id"`
	TenantID       string                `bson:"tenant_id"`
	OwnerID        string                `bson:"owner_id"`
	AssessmentID   string                `bson:"assessment_id"`
	ClassID        string                `bson:"class_id"`
	Status         string                `bson:"status"`
	BatchID        string                `bson:"batch_id,omitempty"`
	Parts          []openGradeJobPartDoc `bson:"parts"`
	ChargeKey      string                `bson:"charge_key,omitempty"`
	ChargedCredits int                   `bson:"charged_credits"`
	UnitWeight     int                   `bson:"unit_weight"`
	RefundedUnits  int                   `bson:"refunded_units"`
	Error          string                `bson:"error,omitempty"`
	CreatedAt      time.Time             `bson:"created_at"`
	UpdatedAt      time.Time             `bson:"updated_at"`
	FinishedAt     time.Time             `bson:"finished_at,omitempty"`
}

func (r *Repo) openGradeCache() *mongo.Collection {
	return r.schools.Database().Collection(CollOpenGradeCache)
}

func (r *Repo) openGradeJobs() *mongo.Collection {
	return r.schools.Database().Collection(CollOpenGradeJobs)
}

func (r *Repo) ensureOpenGradeIndexes(ctx context.Context) error {
	if _, err := r.openGradeCache().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "assessment_id", Value: 1}}},
		{Keys: bson.D{{Key: "updated_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(openGradeCacheTTL.Seconds()))},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollOpenGradeCache, err)
	}
	if _, err := r.openGradeJobs().Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "assessment_id", Value: 1}, {Key: "class_id", Value: 1}, {Key: "created_at", Value: -1}}},
		// Fila do worker, entre escolas.
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "updated_at", Value: 1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollOpenGradeJobs, err)
	}
	return nil
}

// FindOpenGrades devolve as notas guardadas das chaves pedidas, só da escola.
func (r *Repo) FindOpenGrades(ctx context.Context, tenantID string, keys []string) (map[string]opengrade.Entry, error) {
	out := make(map[string]opengrade.Entry, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	cur, err := r.openGradeCache().Find(ctx, bson.M{"tenant_id": tenantID, "_id": bson.M{"$in": keys}})
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler o cache de correção", err)
	}
	var docs []openGradeCacheDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao ler o cache de correção", err)
	}
	for _, d := range docs {
		out[d.ID] = opengrade.Entry{
			Key: d.ID, TenantID: d.TenantID, AssessmentID: d.AssessmentID, ItemIndex: d.ItemIndex,
			Points: d.Points, Comment: d.Comment, Source: opengrade.Source(d.Source), TeacherID: d.TeacherID,
			PromptVersion: d.PromptVersion, Model: d.Model, UpdatedAt: d.UpdatedAt,
		}
	}
	return out, nil
}

// SaveOpenGrades grava as notas. A do professor substitui qualquer uma; a da
// IA só entra onde não há nota de professor (RN-P3-13): o filtro exclui o
// documento do professor, e o upsert que tenta inserir o mesmo _id falha por
// chave duplicada, o que aqui é esperado e ignorado.
func (r *Repo) SaveOpenGrades(ctx context.Context, entries []opengrade.Entry) error {
	if len(entries) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0, len(entries))
	for _, e := range entries {
		doc := openGradeCacheDoc{
			ID: e.Key, TenantID: e.TenantID, AssessmentID: e.AssessmentID, ItemIndex: e.ItemIndex,
			Points: e.Points, Comment: e.Comment, Source: string(e.Source), TeacherID: e.TeacherID,
			PromptVersion: e.PromptVersion, Model: e.Model, UpdatedAt: e.UpdatedAt,
		}
		filter := bson.M{"_id": e.Key, "tenant_id": e.TenantID}
		if e.Source == opengrade.SourceAI {
			filter["source"] = bson.M{"$ne": string(opengrade.SourceTeacher)}
		}
		models = append(models, mongo.NewReplaceOneModel().SetFilter(filter).SetReplacement(doc).SetUpsert(true))
	}
	_, err := r.openGradeCache().BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	if err != nil && !onlyDuplicateKeys(err) {
		return lessonplan.Internal("falha ao gravar o cache de correção", err)
	}
	return nil
}

// onlyDuplicateKeys diz se todas as falhas do lote são de chave duplicada
// (a IA tentando gravar onde o professor já gravou).
func onlyDuplicateKeys(err error) bool {
	var bulk mongo.BulkWriteException
	if !errors.As(err, &bulk) || bulk.WriteConcernError != nil || len(bulk.WriteErrors) == 0 {
		return false
	}
	for _, we := range bulk.WriteErrors {
		if we.Code != 11000 {
			return false
		}
	}
	return true
}

// DeleteOpenGradesByAssessment apaga as notas gravadas pela avaliação.
func (r *Repo) DeleteOpenGradesByAssessment(ctx context.Context, tenantID, assessmentID string) error {
	if _, err := r.openGradeCache().DeleteMany(ctx, bson.M{"tenant_id": tenantID, "assessment_id": assessmentID}); err != nil {
		return lessonplan.Internal("falha ao apagar o cache de correção", err)
	}
	return nil
}

func toOpenGradeJobDoc(j *opengrade.Job) openGradeJobDoc {
	parts := make([]openGradeJobPartDoc, 0, len(j.Parts))
	for _, p := range j.Parts {
		nums := make(map[string]string, len(p.Numbers))
		for n, g := range p.Numbers {
			nums[fmt.Sprint(n)] = g
		}
		parts = append(parts, openGradeJobPartDoc{CustomID: p.CustomID, ItemIndex: p.ItemIndex, Numbers: nums, Units: p.Units, Failed: p.Failed})
	}
	return openGradeJobDoc{
		ID: j.ID, TenantID: j.TenantID, OwnerID: j.OwnerID, AssessmentID: j.AssessmentID, ClassID: j.ClassID,
		Status: string(j.Status), BatchID: j.BatchID, Parts: parts, ChargeKey: j.ChargeKey,
		ChargedCredits: j.ChargedCredits, UnitWeight: j.UnitWeight, RefundedUnits: j.RefundedUnits, Error: j.Error,
		CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt, FinishedAt: j.FinishedAt,
	}
}

func fromOpenGradeJobDoc(d openGradeJobDoc) *opengrade.Job {
	parts := make([]opengrade.JobPart, 0, len(d.Parts))
	for _, p := range d.Parts {
		nums := make(map[int]string, len(p.Numbers))
		for n, g := range p.Numbers {
			var k int
			if _, err := fmt.Sscan(n, &k); err == nil {
				nums[k] = g
			}
		}
		parts = append(parts, opengrade.JobPart{CustomID: p.CustomID, ItemIndex: p.ItemIndex, Numbers: nums, Units: p.Units, Failed: p.Failed})
	}
	return &opengrade.Job{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, AssessmentID: d.AssessmentID, ClassID: d.ClassID,
		Status: opengrade.JobStatus(d.Status), BatchID: d.BatchID, Parts: parts, ChargeKey: d.ChargeKey,
		ChargedCredits: d.ChargedCredits, UnitWeight: d.UnitWeight, RefundedUnits: d.RefundedUnits, Error: d.Error,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt, FinishedAt: d.FinishedAt,
	}
}

func (r *Repo) InsertOpenGradeJob(ctx context.Context, j *opengrade.Job) error {
	if _, err := r.openGradeJobs().InsertOne(ctx, toOpenGradeJobDoc(j)); err != nil {
		return lessonplan.Internal("falha ao gravar a correção em segundo plano", err)
	}
	return nil
}

func (r *Repo) UpdateOpenGradeJob(ctx context.Context, j *opengrade.Job) error {
	res, err := r.openGradeJobs().ReplaceOne(ctx, bson.M{"_id": j.ID, "tenant_id": j.TenantID}, toOpenGradeJobDoc(j))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar a correção em segundo plano", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("correção em segundo plano não encontrada")
	}
	return nil
}

func (r *Repo) FindOpenGradeJob(ctx context.Context, tenantID, id string) (*opengrade.Job, error) {
	var d openGradeJobDoc
	err := r.openGradeJobs().FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("correção em segundo plano não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler a correção em segundo plano", err)
	}
	return fromOpenGradeJobDoc(d), nil
}

func (r *Repo) LatestOpenGradeJob(ctx context.Context, tenantID, assessmentID, classID string) (*opengrade.Job, error) {
	var d openGradeJobDoc
	err := r.openGradeJobs().FindOne(ctx,
		bson.M{"tenant_id": tenantID, "assessment_id": assessmentID, "class_id": classID},
		options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}}),
	).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler a correção em segundo plano", err)
	}
	return fromOpenGradeJobDoc(d), nil
}

// RunningOpenGradeJobs lista os jobs na fila, de todas as escolas (worker).
func (r *Repo) RunningOpenGradeJobs(ctx context.Context, limit int) ([]*opengrade.Job, error) {
	ctx = CrossTenant(ctx, "worker da correção em segundo plano: fila de todas as escolas")
	cur, err := r.openGradeJobs().Find(ctx, bson.M{"status": string(opengrade.JobRunning)},
		options.Find().SetSort(bson.D{{Key: "updated_at", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar a fila de correção", err)
	}
	var docs []openGradeJobDoc
	if err := cur.All(ctx, &docs); err != nil {
		return nil, lessonplan.Internal("falha ao listar a fila de correção", err)
	}
	out := make([]*opengrade.Job, 0, len(docs))
	for _, d := range docs {
		out = append(out, fromOpenGradeJobDoc(d))
	}
	return out, nil
}
