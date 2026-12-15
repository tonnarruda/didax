package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	// CollQuestions é a coleção do banco de questões.
	CollQuestions = "questions"
	// CollAssessments é a coleção de avaliações.
	CollAssessments = "assessments"
)

type questionDoc struct {
	ID         string              `bson:"_id"`
	TenantID   string              `bson:"tenant_id"`
	OwnerID    string              `bson:"owner_id"`
	Prompt     string              `bson:"prompt"`
	Type       question.Type       `bson:"type"`
	Choices    []string            `bson:"choices"`
	Answer     string              `bson:"answer"`
	Difficulty question.Difficulty `bson:"difficulty"`
	Subject    string              `bson:"subject"`
	Grade      string              `bson:"grade"`
	SkillCodes []string            `bson:"skill_codes"`
	// Sugestões da IA ainda não aceitas (F1-17).
	SuggestedSkillCodes []string  `bson:"suggested_skill_codes,omitempty"`
	SaebCodes           []string  `bson:"saeb_codes,omitempty"`
	SuggestedSaebCodes  []string  `bson:"suggested_saeb_codes,omitempty"`
	Tags                []string  `bson:"tags"`
	CreatedAt           time.Time `bson:"created_at"`
	UpdatedAt           time.Time `bson:"updated_at"`
}

type assessmentDoc struct {
	ID       string   `bson:"_id"`
	TenantID string   `bson:"tenant_id"`
	OwnerID  string   `bson:"owner_id"`
	Title    string   `bson:"title"`
	Subject  string   `bson:"subject"`
	Grade    string   `bson:"grade"`
	ClassIDs []string `bson:"class_ids"`
	// StudentIDs: atividade direcionada (F2-06); ausente é a turma inteira.
	StudentIDs     []string            `bson:"student_ids,omitempty"`
	Status         assessment.Status   `bson:"status"`
	Origin         assessment.Origin   `bson:"origin"`
	SourcePlanID   string              `bson:"source_plan_id,omitempty"`
	IdempotencyKey string              `bson:"idempotency_key,omitempty"`
	Rubric         string              `bson:"rubric"`
	Items          []assessmentItemDoc `bson:"items"`
	Kind           assessment.Kind     `bson:"kind,omitempty"`
	CountsForGrade *bool               `bson:"counts_for_grade,omitempty"`
	PeriodID       string              `bson:"period_id,omitempty"`
	// Recovery: foto do diagnóstico da atividade de recuperação (F2-07).
	Recovery *recoveryDoc `bson:"recovery,omitempty"`
	// InterventionID: intervenção da atividade (F2-08).
	InterventionID string `bson:"intervention_id,omitempty"`
	// AITrack: conteúdo gerado pela IA e o que mudou até publicar (F2-10).
	AITrack   *aiTrackDoc `bson:"ai_track,omitempty"`
	CreatedAt time.Time   `bson:"created_at"`
	UpdatedAt time.Time   `bson:"updated_at"`
}

type recoveryDoc struct {
	ClassID     string               `bson:"class_id"`
	Subject     string               `bson:"subject"`
	Period      string               `bson:"period,omitempty"`
	SkillCodes  []string             `bson:"skill_codes"`
	Students    []recoveryStudentDoc `bson:"students"`
	Criteria    recoveryCriteriaDoc  `bson:"criteria"`
	DiagnosedAt time.Time            `bson:"diagnosed_at"`
}

type recoveryStudentDoc struct {
	StudentID   string               `bson:"student_id"`
	SkillCode   string               `bson:"skill_code"`
	Status      diagnosis.Status     `bson:"status"`
	Confidence  diagnosis.Confidence `bson:"confidence"`
	Percent     float64              `bson:"percent"`
	Questions   int                  `bson:"questions"`
	Assessments int                  `bson:"assessments"`
	Points      float64              `bson:"points,omitempty"`
	Max         float64              `bson:"max,omitempty"`
}

type recoveryCriteriaDoc struct {
	MinQuestions    int     `bson:"min_questions"`
	MinAssessments  int     `bson:"min_assessments"`
	DifficultyBelow float64 `bson:"difficulty_below"`
	HypothesisBelow float64 `bson:"hypothesis_below"`
	HighQuestions   int     `bson:"high_questions"`
	HighAssessments int     `bson:"high_assessments"`
}

