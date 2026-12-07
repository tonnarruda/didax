package quiz

import (
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// SkipReason explica por que uma questão do banco não virou pergunta (QZ-05).
type SkipReason string

const (
	// SkipOpen: questão aberta não tem alternativas para jogar.
	SkipOpen SkipReason = "open_question"
	// SkipTooManyChoices: o quiz aceita no máximo 4 alternativas.
	SkipTooManyChoices SkipReason = "too_many_choices"
	// SkipNoAnswer: múltipla escolha sem a resposta entre as alternativas.
	SkipNoAnswer SkipReason = "answer_not_in_choices"
)

// FromBank converte uma questão do banco em pergunta do quiz (QZ-05). ok é
// false quando a questão não cabe no quiz; reason diz por quê.
func FromBank(q *question.Question, id string) (Question, SkipReason, bool) {
	out := Question{ID: id, Prompt: q.Prompt, TimeLimit: DefaultTimeLimit, SkillCodes: append([]string(nil), q.SkillCodes...)}
	switch q.Type {
	case question.TypeTrueFalse:
		out.Type = TypeTrueFalse
		out.Choices = append([]string(nil), TrueFalseChoices...)
		out.Correct = 0
		if q.Answer == "false" {
			out.Correct = 1
		}
	case question.TypeMCQ:
		if len(q.Choices) > MaxChoices {
			return Question{}, SkipTooManyChoices, false
		}
		out.Type = TypeQuiz
		out.Choices = append([]string(nil), q.Choices...)
		out.Correct = NoCorrect
		for i, c := range q.Choices {
			if c == q.Answer {
				out.Correct = i
				break
			}
		}
		if out.Correct == NoCorrect {
			return Question{}, SkipNoAnswer, false
		}
	default:
		return Question{}, SkipOpen, false
	}
	return NormalizeQuestion(out, nil), "", true
}
