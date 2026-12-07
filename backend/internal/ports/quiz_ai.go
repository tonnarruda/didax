package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
)

// QuizGeneration é o briefing do quiz gerado por IA (SPEC-020 QZ-06).
type QuizGeneration struct {
	Theme      string
	Subject    string
	Grade      string
	Difficulty question.Difficulty
	Count      int
	Context    string
	Language   lessonplan.Language
	// Reference é o arquivo de apoio opcional (PDF ou imagem). Fica fora do
	// JSON do briefing: vai como bloco de documento.
	Reference *lessonplan.BookFile `json:"-"`
}

// QuizEdit é o pedido de mudança no quiz (QZ-07).
type QuizEdit struct {
	Title       string
	Subject     string
	Grade       string
	Questions   []quiz.Question
	Instruction string
}

// QuizDraft é o quiz que a IA devolve. Não é gravado sem o professor ver.
type QuizDraft struct {
	Title     string
	Questions []quiz.Question
}

// QuizAI gera e edita quizzes.
type QuizAI interface {
	GenerateQuiz(ctx context.Context, in QuizGeneration) (QuizDraft, error)
	EditQuiz(ctx context.Context, in QuizEdit) (QuizDraft, error)
}
