package ports

import (
	"context"
	"strconv"
	"strings"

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
	// AllowedSkills são as habilidades que a IA pode usar, com a descrição
	// oficial (SkillOptionsFor): as que o professor escolheu, quando ele
	// escolheu; senão, as da disciplina e da série. Toda questão gerada
	// precisa de ao menos um código delas (MissingSkills). Vazia: a BNCC não
	// tem habilidade para o recorte e a questão sai sem.
	AllowedSkills []SkillOption
	// AllowedSaeb são os descritores do Saeb do recorte (SPEC-022 SA-04). A
	// IA escolhe um por questão; o que ela escolher volta só como sugestão.
	// Vazia: o Saeb não avalia a disciplina ou a série, e nada é sugerido.
	AllowedSaeb []SkillOption `json:",omitempty"`
	// Rubric são os critérios de correção que o professor escreveu no
	// briefing: guiam o modelo de resposta das discursivas.
	Rubric string
	// Plans são os planos de aula que o professor escolheu como base da prova:
	// as questões cobrem o que foi ensinado neles, ao menos uma por plano
	// quando Count permite. Resumo, não o plano inteiro (PlanBriefOf).
	Plans []PlanBrief `json:",omitempty"`
}

// PlanBrief é o resumo de um plano de aula para a IA da prova: o que foi
// ensinado, sem metodologia, recursos nem anotações.
type PlanBrief struct {
	Title      string   `json:"title"`
	Objectives []string `json:"objectives,omitempty"`
	Syllabus   string   `json:"syllabus,omitempty"`
	Outline    []string `json:"outline,omitempty"`
	SkillCodes []string `json:"skill_codes,omitempty"`
}

// SkillOption é uma habilidade oficial oferecida à IA para escolher, em vez de
// ela citar código de memória.
type SkillOption struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// MissingSkills devolve as posições (a partir de 1) das questões sem código
// da lista exigida: os SkillCodes que o professor escolheu, quando houver (a
// prova inteira fica presa a eles); senão, AllowedSkills. Sem lista nem código
// pedido, a regra não vale e nada falta.
func (in QuestionGeneration) MissingSkills(items []question.Input) []int {
	allowed := map[string]bool{}
	for _, code := range in.SkillCodes {
		allowed[strings.ToUpper(strings.TrimSpace(code))] = true
	}
	if len(allowed) == 0 {
		for _, s := range in.AllowedSkills {
			allowed[strings.ToUpper(strings.TrimSpace(s.Code))] = true
		}
	}
	if len(allowed) == 0 {
		return nil
	}
	var missing []int
	for i, item := range items {
		ok := false
		for _, code := range item.SkillCodes {
			if allowed[strings.ToUpper(strings.TrimSpace(code))] {
				ok = true
				break
			}
		}
		if !ok {
			missing = append(missing, i+1)
		}
	}
	return missing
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

// DifficultyMismatch diz o que a distribuição de dificuldade das questões
// deixou de cumprir, em português, ou "" quando está certa: questão fora das
// dificuldades pedidas, ou dificuldade pedida sem nenhuma questão (só quando
// há questões para todas). Sem dificuldade pedida, vale medium (Resolved).
func (in QuestionGeneration) DifficultyMismatch(items []question.Input) string {
	want := in.ResolvedDifficulties()
	asked := map[question.Difficulty]bool{}
	for _, d := range want {
		asked[d] = true
	}
	got := map[question.Difficulty]int{}
	var outside []string
	for i, item := range items {
		if !asked[item.Difficulty] {
			outside = append(outside, strconv.Itoa(i+1))
			continue
		}
		got[item.Difficulty]++
	}
	var problems []string
	if len(outside) > 0 {
		problems = append(problems, "as questões "+strings.Join(outside, ", ")+" estão fora das dificuldades pedidas")
	}
	if len(items) >= len(want) {
		var absent []string
		for _, d := range want {
			if got[d] == 0 {
				absent = append(absent, string(d))
			}
		}
		if len(absent) > 0 {
			problems = append(problems, "nenhuma questão "+strings.Join(absent, ", "))
		}
	}
	return strings.Join(problems, "; ")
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
