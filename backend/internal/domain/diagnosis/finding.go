package diagnosis

import "time"

// Conclusion é o que uma investigação adaptativa concluiu (Radar, R3).
type Conclusion string

const (
	// ConclusionConfirmed: a dificuldade na habilidade se confirmou.
	ConclusionConfirmed Conclusion = "confirmed"
	// ConclusionPrerequisite: confirmada, e o aluno também errou um
	// pré-requisito: possível causa, sempre como hipótese.
	ConclusionPrerequisite Conclusion = "prerequisite"
	// ConclusionNotConfirmed: o aluno acertou questões médias ou difíceis.
	ConclusionNotConfirmed Conclusion = "not_confirmed"
	// ConclusionInconclusive: não deu para dizer, inclusive por interrupção.
	ConclusionInconclusive Conclusion = "inconclusive"
)

// Finding é a investigação encerrada mais recente de um aluno numa
// habilidade, na forma que o diagnóstico usa.
type Finding struct {
	InvestigationID string     `json:"investigation_id" bson:"investigation_id"`
	Conclusion      Conclusion `json:"conclusion" bson:"conclusion"`
	// PrerequisiteCode é a habilidade anterior que apareceu como possível causa.
	PrerequisiteCode string    `json:"prerequisite_code,omitempty" bson:"prerequisite_code,omitempty"`
	At               time.Time `json:"at" bson:"at"`
	// Questions e Correct são só as da habilidade investigada.
	Questions int `json:"questions" bson:"questions"`
	Correct   int `json:"correct" bson:"correct"`
}

// Conclusive diz se a investigação permite dizer algo.
func (f *Finding) Conclusive() bool {
	return f != nil && (f.Conclusion == ConclusionConfirmed || f.Conclusion == ConclusionPrerequisite || f.Conclusion == ConclusionNotConfirmed)
}

// settle é a situação depois da investigação. Ela nunca move mais de um degrau
// para melhor: poucas questões não desfazem sozinhas uma dificuldade
// identificada em provas (PRD §7.4).
func settle(s Status, c Conclusion) Status {
	switch c {
	case ConclusionConfirmed, ConclusionPrerequisite:
		if s == StatusHypothesis || s == StatusInsufficient {
			return StatusDifficulty
		}
	case ConclusionNotConfirmed:
		switch s {
		case StatusDifficulty:
			return StatusHypothesis
		case StatusHypothesis:
			return StatusAdequate
		}
	}
	return s
}

// WithFinding é o único lugar em que uma investigação muda o diagnóstico: o
// Diagnóstico, os alunos em atenção, a visão geral e a comparação da
// intervenção passam por aqui, para nenhuma tela discordar da outra.
//
// O acerto e a contagem de questões não mudam: a investigação escolhe questões
// pela resposta anterior, e somá-las ao percentual o distorceria. A
// conclusão só vale enquanto for mais nova que a última correção da
// habilidade; prova posterior manda.
func WithFinding(r Result, f *Finding, lastGraded time.Time) Result {
	if f == nil {
		return r
	}
	cp := *f
	r.Investigation = &cp
	if !f.Conclusive() || lastGraded.After(f.At) {
		return r
	}
	was := r.Status
	r.Status = settle(r.Status, f.Conclusion)
	if was == StatusInsufficient && r.Status != was {
		r.Confidence = ConfidenceMedium
	}
	r.NeedsInvestigation = false
	return r
}

// markStudent põe as marcas que ficam ao lado da situação (Radar 1.4). Só
// valem para o resultado de um aluno: na turma, acertos diferentes entre
// provas são alunos diferentes, e não evidência conflitante.
func (c Criteria) markStudent(r *Result, byAssessment map[string]*Tally) {
	if r.Students != 1 {
		return
	}
	high, low := false, false
	for _, t := range byAssessment {
		// Uma questão só não conflita com nada: um erro isolado não sinaliza.
		if t.Questions < 2 || t.Max <= 0 {
			continue
		}
		switch p := t.Points / t.Max * 100; {
		case p >= c.HypothesisBelow:
			high = true
		case p < c.DifficultyBelow:
			low = true
		}
	}
	r.Conflicting = high && low
	weak := r.Status == StatusInsufficient && r.Questions >= 2 && r.Max > 0 && r.Percent < c.DifficultyBelow
	r.NeedsInvestigation = r.Conflicting || r.Status == StatusHypothesis || weak
	r.Recurrence = 0
	for _, t := range byAssessment {
		if t.Max > 0 && t.Points/t.Max*100 < c.DifficultyBelow {
			r.Recurrence++
		}
	}
}

// Tally é o acerto numa avaliação.
type Tally struct {
	Points, Max float64
	Questions   int
}

// Priority é a prioridade pedagógica de uma lacuna.
type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"
)

// Prioritize ordena o que olhar primeiro (RF-012): quantas habilidades
// dependem desta, em quantas avaliações a dificuldade se repetiu, o acerto e a
// confiança. Só dificuldade e hipótese têm prioridade; o acerto sozinho
// nunca leva à prioridade alta. Os motivos vão junto, para a tela explicar.
func Prioritize(r Result, dependents int) (Priority, []string) {
	if r.Status != StatusDifficulty && r.Status != StatusHypothesis {
		return "", nil
	}
	points, reasons := 0, []string{}
	add := func(n int, reason string) {
		points += n
		reasons = append(reasons, reason)
	}
	if dependents >= 3 {
		add(3, "dependents")
	} else if dependents > 0 {
		add(2, "dependents")
	}
	if r.Recurrence >= 2 {
		add(2, "recurrence")
	}
	if r.Status == StatusDifficulty {
		add(1, "difficulty")
	}
	if r.Percent < 25 && r.Max > 0 {
		add(1, "low_percent")
	}
	if r.Confidence == ConfidenceHigh || r.Investigation.Conclusive() {
		add(1, "confidence")
	}
	switch {
	case points >= 5:
		return PriorityHigh, reasons
	case points >= 3:
		return PriorityMedium, reasons
	}
	return PriorityLow, reasons
}
