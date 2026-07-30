// Package question contém as regras do banco de questões.
package question

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Type identifica o formato da questão.
type Type string

const (
	// TypeMCQ representa uma questão de múltipla escolha.
	TypeMCQ Type = "mcq"
	// TypeOpen representa uma questão aberta.
	TypeOpen Type = "open"
	// TypeTrueFalse representa uma questão de verdadeiro ou falso.
	TypeTrueFalse Type = "true_false"
)

// Difficulty identifica a dificuldade da questão.
type Difficulty string

const (
	// DifficultyEasy representa dificuldade fácil.
	DifficultyEasy Difficulty = "easy"
	// DifficultyMedium representa dificuldade média.
	DifficultyMedium Difficulty = "medium"
	// DifficultyHard representa dificuldade difícil.
	DifficultyHard Difficulty = "hard"
)

// Question representa uma questão do professor.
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
	Tags       []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Input contém os dados editáveis de uma questão.
type Input struct {
	Prompt     string
	Type       Type
	Choices    []string
	Answer     string
	Difficulty Difficulty
	Subject    string
	Grade      string
	SkillCodes []string
	Tags       []string
}

// Patch contém uma atualização parcial.
type Patch struct {
	Prompt     *string
	Type       *Type
	Choices    *[]string
	Answer     *string
	Difficulty *Difficulty
	Subject    *string
	Grade      *string
	SkillCodes *[]string
	Tags       *[]string
}

// New cria uma questão validada.
func New(id, tenantID, ownerID string, in Input, now time.Time) (*Question, error) {
	in = normalize(in)
	if err := validate(in); err != nil {
		return nil, err
	}
	return &Question{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Prompt: in.Prompt, Type: in.Type,
		Choices: in.Choices, Answer: in.Answer, Difficulty: in.Difficulty,
		Subject: in.Subject, Grade: in.Grade, SkillCodes: in.SkillCodes, Tags: in.Tags,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Update valida e aplica uma atualização parcial.
func (q *Question) Update(p Patch, now time.Time) error {
	in := Input{
		Prompt: q.Prompt, Type: q.Type, Choices: q.Choices, Answer: q.Answer,
		Difficulty: q.Difficulty, Subject: q.Subject, Grade: q.Grade,
		SkillCodes: q.SkillCodes, Tags: q.Tags,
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
	if p.Tags != nil {
		in.Tags = *p.Tags
	}
	in = normalize(in)
	if err := validate(in); err != nil {
		return err
	}
	q.Prompt, q.Type, q.Choices, q.Answer = in.Prompt, in.Type, in.Choices, in.Answer
	q.Difficulty, q.Subject, q.Grade = in.Difficulty, in.Subject, in.Grade
	q.SkillCodes, q.Tags, q.UpdatedAt = in.SkillCodes, in.Tags, now
	return nil
}

func normalize(in Input) Input {
	in.Prompt = strings.TrimSpace(in.Prompt)
	in.Answer = strings.TrimSpace(in.Answer)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	in.Choices = normalizeList(in.Choices)
	in.SkillCodes = normalizeList(in.SkillCodes)
	in.Tags = normalizeList(in.Tags)
	return in
}

func normalizeList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, value := range in {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func validate(in Input) error {
	fields := make([]lessonplan.FieldError, 0)
	if in.Prompt == "" {
		fields = append(fields, lessonplan.FieldError{Field: "prompt", Reason: "required"})
	}
	if in.Type != TypeMCQ && in.Type != TypeOpen && in.Type != TypeTrueFalse {
		fields = append(fields, lessonplan.FieldError{Field: "type", Reason: "invalid"})
	}
	if in.Difficulty != DifficultyEasy && in.Difficulty != DifficultyMedium && in.Difficulty != DifficultyHard {
		fields = append(fields, lessonplan.FieldError{Field: "difficulty", Reason: "invalid"})
	}
	if in.Type == TypeMCQ {
		if len(in.Choices) < 2 {
			fields = append(fields, lessonplan.FieldError{Field: "choices", Reason: "min_2"})
		}
		if in.Answer == "" || !contains(in.Choices, in.Answer) {
			fields = append(fields, lessonplan.FieldError{Field: "answer", Reason: "not_in_choices"})
		}
	}
	if in.Type == TypeTrueFalse && in.Answer != "true" && in.Answer != "false" {
		fields = append(fields, lessonplan.FieldError{Field: "answer", Reason: "invalid"})
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("questão inválida", fields...)
	}
	return nil
}

func contains(values []string, value string) bool {
	for _, current := range values {
		if current == value {
			return true
		}
	}
	return false
}