func toRecoveryDoc(r *assessment.Recovery) *recoveryDoc {
	if r == nil {
		return nil
	}
	students := make([]recoveryStudentDoc, 0, len(r.Students))
	for _, st := range r.Students {
		students = append(students, recoveryStudentDoc(st))
	}
	return &recoveryDoc{ClassID: r.ClassID, Subject: r.Subject, Period: r.Period, SkillCodes: r.SkillCodes,
		Students: students, Criteria: recoveryCriteriaDoc(r.Criteria), DiagnosedAt: r.DiagnosedAt}
}

func fromRecoveryDoc(d *recoveryDoc) *assessment.Recovery {
	if d == nil {
		return nil
	}
	students := make([]assessment.RecoveryStudent, 0, len(d.Students))
	for _, st := range d.Students {
		students = append(students, assessment.RecoveryStudent(st))
	}
	return &assessment.Recovery{ClassID: d.ClassID, Subject: d.Subject, Period: d.Period, SkillCodes: d.SkillCodes,
		Students: students, Criteria: diagnosis.Criteria(d.Criteria), DiagnosedAt: d.DiagnosedAt.UTC()}
}

type assessmentItemDoc struct {
	QuestionID string              `bson:"question_id,omitempty"`
	Prompt     string              `bson:"prompt"`
	Type       question.Type       `bson:"type"`
	Choices    []string            `bson:"choices"`
	Answer     string              `bson:"answer"`
	Points     float64             `bson:"points"`
	Difficulty question.Difficulty `bson:"difficulty,omitempty"`
	SkillCodes []string            `bson:"skill_codes,omitempty"`
	// Sugestões da IA ainda não aceitas (F1-17).
	SuggestedSkillCodes []string `bson:"suggested_skill_codes,omitempty"`
	SaebCodes           []string `bson:"saeb_codes,omitempty"`
	SuggestedSaebCodes  []string `bson:"suggested_saeb_codes,omitempty"`
}

// InsertQuestion grava uma questão.
func (r *Repo) InsertQuestion(ctx context.Context, value *question.Question) error {
	_, err := r.questions.InsertOne(ctx, toQuestionDoc(value))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("questão já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar questão", err)
	}
	return nil
}

// UpdateQuestion substitui uma questão.
func (r *Repo) UpdateQuestion(ctx context.Context, value *question.Question) error {
	res, err := r.questions.ReplaceOne(ctx, bson.M{"_id": value.ID, "tenant_id": value.TenantID}, toQuestionDoc(value))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar questão", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("questão não encontrada")
	}
	return nil
}

// FindQuestionByID busca uma questão.
func (r *Repo) FindQuestionByID(ctx context.Context, tenantID, id string) (*question.Question, error) {
	var doc questionDoc
	err := r.questions.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("questão não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar questão", err)
	}
	return fromQuestionDoc(doc), nil
}

// ListQuestions lista questões com filtros.
func (r *Repo) ListQuestions(ctx context.Context, tenantID, ownerID string, filter ports.QuestionFilter) ([]*question.Question, error) {
	// ownerID vazio lista a escola toda (coordenação e administração, F0-05).
	query := bson.M{"tenant_id": tenantID}
	if ownerID != "" {
		query["owner_id"] = ownerID
	}
	if filter.Subject != "" {
		query["subject"] = caseInsensitive(filter.Subject)
	}
	if filter.Grade != "" {
		query["grade"] = caseInsensitive(filter.Grade)
	}
	if filter.Text != "" {
		query["prompt"] = bson.M{"$regex": regexQuote(filter.Text), "$options": "i"}
	}
	if filter.MissingSkills {
		query["skill_codes.0"] = bson.M{"$exists": false}
	}
	cur, err := r.questions.Find(ctx, query, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar questões", err)
	}
	defer cur.Close(ctx)
	out := make([]*question.Question, 0)
	for cur.Next(ctx) {
		var doc questionDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar questão", err)
		}
		out = append(out, fromQuestionDoc(doc))
	}
	return out, cur.Err()
}

