package investigation

import (
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// RuleVersion identifica a regra abaixo; cada investigação grava a sua. Mudar
// um número ou a ordem das decisões pede uma versão nova.
const RuleVersion = "2026-12-30.1"

// Números da regra: ponto de partida, à espera de aprovação pedagógica.
const (
	// MaxTarget e MaxPrerequisite somam o limite de 8 questões.
	MaxTarget       = 5
	MaxPrerequisite = 3
	MaxQuestions    = MaxTarget + MaxPrerequisite
	// MinTarget é o mínimo de questões da habilidade para concluir.
	MinTarget = 3
	// PerDifficulty é o estoque de cada dificuldade na habilidade;
	// PerPrerequisite, o de cada pré-requisito.
	PerDifficulty    = 3
	PerPrerequisite  = 3
	MaxPrerequisites = 2
)

// EndReason é por que a investigação acabou.
type EndReason string

const (
	EndEnough  EndReason = "enough_evidence"
	EndLimit   EndReason = "question_limit"
	EndStock   EndReason = "no_more_questions"
	EndTeacher EndReason = "closed_by_teacher"
)

// Decision é o próximo passo: ou uma questão, ou o fim com a conclusão.
type Decision struct {
	Next             *Question
	End              EndReason
	Conclusion       diagnosis.Conclusion
	PrerequisiteCode string
}

// tally é o que as respostas dizem até aqui.
type tally struct {
	target, correct           int
	easyErrors, solidCorrect  int
	level                     int
	used                      map[string]bool
	prereq                    int
	prereqErrors, prereqAsked map[string]int
}

var levels = []question.Difficulty{question.DifficultyEasy, question.DifficultyMedium, question.DifficultyHard}

func count(target string, qs []Question, answers []Answer) tally {
	byID := map[string]Question{}
	for _, q := range qs {
		byID[q.ID] = q
	}
	t := tally{level: 1, used: map[string]bool{}, prereqErrors: map[string]int{}, prereqAsked: map[string]int{}}
	for _, a := range answers {
		q, ok := byID[a.QuestionID]
		if !ok || t.used[a.QuestionID] {
			continue
		}
		t.used[a.QuestionID] = true
		if q.SkillCode != target {
			t.prereq++
			t.prereqAsked[q.SkillCode]++
			if !a.Correct {
				t.prereqErrors[q.SkillCode]++
			}
			continue
		}
		t.target++
		if a.Correct {
			t.correct++
			if q.Difficulty != question.DifficultyEasy {
				t.solidCorrect++
			}
			t.level = min(t.level+1, len(levels)-1)
			continue
		}
		if q.Difficulty == question.DifficultyEasy {
			t.easyErrors++
		}
		t.level = max(t.level-1, 0)
	}
	return t
}

func (t tally) confirmed() bool { return t.target >= MinTarget && t.easyErrors >= 2 }
func (t tally) notConfirmed() bool {
	return t.target >= MinTarget && t.solidCorrect >= 2 && t.easyErrors == 0
}

// cause é o pré-requisito com dois erros, na ordem do preparo.
func (t tally) cause(prereqs []string) string {
	for _, p := range prereqs {
		if t.prereqErrors[p] >= 2 {
			return p
		}
	}
	return ""
}

// Conclude lê a conclusão das respostas dadas.
func Conclude(target string, prereqs []string, qs []Question, answers []Answer) (diagnosis.Conclusion, string) {
	t := count(target, qs, answers)
	switch {
	case t.confirmed():
		if p := t.cause(prereqs); p != "" {
			return diagnosis.ConclusionPrerequisite, p
		}
		return diagnosis.ConclusionConfirmed, ""
	case t.notConfirmed():
		return diagnosis.ConclusionNotConfirmed, ""
	}
	return diagnosis.ConclusionInconclusive, ""
}

// Decide escolhe a próxima questão ou encerra. É função pura: as mesmas
// questões e respostas dão sempre a mesma decisão.
//
// Começa na dificuldade média; acertou, sobe; errou, desce. Dois erros em
// questão fácil confirmam a dificuldade e levam aos pré-requisitos aprovados.
func Decide(target string, prereqs []string, qs []Question, answers []Answer) Decision {
	t := count(target, qs, answers)
	end := func(why EndReason) Decision {
		c, p := Conclude(target, prereqs, qs, answers)
		return Decision{End: why, Conclusion: c, PrerequisiteCode: p}
	}
	if t.confirmed() {
		if t.cause(prereqs) != "" {
			return end(EndEnough)
		}
		if q := nextPrerequisite(t, prereqs, qs); q != nil {
			return Decision{Next: q}
		}
		return end(EndEnough)
	}
	if t.notConfirmed() {
		return end(EndEnough)
	}
	if t.target >= MaxTarget {
		return end(EndLimit)
	}
	if q := pick(qs, t.used, target, levels[t.level]); q != nil {
		return Decision{Next: q}
	}
	return end(EndStock)
}

// nextPrerequisite pergunta uma de cada pré-requisito e volta ao que teve
// erro, enquanto ainda der para chegar a dois erros no limite.
func nextPrerequisite(t tally, prereqs []string, qs []Question) *Question {
	left := MaxPrerequisite - t.prereq
	if left <= 0 {
		return nil
	}
	best, bestErrors, bestAsked := "", -1, 0
	for _, p := range prereqs {
		if t.prereqErrors[p]+left < 2 || pick(qs, t.used, p, question.DifficultyMedium) == nil {
			continue
		}
		errs, asked := t.prereqErrors[p], t.prereqAsked[p]
		if asked == 0 {
			// Ainda não perguntado passa na frente: não dá para dizer nada dele.
			errs = 2
		}
		if errs > bestErrors || (errs == bestErrors && asked < bestAsked) {
			best, bestErrors, bestAsked = p, errs, asked
		}
	}
	if best == "" {
		return nil
	}
	return pick(qs, t.used, best, question.DifficultyMedium)
}

// pick é a primeira questão livre na dificuldade pedida ou, sem ela, na mais
// próxima (a mais fácil no empate). A ordem do estoque decide, e o preparo põe
// na frente as que o aluno ainda não viu.
func pick(qs []Question, used map[string]bool, skill string, want question.Difficulty) *Question {
	best, bestDist := -1, len(levels)
	for i, q := range qs {
		if q.SkillCode != skill || used[q.ID] {
			continue
		}
		if d := distance(q.Difficulty, want); d < bestDist {
			best, bestDist = i, d
		} else if d == bestDist && best >= 0 && rank(q.Difficulty) < rank(qs[best].Difficulty) {
			best = i
		}
	}
	if best < 0 {
		return nil
	}
	q := qs[best]
	return &q
}

func rank(d question.Difficulty) int {
	for i, l := range levels {
		if l == d {
			return i
		}
	}
	return 1
}

func distance(a, b question.Difficulty) int {
	d := rank(a) - rank(b)
	if d < 0 {
		return -d
	}
	return d
}
