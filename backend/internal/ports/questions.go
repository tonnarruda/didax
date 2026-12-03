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
	// MissingSkills deixa só as questões sem habilidade BNCC (F1-16): elas
	// não entram no resultado por habilidade.
	MissingSkills bool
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
	Theme        string
	Subject      string
	Grade        string
	Count        int
	SkillCodes   []string
	Difficulty   question.Difficulty
	Difficulties []question.Difficulty
	Types        []QuestionTypeCount
}

// ResolvedDifficulties devolve as dificuldades pedidas no briefing.
// Prefere Difficulties; se vazio, usa Difficulty; se ambos vazios, medium.
func (in QuestionGeneration) ResolvedDifficulties() []question.Difficulty {
	out := make([]question.Difficulty, 0, len(in.Difficulties))
	seen := map[question.Difficulty]bool{}
	for _, d := range in.Difficulties {
		if !validDifficulty(d) || seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	if len(out) > 0 {
		return out
	}
	if validDifficulty(in.Difficulty) {
		return []question.Difficulty{in.Difficulty}
	}
	return []question.Difficulty{question.DifficultyMedium}
}

func validDifficulty(d question.Difficulty) bool {
	return d == question.DifficultyEasy || d == question.DifficultyMedium || d == question.DifficultyHard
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