// DeleteQuestion remove uma questão.
func (r *Repo) DeleteQuestion(ctx context.Context, tenantID, id string) error {
	res, err := r.questions.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao remover questão", err)
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("questão não encontrada")
	}
	return nil
}

// InsertAssessment grava uma avaliação.
func (r *Repo) InsertAssessment(ctx context.Context, value *assessment.Assessment) error {
	_, err := r.assessments.InsertOne(ctx, toAssessmentDoc(value))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("avaliação já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar avaliação", err)
	}
	return nil
}

// UpdateAssessment substitui uma avaliação.
func (r *Repo) UpdateAssessment(ctx context.Context, value *assessment.Assessment) error {
	res, err := r.assessments.ReplaceOne(ctx, bson.M{"_id": value.ID, "tenant_id": value.TenantID}, toAssessmentDoc(value))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar avaliação", err)
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("avaliação não encontrada")
	}
	return nil
}

// FindAssessmentByID busca uma avaliação.
func (r *Repo) FindAssessmentByID(ctx context.Context, tenantID, id string) (*assessment.Assessment, error) {
	var doc assessmentDoc
	err := r.assessments.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar avaliação", err)
	}
	return fromAssessmentDoc(doc), nil
}

// FindAssessmentByIdempotencyKey busca uma avaliação pela chave de idempotência.
func (r *Repo) FindAssessmentByIdempotencyKey(ctx context.Context, tenantID, ownerID, key string) (*assessment.Assessment, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	var doc assessmentDoc
	err := r.assessments.FindOne(ctx, bson.M{
		"tenant_id": tenantID, "owner_id": ownerID, "idempotency_key": key,
	}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar avaliação", err)
	}
	return fromAssessmentDoc(doc), nil
}

// ListAssessments lista avaliações com filtros (ownerID vazio = tenant inteiro).
func (r *Repo) ListAssessments(ctx context.Context, tenantID, ownerID string, filter ports.AssessmentFilter) ([]*assessment.Assessment, error) {
	query := bson.M{"tenant_id": tenantID}
	if ownerID != "" {
		query["owner_id"] = ownerID
	}
	if filter.Subject != "" {
		query["subject"] = caseInsensitive(filter.Subject)
	}
	if filter.Grade != "" {
		query["grade"] = caseInsensitive(filter.Grade)
	}
	if filter.Status != "" {
		query["status"] = filter.Status
	}
	if filter.Text != "" {
		query["title"] = bson.M{"$regex": regexQuote(filter.Text), "$options": "i"}
	}
	if filter.ClassID != "" {
		query["class_ids"] = filter.ClassID
	}
	opts := options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}})
	if filter.ForAnalytics {
		// Com o Atlas longe da API, o volume pesa: o texto das questões é o
		// grosso do documento e os indicadores nunca o leem.
		if filter.Status == "" {
			query["status"] = bson.M{"$in": []assessment.Status{assessment.StatusPublished, assessment.StatusArchived}}
		}
		opts.SetProjection(analyticsAssessmentProjection).SetBatchSize(bulkReadBatch)
	}
	cur, err := r.assessments.Find(ctx, query, opts)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar avaliações", err)
	}
	defer cur.Close(ctx)
	out := make([]*assessment.Assessment, 0)
	for cur.Next(ctx) {
		var doc assessmentDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar avaliação", err)
		}
		out = append(out, fromAssessmentDoc(doc))
	}
	return out, cur.Err()
}

// analyticsAssessmentProjection tira da avaliação o que os indicadores não
// usam. É exclusão, não inclusão: campo novo continua vindo até alguém
// decidir que ele também sobra.
var analyticsAssessmentProjection = bson.M{
	"items.prompt": 0, "items.choices": 0, "items.answer": 0, "items.suggested_skill_codes": 0,
	"rubric": 0, "ai_track": 0, "recovery": 0,
}

