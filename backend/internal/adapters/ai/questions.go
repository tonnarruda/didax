package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// QuestionInput é o pedido de geração de questões.
type QuestionInput struct {
	Subject    string
	Grade      string
	Theme      string
	Count      int
	Type       question.Type
	Difficulty question.Difficulty
	SkillCodes []string
}

// QuestionEngine gera questões.
type QuestionEngine interface {
	GenerateQuestions(ctx context.Context, in QuestionInput) ([]question.Input, error)
}

// GenerateQuestions monta questões estáveis sem rede.
func (Fake) GenerateQuestions(_ context.Context, in QuestionInput) ([]question.Input, error) {
	count := in.Count
	if count <= 0 {
		count = 1
	}
	kind := in.Type
	if kind == "" {
		kind = question.TypeMCQ
	}
	diff := in.Difficulty
	if diff == "" {
		diff = question.DifficultyMedium
	}
	theme := strings.TrimSpace(in.Theme)
	if theme == "" {
		theme = "o tema"
	}
	out := make([]question.Input, 0, count)
	for i := 1; i <= count; i++ {
		item := question.Input{
			Subject: in.Subject, Grade: in.Grade, Type: kind, Difficulty: diff, SkillCodes: in.SkillCodes,
		}
		switch kind {
		case question.TypeOpen:
			item.Prompt = fmt.Sprintf("Explique %s com um exemplo da turma. Questão %d.", theme, i)
			item.Answer = "Resposta esperada: definição e um exemplo."
		case question.TypeTrueFalse:
			item.Prompt = fmt.Sprintf("%s aparece no cotidiano da turma. Questão %d.", theme, i)
			item.Answer = "true"
		default:
			item.Prompt = fmt.Sprintf("Qual alternativa trata de %s? Questão %d.", theme, i)
			item.Choices = []string{"Alternativa A", "Alternativa B", "Alternativa C"}
			item.Answer = "Alternativa A"
		}
		out = append(out, item)
	}
	return out, nil
}
