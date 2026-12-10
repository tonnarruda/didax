package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Coleções do quiz ao vivo (SPEC-020, seção 3).
const (
	CollQuizzes    = "quizzes"
	CollQuizImages = "quiz_images"
)

type quizQuestionDoc struct {
	ID         string   `bson:"id"`
	Type       string   `bson:"type"`
	Prompt     string   `bson:"prompt"`
	Choices    []string `bson:"choices"`
	Correct    int      `bson:"correct"`
	TimeLimit  int      `bson:"time_limit"`
	ImageID    string   `bson:"image_id,omitempty"`
	SkillCodes []string `bson:"skill_codes"`
}

type quizDoc struct {
	ID        string            `bson:"_id"`
	TenantID  string            `bson:"tenant_id"`
	OwnerID   string            `bson:"owner_id"`
	Title     string            `bson:"title"`
	Subject   string            `bson:"subject"`
	Grade     string            `bson:"grade"`
	Questions []quizQuestionDoc `bson:"questions"`
	Version   int               `bson:"version"`
	// Trashed existe para o índice e o filtro da lista: consultar
	// deleted_at nulo não usa índice tão bem quanto um booleano.
	Trashed   bool       `bson:"trashed"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty"`
	CreatedAt time.Time  `bson:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at"`
	// AITrack: quiz gerado pela IA (F2-10).
	AITrack *aiTrackDoc `bson:"ai_track,omitempty"`
}

type quizImageDoc struct {
	ID          string    `bson:"_id"`
	TenantID    string    `bson:"tenant_id"`
	OwnerID     string    `bson:"owner_id"`
	ContentType string    `bson:"content_type"`
	Data        []byte    `bson:"data"`
	CreatedAt   time.Time `bson:"created_at"`
}

func toQuizDoc(q *quiz.Quiz) quizDoc {
	questions := make([]quizQuestionDoc, len(q.Questions))
	for i, item := range q.Questions {
		questions[i] = quizQuestionDoc{
			ID: item.ID, Type: string(item.Type), Prompt: item.Prompt,
			Choices: emptyIfNil(item.Choices), Correct: item.Correct, TimeLimit: item.TimeLimit,
			ImageID: item.ImageID, SkillCodes: emptyIfNil(item.SkillCodes),
		}
	}
	return quizDoc{
		ID: q.ID, TenantID: q.TenantID, OwnerID: q.OwnerID, Title: q.Title,
		Subject: q.Subject, Grade: q.Grade, Questions: questions, Version: q.Version,
		Trashed: q.DeletedAt != nil, DeletedAt: q.DeletedAt,
		CreatedAt: q.CreatedAt, UpdatedAt: q.UpdatedAt, AITrack: toAITrackDoc(q.AITrack),
	}
}

func fromQuizDoc(d quizDoc) *quiz.Quiz {
	questions := make([]quiz.Question, len(d.Questions))
	for i, item := range d.Questions {
		questions[i] = quiz.Question{
			ID: item.ID, Type: quiz.QuestionType(item.Type), Prompt: item.Prompt,
			Choices: item.Choices, Correct: item.Correct, TimeLimit: item.TimeLimit,
			ImageID: item.ImageID, SkillCodes: item.SkillCodes,
		}
	}
	return &quiz.Quiz{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID, Title: d.Title,
		Subject: d.Subject, Grade: d.Grade, Questions: questions, Version: d.Version,
		DeletedAt: d.DeletedAt, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt, AITrack: fromAITrackDoc(d.AITrack),
	}
}

func emptyIfNil(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func (r *Repo) ensureQuizIndexes(ctx context.Context) error {
	if _, err := r.quizzes.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tenant_id", Value: 1}, {Key: "owner_id", Value: 1}, {Key: "trashed", Value: 1}, {Key: "updated_at", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("mongo: índices de %s: %w", CollQuizzes, err)
	}
	return nil
}

// InsertQuiz grava um quiz novo.
func (r *Repo) InsertQuiz(ctx context.Context, q *quiz.Quiz) error {
	_, err := r.quizzes.InsertOne(ctx, toQuizDoc(q))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("quiz já existe")
	}
	if err != nil {
		return lessonplan.Internal("falha ao gravar quiz", err)
	}
	return nil
}

// UpdateQuiz troca o quiz só se a versão gravada ainda é prevVersion (QZ-03).
func (r *Repo) UpdateQuiz(ctx context.Context, q *quiz.Quiz, prevVersion int) error {
	res, err := r.quizzes.ReplaceOne(ctx,
		bson.M{"_id": q.ID, "tenant_id": q.TenantID, "version": prevVersion}, toQuizDoc(q))
	if err != nil {
		return lessonplan.Internal("falha ao atualizar quiz", err)
	}
	if res.MatchedCount > 0 {
		return nil
	}
	n, err := r.quizzes.CountDocuments(ctx, bson.M{"_id": q.ID, "tenant_id": q.TenantID})
	if err != nil {
		return lessonplan.Internal("falha ao atualizar quiz", err)
	}
	if n == 0 {
		return lessonplan.NotFound("quiz não encontrado")
	}
	return &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: "o quiz foi alterado em outra aba: recarregue para ver a versão atual"}
}

// FindQuizByID busca um quiz da escola.
func (r *Repo) FindQuizByID(ctx context.Context, tenantID, id string) (*quiz.Quiz, error) {
	var d quizDoc
	err := r.quizzes.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("quiz não encontrado")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar quiz", err)
	}
	return fromQuizDoc(d), nil
}

// ListQuizzes lista os quizzes, o mais recente primeiro.
func (r *Repo) ListQuizzes(ctx context.Context, tenantID, ownerID string, filter ports.QuizFilter) ([]*quiz.Quiz, error) {
	q := bson.M{"tenant_id": tenantID, "trashed": filter.Trashed}
	if ownerID != "" {
		q["owner_id"] = ownerID
	}
	if filter.Text != "" {
		q["title"] = bson.M{"$regex": regexQuote(filter.Text), "$options": "i"}
	}
	cur, err := r.quizzes.Find(ctx, q, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}))
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar quizzes", err)
	}
	defer cur.Close(ctx)
	out := make([]*quiz.Quiz, 0)
	for cur.Next(ctx) {
		var d quizDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao decodificar quiz", err)
		}
		out = append(out, fromQuizDoc(d))
	}
	return out, cur.Err()
}

// InsertQuizImage grava a imagem de uma pergunta.
func (r *Repo) InsertQuizImage(ctx context.Context, img *quiz.Image) error {
	_, err := r.quizImages.InsertOne(ctx, quizImageDoc{
		ID: img.ID, TenantID: img.TenantID, OwnerID: img.OwnerID,
		ContentType: img.ContentType, Data: img.Data, CreatedAt: img.CreatedAt,
	})
	if err != nil {
		return lessonplan.Internal("falha ao gravar imagem", err)
	}
	return nil
}

// FindQuizImage busca a imagem de uma pergunta.
func (r *Repo) FindQuizImage(ctx context.Context, tenantID, id string) (*quiz.Image, error) {
	var d quizImageDoc
	err := r.quizImages.FindOne(ctx, bson.M{"_id": id, "tenant_id": tenantID}).Decode(&d)
	if err == mongo.ErrNoDocuments {
		return nil, lessonplan.NotFound("imagem não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar imagem", err)
	}
	return &quiz.Image{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID,
		ContentType: d.ContentType, Data: d.Data, CreatedAt: d.CreatedAt,
	}, nil
}