// DeleteAssessment remove uma avaliação.
func (r *Repo) DeleteAssessment(ctx context.Context, tenantID, id string) error {
	res, err := r.assessments.DeleteOne(ctx, bson.M{"_id": id, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao remover avaliação", err)
	}
	if res.DeletedCount == 0 {
		return lessonplan.NotFound("avaliação não encontrada")
	}
	return nil
}

func toQuestionDoc(value *question.Question) questionDoc {
	return questionDoc{
		ID: value.ID, TenantID: value.TenantID, OwnerID: value.OwnerID, Prompt: value.Prompt,
		Type: value.Type, Choices: value.Choices, Answer: value.Answer, Difficulty: value.Difficulty,
		Subject: value.Subject, Grade: value.Grade, SkillCodes: value.SkillCodes, Tags: value.Tags,
		SuggestedSkillCodes: value.SuggestedSkillCodes,
		SaebCodes:           value.SaebCodes, SuggestedSaebCodes: value.SuggestedSaebCodes,
		CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}
}

func fromQuestionDoc(doc questionDoc) *question.Question {
	return &question.Question{
		ID: doc.ID, TenantID: doc.TenantID, OwnerID: doc.OwnerID, Prompt: doc.Prompt,
		Type: doc.Type, Choices: doc.Choices, Answer: doc.Answer, Difficulty: doc.Difficulty,
		Subject: doc.Subject, Grade: doc.Grade, SkillCodes: doc.SkillCodes, Tags: doc.Tags,
		SuggestedSkillCodes: doc.SuggestedSkillCodes,
		SaebCodes:           doc.SaebCodes, SuggestedSaebCodes: doc.SuggestedSaebCodes,
		CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt,
	}
}

func toAssessmentDoc(value *assessment.Assessment) assessmentDoc {
	items := make([]assessmentItemDoc, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, assessmentItemDoc{
			QuestionID: item.QuestionID, Prompt: item.Prompt, Type: item.Type,
			Choices: item.Choices, Answer: item.Answer, Points: item.Points,
			Difficulty: item.Difficulty, SkillCodes: item.SkillCodes,
			SuggestedSkillCodes: item.SuggestedSkillCodes,
			SaebCodes:           item.SaebCodes, SuggestedSaebCodes: item.SuggestedSaebCodes,
		})
	}
	return assessmentDoc{
		ID: value.ID, TenantID: value.TenantID, OwnerID: value.OwnerID, Title: value.Title,
		Subject: value.Subject, Grade: value.Grade, ClassIDs: value.ClassIDs, StudentIDs: value.StudentIDs, Status: value.Status,
		Origin: value.Origin, SourcePlanID: value.SourcePlanID, IdempotencyKey: value.IdempotencyKey,
		Rubric: value.Rubric, Items: items, Kind: value.Kind, CountsForGrade: value.CountsForGrade, PeriodID: value.PeriodID,
		Recovery: toRecoveryDoc(value.Recovery), InterventionID: value.InterventionID, AITrack: toAITrackDoc(value.AITrack),
		CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}
}

func fromAssessmentDoc(doc assessmentDoc) *assessment.Assessment {
	items := make([]assessment.AssessmentItem, 0, len(doc.Items))
	for _, item := range doc.Items {
		items = append(items, assessment.AssessmentItem{
			QuestionID: item.QuestionID, Prompt: item.Prompt, Type: item.Type,
			Choices: item.Choices, Answer: item.Answer, Points: item.Points,
			Difficulty: item.Difficulty, SkillCodes: item.SkillCodes,
			SuggestedSkillCodes: item.SuggestedSkillCodes,
			SaebCodes:           item.SaebCodes, SuggestedSaebCodes: item.SuggestedSaebCodes,
		})
	}
	return &assessment.Assessment{
		ID: doc.ID, TenantID: doc.TenantID, OwnerID: doc.OwnerID, Title: doc.Title,
		Subject: doc.Subject, Grade: doc.Grade, ClassIDs: doc.ClassIDs, StudentIDs: doc.StudentIDs, Status: doc.Status,
		Origin: doc.Origin, SourcePlanID: doc.SourcePlanID, IdempotencyKey: doc.IdempotencyKey,
		Rubric: doc.Rubric, Items: items, Kind: doc.Kind, CountsForGrade: doc.CountsForGrade, PeriodID: doc.PeriodID,
		Recovery: fromRecoveryDoc(doc.Recovery), InterventionID: doc.InterventionID, AITrack: fromAITrackDoc(doc.AITrack),
		CreatedAt: doc.CreatedAt, UpdatedAt: doc.UpdatedAt,
	}
}
