package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// QuestionFilter contém os filtros do banco de questões.
type QuestionFilter struct {
	Text    string
	Subject string
	Grade   string
}

// QuestionRepository persiste questões.
type QuestionRepository interface {
	InsertQuestion(ctx context.Context, value *question.Question) error
	UpdateQuestion(ctx context.Context, value *question.Question) error
	FindQuestionByID(ctx context.Context, tenantID, id string) (*question.Question, error)
	ListQuestions(ctx context.Context, tenantID, ownerID string, filter QuestionFilter) ([]*question.Question, error)
	DeleteQuestion(ctx context.Context, tenantID, id string) error
}

// QuestionGeneration contém o briefing para geração de questões.
type QuestionGeneration struct {
	Theme      string
	Subject    string
	Grade      string
	Count      int
	SkillCodes []string
	Difficulty question.Difficulty
	Types      []QuestionTypeCount
}

// QuestionTypeCount define quantas questões de cada tipo gerar.
type QuestionTypeCount struct {
	Type  question.Type
	Count int
}

// QuestionAI gera questões a partir de um briefing.
type QuestionAI interface {
	GenerateQuestions(ctx context.Context, in QuestionGeneration) ([]question.Input, error)
}
