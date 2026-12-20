package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const collQuestions = "questions"

func (s *Store) questionsReady() {
	if s.questions == nil {
		s.questions = s.db.Collection(collQuestions)
	}
}

// EnsureQuestionIndexes cria os índices do banco de questões.
func (s *Store) EnsureQuestionIndexes(ctx context.Context) error {
	s.questionsReady()
	_, err := s.questions.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "ownerid", Value: 1}},
		Options: options.Index().SetName("questions_tenant_owner"),
	})
	return err
}

// DropQuestions apaga a coleção da Fase 5.
func (s *Store) DropQuestions(ctx context.Context) error {
	s.questionsReady()
	return s.questions.Drop(ctx)
}

// InsertQuestion grava a questão.
func (s *Store) InsertQuestion(ctx context.Context, value question.Question) error {
	s.questionsReady()
	_, err := s.questions.InsertOne(ctx, value)
	return err
}

// UpdateQuestion substitui a questão.
func (s *Store) UpdateQuestion(ctx context.Context, value question.Question) error {
	s.questionsReady()
	res, err := s.questions.ReplaceOne(ctx, bson.M{"id": value.ID, "tenantid": value.TenantID}, value)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// FindQuestion busca a questão na escola.
func (s *Store) FindQuestion(ctx context.Context, tenantID, id string) (question.Question, error) {
	s.questionsReady()
	var value question.Question
	err := s.questions.FindOne(ctx, bson.M{"id": id, "tenantid": tenantID}).Decode(&value)
	return value, mapNotFound(err)
}

// ListQuestions lista as questões da escola.
func (s *Store) ListQuestions(ctx context.Context, tenantID string) ([]question.Question, error) {
	s.questionsReady()
	return findAll[question.Question](ctx, s.questions, bson.M{"tenantid": tenantID})
}

// DeleteQuestion apaga a questão.
func (s *Store) DeleteQuestion(ctx context.Context, tenantID, id string) error {
	s.questionsReady()
	res, err := s.questions.DeleteOne(ctx, bson.M{"id": id, "tenantid": tenantID})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
