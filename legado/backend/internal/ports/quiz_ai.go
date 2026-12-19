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
	// AllowedSkills é a lista oficial da disciplina e da série, com as do
	// assunto marcadas (SkillOptionsFor): a mesma regra das questões (QA
	// IA-PROFESSOR A-24).
	AllowedSkills []SkillOption `json:",omitempty"`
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
	// AllowedSkills: lista oficial da série, com as habilidades que o quiz já
	// usa no topo, marcadas como relacionadas. Pergunta nova ou trocada leva
	// BNCC como na geração (QA IA-PROFESSOR A-25).
	AllowedSkills []SkillOption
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
