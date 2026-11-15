// Package school descreve a escola (tenant) cadastrada pelo operador Didax (SPEC-015 §4.1).
package school

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status é o estado da escola.
type Status string

const (
	// StatusActive permite login dos usuários da escola.
	StatusActive Status = "active"
	// StatusSuspended bloqueia login e refresh (SC-03).
	StatusSuspended Status = "suspended"
)

// Valid indica se o status é conhecido.
func (s Status) Valid() bool {
	return s == StatusActive || s == StatusSuspended
}

const maxNameLen = 120

var idPattern = regexp.MustCompile(`^sch_[a-z0-9_-]{1,44}$`)

// School é uma escola do piloto.
type School struct {
	ID        string
	Name      string
	LegalName string
	CNPJ      string // só dígitos
	Address   Address
	Contact   Contact
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ValidID confere o formato do ID da escola (SC-01).
func ValidID(id string) bool {
	return idPattern.MatchString(id)
}

// New cria uma escola ativa (SC-01).
func New(id, name string, now time.Time) (*School, error) {
	s := &School{
		ID:        strings.TrimSpace(id),
		Name:      strings.TrimSpace(name),
		Status:    StatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// Validate verifica o registro.
func (s School) Validate() error {
	if !ValidID(s.ID) {
		return lessonplan.Invalid("ID da escola inválido: use sch_ seguido de letras minúsculas, números, _ ou -",
			lessonplan.FieldError{Field: "id", Reason: "invalid"})
	}
	if s.Name == "" {
		return lessonplan.Invalid("nome da escola é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(s.Name) > maxNameLen {
		return lessonplan.Invalid("nome da escola muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	if !s.Status.Valid() {
		return lessonplan.Invalid("status da escola inválido",
			lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	return nil
}

// SetStatus muda o status (SC-02).
func (s *School) SetStatus(status Status, now time.Time) error {
	if !status.Valid() {
		return lessonplan.Invalid("status da escola inválido",
			lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	s.Status = status
	s.UpdatedAt = now
	return nil
}

// Active indica se a escola permite acesso.
func (s School) Active() bool {
	return s.Status == StatusActive
}
