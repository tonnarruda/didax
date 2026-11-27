package lessonplan

import (
	"fmt"
	"strings"
)

// Sequência didática (P1.2): as aulas de uma unidade do plano anual. Uma
// chamada à IA devolve o esboço de cada aula (título, objetivos, habilidades
// e resumo); cada esboço vira um plano de aula em rascunho, que o professor
// completa depois.

// MaxSequenceLessons limita as aulas geradas de uma vez.
const MaxSequenceLessons = 30

// SequenceInput é o pedido de sequência para uma unidade.
type SequenceInput struct {
	Subject         string
	Grade           string
	PeriodName      string
	UnitTitle       string
	Contents        []string
	Skills          []BNCCRef
	Methodology     string
	Lessons         int
	DurationMinutes int
	Language        Language
}

// Validate verifica o pedido.
func (in SequenceInput) Validate() error {
	var v validation
	v.require(strings.TrimSpace(in.Subject) != "", "subject", "required")
	v.require(strings.TrimSpace(in.Grade) != "", "grade", "required")
	v.require(strings.TrimSpace(in.UnitTitle) != "", "unit_title", "required")
	v.require(in.Lessons >= 1, "lessons", "must_be_positive")
	v.require(in.Lessons <= MaxSequenceLessons, "lessons", "too_many")
	v.require(in.DurationMinutes > 0 && in.DurationMinutes <= maxDurationMinute, "duration_minutes", "invalid")
	return v.result("pedido de sequência inválido")
}

// SequenceLesson é o esboço de uma aula da sequência.
type SequenceLesson struct {
	Title      string
	Objectives []string
	Skills     []BNCCRef
	Summary    string
}

// SequenceOutline é a sequência devolvida pela IA.
type SequenceOutline struct {
	Lessons []SequenceLesson
}

// Validate exige exatamente as aulas pedidas, cada uma com título e ao menos
// um objetivo: um esboço vazio não ajuda o professor a completar a aula.
func (o SequenceOutline) Validate(want int) error {
	if len(o.Lessons) != want {
		return AIInvalidOutput(fmt.Sprintf("a IA devolveu %d aulas, eram %d", len(o.Lessons), want), nil)
	}
	for i, l := range o.Lessons {
		if strings.TrimSpace(l.Title) == "" || len(l.Objectives) == 0 {
			return AIInvalidOutput(fmt.Sprintf("a aula %d veio sem título ou objetivo", i+1), nil)
		}
	}
	return nil
}
