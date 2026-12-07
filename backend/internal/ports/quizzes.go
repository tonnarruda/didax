package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// QuizFilter filtra a lista de quizzes (QZ-10).
type QuizFilter struct {
	// Text busca no título, sem diferenciar caixa.
	Text string
	// Trashed lista só a lixeira; falso lista só os ativos.
	Trashed bool
}

// QuizRepository persiste quizzes e as imagens das perguntas (SPEC-020).
type QuizRepository interface {
	InsertQuiz(ctx context.Context, q *quiz.Quiz) error
	// UpdateQuiz grava q se a versão no banco ainda é prevVersion; senão
	// devolve lessonplan.CodeVersionConflict (QZ-03).
	UpdateQuiz(ctx context.Context, q *quiz.Quiz, prevVersion int) error
	FindQuizByID(ctx context.Context, tenantID, id string) (*quiz.Quiz, error)
	ListQuizzes(ctx context.Context, tenantID, ownerID string, filter QuizFilter) ([]*quiz.Quiz, error)

	InsertQuizImage(ctx context.Context, img *quiz.Image) error
	FindQuizImage(ctx context.Context, tenantID, id string) (*quiz.Image, error)
}
