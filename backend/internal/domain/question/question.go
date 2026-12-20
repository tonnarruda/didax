// Package question é a questão do banco da escola.
package question

import (
	"errors"
	"strings"
	"time"
)

// Type é o formato da questão.
type Type string

const (
	// TypeMCQ é múltipla escolha.
	TypeMCQ Type = "mcq"
	// TypeOpen é discursiva.
	TypeOpen Type = "open"
	// TypeTrueFalse é verdadeiro ou falso.
	TypeTrueFalse Type = "true_false"
)

// Difficulty é a dificuldade da questão.
type Difficulty string

const (
	// DifficultyEasy é fácil.
	DifficultyEasy Difficulty = "easy"
	// DifficultyMedium é média.
	DifficultyMedium Difficulty = "medium"
	// DifficultyHard é difícil.
	DifficultyHard Difficulty = "hard"
)

// Question é uma questão do banco.
type Question struct {
	ID         string
	TenantID   string
	OwnerID    string
	Prompt     string
	Type       Type
	Choices    []string
	Answer     string
	Difficulty Difficulty
	Subject    string
	Grade      string
	SkillCodes []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Input são os dados editáveis.
type Input struct {
	Prompt     string
	Type       Type
	Choices    []string
	Answer     string
	Difficulty Difficulty
	Subject    string
	Grade      string
	SkillCodes []string
}

// Patch é uma atualização parcial.
type Patch struct {
	Prompt     *string
	Type       *Type
	Choices    *[]string
	Answer     *string
	Difficulty *Difficulty
	Subject    *string
	Grade      *string
	SkillCodes *[]string
}

// New cria a questão validada.
func New(id, tenantID, ownerID string, in Input, now time.Time) (*Question, error) {
	in = normalize(in)
	if err := validate(in); err != nil {
		return nil, err
	}
	return &Question{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Prompt: in.Prompt, Type: in.Type,
		Choices: in.Choices, Answer: in.Answer, Difficulty: in.Difficulty,
		Subject: in.Subject, Grade: in.Grade, SkillCodes: in.SkillCodes,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Update valida e aplica a alteração.
func (q *Question) Update(p Patch, now time.Time) error {
	in := Input{
		Prompt: q.Prompt, Type: q.Type, Choices: q.Choices, Answer: q.Answer,
		Difficulty: q.Difficulty, Subject: q.Subject, Grade: q.Grade, SkillCodes: q.SkillCodes,
	}
	if p.Prompt != nil {
		in.Prompt = *p.Prompt
	}
	if p.Type != nil {
		in.Type = *p.Type
	}
	if p.Choices != nil {
		in.Choices = *p.Choices
	}
	if p.Answer != nil {
		in.Answer = *p.Answer
	}
	if p.Difficulty != nil {
		in.Difficulty = *p.Difficulty
	}
	if p.Subject != nil {
		in.Subject = *p.Subject
	}
	if p.Grade != nil {
		in.Grade = *p.Grade
	}
	if p.SkillCodes != nil {
		in.SkillCodes = *p.SkillCodes
	}
	in = normalize(in)
	if err := validate(in); err != nil {
		return err
	}
	q.Prompt, q.Type, q.Choices, q.Answer = in.Prompt, in.Type, in.Choices, in.Answer
	q.Difficulty, q.Subject, q.Grade, q.SkillCodes, q.UpdatedAt = in.Difficulty, in.Subject, in.Grade, in.SkillCodes, now
	return nil
}

func normalize(in Input) Input {
	in.Prompt = strings.TrimSpace(in.Prompt)
	in.Answer = strings.TrimSpace(in.Answer)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	in.Choices = cleanList(in.Choices)
	in.SkillCodes = cleanList(in.SkillCodes)
	if in.Difficulty == "" {
		in.Difficulty = DifficultyMedium
	}
	return in
}

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, value := range in {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func validate(in Input) error {
	if in.Prompt == "" {
		return errors.New("enunciado da questão é obrigatório")
	}
	if in.Type != TypeMCQ && in.Type != TypeOpen && in.Type != TypeTrueFalse {
		return errors.New("tipo de questão inválido")
	}
	if in.Difficulty != DifficultyEasy && in.Difficulty != DifficultyMedium && in.Difficulty != DifficultyHard {
		return errors.New("dificuldade inválida")
	}
	if in.Type == TypeMCQ {
		if len(in.Choices) < 2 {
			return errors.New("múltipla escolha precisa de pelo menos duas alternativas")
		}
		if !contains(in.Choices, in.Answer) {
			return errors.New("gabarito precisa estar entre as alternativas")
		}
	}
	if in.Type == TypeTrueFalse && in.Answer != "true" && in.Answer != "false" {
		return errors.New("gabarito de verdadeiro ou falso inválido")
	}
	return nil
}

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
