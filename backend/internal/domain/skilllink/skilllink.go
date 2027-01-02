// Package skilllink são as ligações entre habilidades da BNCC (Radar, R2):
// qual habilidade precisa de qual. A BNCC não traz isso, então cada ligação
// tem justificativa e quem revisou. Só ligação aprovada por uma pessoa vale no
// diagnóstico e na investigação; a sugestão (da IA ou da carga inicial) espera.
//
// As ligações são iguais para todas as escolas e ficam numa coleção própria: a
// coleção bncc_skills nunca é alterada.
package skilllink

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Type é o tipo da ligação.
type Type string

const (
	// TypePrerequisite: sem Requires, dificilmente se aprende Skill.
	TypePrerequisite Type = "prerequisite"
	// TypeRelated: as duas se apoiam, sem ordem. Não gera hipótese.
	TypeRelated Type = "related"
)

// Status é a situação da revisão.
type Status string

const (
	StatusSuggested Status = "suggested"
	StatusApproved  Status = "approved"
	StatusRejected  Status = "rejected"
)

// Origin diz de onde veio a ligação.
type Origin string

const (
	OriginSeed   Origin = "seed"
	OriginAI     Origin = "ai"
	OriginPerson Origin = "person"
)

// MaxJustification é o tamanho da justificativa.
const MaxJustification = 500

// Link é uma ligação: Skill precisa de Requires.
type Link struct {
	ID            string
	Skill         string
	Requires      string
	Type          Type
	Justification string
	Status        Status
	Origin        Origin
	// Version aumenta a cada revisão; a investigação grava a que usou.
	Version    int
	ReviewedBy string
	ReviewedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// ID é determinístico: o mesmo par nunca vira duas ligações.
func ID(skill, requires string) string { return Code(skill) + ">" + Code(requires) }

// Code normaliza o código da habilidade.
func Code(c string) string { return strings.ToUpper(strings.TrimSpace(c)) }

// New cria uma ligação à espera de revisão.
func New(skill, requires string, t Type, justification string, origin Origin, now time.Time) (*Link, error) {
	skill, requires = Code(skill), Code(requires)
	if skill == "" || requires == "" {
		return nil, lessonplan.Invalid("informe as duas habilidades", lessonplan.FieldError{Field: "requires", Reason: "required"})
	}
	if skill == requires {
		return nil, lessonplan.Invalid("a habilidade não pode depender dela mesma", lessonplan.FieldError{Field: "requires", Reason: "same"})
	}
	l := &Link{ID: ID(skill, requires), Skill: skill, Requires: requires, Status: StatusSuggested, Origin: origin, Version: 1, CreatedAt: now, UpdatedAt: now}
	return l, l.setText(t, justification)
}

func (l *Link) setText(t Type, justification string) error {
	if t != TypePrerequisite && t != TypeRelated {
		return lessonplan.Invalid("tipo de ligação inválido", lessonplan.FieldError{Field: "type", Reason: "enum"})
	}
	justification = strings.Join(strings.Fields(justification), " ")
	if justification == "" {
		return lessonplan.Invalid("escreva a justificativa", lessonplan.FieldError{Field: "justification", Reason: "required"})
	}
	if utf8.RuneCountInString(justification) > MaxJustification {
		return lessonplan.Invalid("a justificativa vai até 500 caracteres", lessonplan.FieldError{Field: "justification", Reason: "too_long"})
	}
	l.Type, l.Justification = t, justification
	return nil
}

// Review aprova ou recusa, com o texto que o revisor deixou.
func (l *Link) Review(to Status, t Type, justification, reviewer string, now time.Time) error {
	if to != StatusApproved && to != StatusRejected {
		return lessonplan.Invalid("a revisão aprova ou recusa", lessonplan.FieldError{Field: "status", Reason: "enum"})
	}
	if strings.TrimSpace(reviewer) == "" {
		return lessonplan.Invalid("a revisão precisa de um responsável", lessonplan.FieldError{Field: "reviewed_by", Reason: "required"})
	}
	if err := l.setText(t, justification); err != nil {
		return err
	}
	at := now
	l.Status, l.ReviewedBy, l.ReviewedAt, l.UpdatedAt = to, reviewer, &at, now
	l.Version++
	return nil
}

// Graph são as ligações aprovadas, para consulta.
type Graph struct {
	requires   map[string][]*Link
	dependents map[string]int
}

// NewGraph guarda só os pré-requisitos aprovados.
func NewGraph(links []*Link) *Graph {
	g := &Graph{requires: map[string][]*Link{}, dependents: map[string]int{}}
	for _, l := range links {
		if l.Status != StatusApproved || l.Type != TypePrerequisite {
			continue
		}
		g.requires[l.Skill] = append(g.requires[l.Skill], l)
		g.dependents[l.Requires]++
	}
	for _, list := range g.requires {
		sort.Slice(list, func(i, j int) bool { return list[i].Requires < list[j].Requires })
	}
	return g
}

// Requires são os pré-requisitos aprovados de uma habilidade.
func (g *Graph) Requires(code string) []*Link {
	if g == nil {
		return nil
	}
	return g.requires[Code(code)]
}

// Dependents é quantas habilidades dependem desta.
func (g *Graph) Dependents(code string) int {
	if g == nil {
		return 0
	}
	return g.dependents[Code(code)]
}

// WouldCycle diz se aprovar skill → requires fecharia uma volta: a habilidade
// acabaria sendo pré-requisito dela mesma.
func (g *Graph) WouldCycle(skill, requires string) bool {
	skill = Code(skill)
	seen := map[string]bool{}
	var reaches func(string) bool
	reaches = func(from string) bool {
		if from == skill {
			return true
		}
		if seen[from] {
			return false
		}
		seen[from] = true
		for _, l := range g.requires[from] {
			if reaches(l.Requires) {
				return true
			}
		}
		return false
	}
	return reaches(Code(requires))
}
