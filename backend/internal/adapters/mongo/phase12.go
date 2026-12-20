package mongo

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// EnsurePhase12Indexes cria os índices da Fase 12.
func (s *Store) EnsurePhase12Indexes(ctx context.Context) error {
	_, err := s.db.Collection("quizzes").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}},
		Options: options.Index().SetName("quizzes_tenant"),
	})
	if err != nil {
		return err
	}
	_, err = s.db.Collection("quiz_sessions").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenantid", Value: 1}, {Key: "code", Value: 1}},
		Options: options.Index().SetName("quiz_sessions_code"),
	})
	return err
}

func (s *Store) InsertQuiz(ctx context.Context, value quiz.Quiz) error {
	return insertLit(ctx, s.db.Collection("quizzes"), value)
}
func (s *Store) UpdateQuiz(ctx context.Context, value quiz.Quiz) error {
	return replaceLit(ctx, s.db.Collection("quizzes"), value.ID, value.TenantID, value)
}
func (s *Store) FindQuiz(ctx context.Context, tenantID, id string) (quiz.Quiz, error) {
	return findLit[quiz.Quiz](ctx, s.db.Collection("quizzes"), tenantID, id)
}
func (s *Store) ListQuizzes(ctx context.Context, tenantID string) ([]quiz.Quiz, error) {
	return findAll[quiz.Quiz](ctx, s.db.Collection("quizzes"), bson.M{"tenantid": tenantID})
}
func (s *Store) InsertQuizSession(ctx context.Context, value quiz.Session) error {
	return insertLit(ctx, s.db.Collection("quiz_sessions"), value)
}
func (s *Store) UpdateQuizSession(ctx context.Context, value quiz.Session) error {
	return replaceLit(ctx, s.db.Collection("quiz_sessions"), value.ID, value.TenantID, value)
}
func (s *Store) FindQuizSession(ctx context.Context, tenantID, id string) (quiz.Session, error) {
	return findLit[quiz.Session](ctx, s.db.Collection("quiz_sessions"), tenantID, id)
}
func (s *Store) FindQuizSessionByID(ctx context.Context, id string) (quiz.Session, error) {
	var value quiz.Session
	err := s.db.Collection("quiz_sessions").FindOne(ctx, bson.M{"id": id}).Decode(&value)
	return value, mapNotFound(err)
}
func (s *Store) FindQuizSessionByCode(ctx context.Context, tenantID, code string) (quiz.Session, error) {
	var value quiz.Session
	err := s.db.Collection("quiz_sessions").FindOne(ctx, bson.M{"tenantid": tenantID, "code": code}).Decode(&value)
	return value, mapNotFound(err)
}
