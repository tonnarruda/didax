// Package diagnosis classifica o desempenho por habilidade BNCC (F2-02, PRD
// §7.1). As regras são funções puras sobre os fatos da F2-01
// (correction.SkillFact): quem chama escolhe o recorte (aluno, turma, escola)
// e passa os fatos dele.
//
// Regras (D2, decidida em 2026-12-03 e ajustada em 2026-12-04):
//   - acerto = soma dos pontos ÷ soma dos máximos das questões da habilidade
//     (questão de peso 2 conta o dobro);
//   - evidência suficiente = MinQuestions questões em MinAssessments
//     avaliações; abaixo disso o resultado é sempre "evidência insuficiente",
//     qualquer que seja o acerto: uma resposta errada isolada não sinaliza
//     ninguém (PRD §7.1);
//   - com evidência suficiente: abaixo de DifficultyBelow é "dificuldade
//     identificada"; abaixo de HypothesisBelow, "hipótese de dificuldade";
//     daí para cima, "adequado";
//   - confiança: baixa sem evidência suficiente; alta a partir de
//     HighQuestions questões em HighAssessments avaliações; média no meio.
//
// Pendente: validação pedagógica dos números com a escola piloto antes de ir
// para produção (D2).
package diagnosis

import (
	"math"
	"sort"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status é a classificação de uma habilidade no recorte.
type Status string

const (
	StatusInsufficient Status = "insufficient_evidence"
	StatusDifficulty   Status = "difficulty"
	StatusHypothesis   Status = "hypothesis"
	StatusAdequate     Status = "adequate"
)

// Confidence é o nível de confiança do diagnóstico.
type Confidence string

const (
	ConfidenceLow    Confidence = "low"
	ConfidenceMedium Confidence = "medium"
	ConfidenceHigh   Confidence = "high"
)

// Criteria são os números do diagnóstico, ajustáveis por escola e por ano
// letivo. As porcentagens vão de 0 a 100.
type Criteria struct {
	MinQuestions    int     `json:"min_questions"`
	MinAssessments  int     `json:"min_assessments"`
	DifficultyBelow float64 `json:"difficulty_below"`
	HypothesisBelow float64 `json:"hypothesis_below"`
	HighQuestions   int     `json:"high_questions"`
	HighAssessments int     `json:"high_assessments"`
}

// DefaultCriteria são os critérios padrão (D2).
func DefaultCriteria() Criteria {
	return Criteria{MinQuestions: 3, MinAssessments: 2, DifficultyBelow: 50, HypothesisBelow: 70,
		HighQuestions: 6, HighAssessments: 3}
}

// IsZero indica critérios nunca configurados (registro anterior à F2-02).
func (c Criteria) IsZero() bool { return c == Criteria{} }

// OrDefault devolve os critérios padrão quando c nunca foi configurado.
func (c Criteria) OrDefault() Criteria {
	if c.IsZero() {
		return DefaultCriteria()
	}
	return c
}

// Validate confere a coerência dos critérios.
func (c Criteria) Validate() error {
	invalid := func(field, msg string) error {
		return lessonplan.Invalid(msg, lessonplan.FieldError{Field: "diagnosis." + field, Reason: "range"})
	}
	switch {
	// Com 1 questão bastaria um erro para sinalizar, o que o PRD proíbe.
	case c.MinQuestions < 2 || c.MinQuestions > 50:
		return invalid("min_questions", "o mínimo de questões vai de 2 a 50")
	case c.MinAssessments < 1 || c.MinAssessments > c.MinQuestions:
		return invalid("min_assessments", "o mínimo de avaliações vai de 1 ao mínimo de questões")
	case c.DifficultyBelow <= 0 || c.DifficultyBelow > 100:
		return invalid("difficulty_below", "o corte de dificuldade vai de 1% a 100%")
	case c.HypothesisBelow < c.DifficultyBelow || c.HypothesisBelow > 100:
		return invalid("hypothesis_below", "o corte de hipótese vai do corte de dificuldade a 100%")
	case c.HighQuestions < c.MinQuestions || c.HighQuestions > 100:
		return invalid("high_questions", "as questões da confiança alta vão do mínimo de questões a 100")
	case c.HighAssessments < c.MinAssessments || c.HighAssessments > c.HighQuestions:
		return invalid("high_assessments", "as avaliações da confiança alta vão do mínimo de avaliações às questões da confiança alta")
	}
	return nil
}

// Classify classifica um acerto (0 a 100) com as evidências contadas.
func (c Criteria) Classify(percent float64, questions, assessments int) (Status, Confidence) {
	if questions < c.MinQuestions || assessments < c.MinAssessments {
		return StatusInsufficient, ConfidenceLow
	}
	conf := ConfidenceMedium
	if questions >= c.HighQuestions && assessments >= c.HighAssessments {
		conf = ConfidenceHigh
	}
	switch {
	case percent < c.DifficultyBelow:
		return StatusDifficulty, conf
	case percent < c.HypothesisBelow:
		return StatusHypothesis, conf
	}
	return StatusAdequate, conf
}

// Evidence é uma questão que entrou no resultado. No resultado de um aluno,
// Students é 1; no de um grupo, Points e Max somam os alunos.
type Evidence struct {
	AssessmentID string  `json:"assessment_id"`
	QuestionID   string  `json:"question_id,omitempty"`
	ItemIndex    int     `json:"item_index"`
	Points       float64 `json:"points"`
	Max          float64 `json:"max"`
	Students     int     `json:"students"`
}

// Result é o diagnóstico de uma habilidade num recorte.
type Result struct {
	SkillCode   string     `json:"skill_code"`
	Points      float64    `json:"points"`
	Max         float64    `json:"max"`
	Percent     float64    `json:"percent"`
	Questions   int        `json:"questions"`
	Assessments int        `json:"assessments"`
	Students    int        `json:"students"`
	Status      Status     `json:"status"`
	Confidence  Confidence `json:"confidence"`
	// Conflicting: o aluno foi bem numa avaliação e mal em outra na mesma
	// habilidade. NeedsInvestigation: há sinal, mas não dá para concluir.
	// São marcas ao lado da situação, e só do resultado de um aluno.
	Conflicting        bool `json:"conflicting,omitempty"`
	NeedsInvestigation bool `json:"needs_investigation,omitempty"`
	// Recurrence é em quantas avaliações o acerto do aluno ficou abaixo do
	// corte de dificuldade.
	Recurrence int `json:"recurrence,omitempty"`
	// Investigation é a investigação encerrada mais recente (WithFinding).
	Investigation *Finding `json:"investigation,omitempty"`
	// Evidence são as questões usadas, na ordem da avaliação e da questão.
	// Quem monta uma lista longa pode omiti-las (nil não vai no JSON).
	Evidence []Evidence `json:"evidence,omitempty"`
}

// Summarize junta os fatos por habilidade e classifica cada uma. Os fatos
// formam um recorte só (um aluno, uma turma ou a escola): a evidência conta
// questões e avaliações distintas do recorte, não por aluno. A ordem é de
// gravidade (dificuldade, hipótese, insuficiente, adequado), depois pelo
// menor acerto e pelo código.
func Summarize(facts []correction.SkillFact, c Criteria) []Result {
	type item struct {
		ev       *Evidence
		students map[string]bool
	}
	type acc struct {
		points, max float64
		items       map[string]*item
		assessments map[string]bool
		students    map[string]bool
	}
	by := map[string]*acc{}
	for _, f := range facts {
		a := by[f.SkillCode]
		if a == nil {
			a = &acc{items: map[string]*item{}, assessments: map[string]bool{}, students: map[string]bool{}}
			by[f.SkillCode] = a
		}
		a.points += f.Points
		a.max += f.Max
		a.assessments[f.AssessmentID] = true
		a.students[f.StudentID] = true
		key := f.AssessmentID + "|" + strconv.Itoa(f.ItemIndex)
		it := a.items[key]
		if it == nil {
			it = &item{ev: &Evidence{AssessmentID: f.AssessmentID, QuestionID: f.QuestionID, ItemIndex: f.ItemIndex}, students: map[string]bool{}}
			a.items[key] = it
		}
		it.ev.Points += f.Points
		it.ev.Max += f.Max
		it.students[f.StudentID] = true
	}
	out := make([]Result, 0, len(by))
	for code, a := range by {
		r := Result{SkillCode: code, Points: round2(a.points), Max: round2(a.max),
			Questions: len(a.items), Assessments: len(a.assessments), Students: len(a.students)}
		if a.max > 0 {
			r.Percent = round1(a.points / a.max * 100)
		}
		// Sem pontos possíveis não há o que medir.
		questions := r.Questions
		if a.max <= 0 {
			questions = 0
		}
		r.Status, r.Confidence = c.Classify(r.Percent, questions, r.Assessments)
		tallies := map[string]*Tally{}
		for _, it := range a.items {
			t := tallies[it.ev.AssessmentID]
			if t == nil {
				t = &Tally{}
				tallies[it.ev.AssessmentID] = t
			}
			t.Points, t.Max, t.Questions = t.Points+it.ev.Points, t.Max+it.ev.Max, t.Questions+1
		}
		c.markStudent(&r, tallies)
		r.Evidence = make([]Evidence, 0, len(a.items))
		for _, it := range a.items {
			ev := *it.ev
			ev.Points, ev.Max, ev.Students = round2(ev.Points), round2(ev.Max), len(it.students)
			r.Evidence = append(r.Evidence, ev)
		}
		sort.Slice(r.Evidence, func(i, j int) bool {
			if r.Evidence[i].AssessmentID != r.Evidence[j].AssessmentID {
				return r.Evidence[i].AssessmentID < r.Evidence[j].AssessmentID
			}
			return r.Evidence[i].ItemIndex < r.Evidence[j].ItemIndex
		})
		out = append(out, r)
	}
	SortResults(out)
	return out
}

// SortResults ordena por gravidade, menor acerto e código.
func SortResults(out []Result) {
	sort.Slice(out, func(i, j int) bool {
		if gi, gj := gravity(out[i].Status), gravity(out[j].Status); gi != gj {
			return gi < gj
		}
		if out[i].Percent != out[j].Percent {
			return out[i].Percent < out[j].Percent
		}
		return out[i].SkillCode < out[j].SkillCode
	})
}

func gravity(s Status) int {
	switch s {
	case StatusDifficulty:
		return 0
	case StatusHypothesis:
		return 1
	case StatusInsufficient:
		return 2
	}
	return 3
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
