// Package student é o cadastro do aluno e a matrícula na turma.
package student

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

const (
	minNameLen = 2
	maxNameLen = 120
	maxCodeLen = 40
)

// Status é a situação do aluno na escola.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
)

// Student é o aluno da escola.
type Student struct {
	ID               string
	TenantID         string
	Name             string
	RegistrationCode string
	Email            string
	Status           Status
	UserID           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Input são os campos do cadastro.
type Input struct {
	Name             string
	RegistrationCode string
	Email            string
}

// New cria o aluno ativo.
func New(id, tenantID string, in Input, now time.Time) (*Student, error) {
	s := &Student{ID: id, TenantID: tenantID, Status: StatusActive, CreatedAt: now}
	if err := s.Apply(in, now); err != nil {
		return nil, err
	}
	return s, nil
}

// Apply valida e grava o cadastro.
func (s *Student) Apply(in Input, now time.Time) error {
	name := strings.Join(strings.Fields(in.Name), " ")
	code := strings.TrimSpace(in.RegistrationCode)
	email := identity.NormalizeEmail(in.Email)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return errors.New("nome do aluno é obrigatório")
	case n < minNameLen:
		return errors.New("nome do aluno muito curto")
	case n > maxNameLen:
		return errors.New("nome do aluno muito longo")
	}
	if utf8.RuneCountInString(code) > maxCodeLen {
		return errors.New("código de matrícula muito longo")
	}
	if email != "" && (!strings.Contains(email, "@") || strings.ContainsAny(email, " ")) {
		return errors.New("e-mail inválido")
	}
	s.Name, s.RegistrationCode, s.Email, s.UpdatedAt = name, code, email, now
	return nil
}

// IsActive diz se o aluno está na escola.
func (s Student) IsActive() bool { return s.Status != StatusInactive }

// EnrollmentStatus é a situação da matrícula.
type EnrollmentStatus string

const (
	EnrollmentActive EnrollmentStatus = "active"
	EnrollmentEnded  EnrollmentStatus = "ended"
)

// EndReason é o motivo do encerramento.
type EndReason string

const (
	ReasonTransferred EndReason = "transferred"
	ReasonLeftSchool  EndReason = "left_school"
	ReasonYearClosed  EndReason = "year_closed"
	ReasonCorrection  EndReason = "correction"
)

// Enrollment liga o aluno a uma turma num ano letivo.
type Enrollment struct {
	ID         string
	TenantID   string
	StudentID  string
	ClassID    string
	SchoolYear int
	Status     EnrollmentStatus
	StartedAt  time.Time
	EndedAt    time.Time
	EndReason  EndReason
}

// IsActive diz se a matrícula vale.
func (e Enrollment) IsActive() bool { return e.Status == EnrollmentActive }

// End encerra a matrícula.
func (e *Enrollment) End(reason EndReason, now time.Time) error {
	switch reason {
	case ReasonTransferred, ReasonLeftSchool, ReasonYearClosed, ReasonCorrection:
	default:
		return errors.New("motivo inválido")
	}
	if !e.IsActive() {
		return errors.New("a matrícula já está encerrada")
	}
	e.Status, e.EndReason, e.EndedAt = EnrollmentEnded, reason, now
	return nil
}

// ValidReason diz se o motivo é conhecido.
func ValidReason(reason EndReason) bool {
	switch reason {
	case ReasonTransferred, ReasonLeftSchool, ReasonYearClosed, ReasonCorrection:
		return true
	default:
		return false
	}
}
