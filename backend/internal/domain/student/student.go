// Package student é o cadastro único do aluno na escola e a matrícula que o
// liga a uma turma num ano letivo (SPEC-025 AL, MT). O aluno é registro da
// escola: matricular, transferir ou passar de ano nunca cria outro registro.
package student

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Limites do cadastro (AL-01).
const (
	MinNameLen  = 2
	MaxNameLen  = 120
	MaxCodeLen  = 40
	MaxEmailLen = 254
)

// Status do aluno na escola.
type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
)

// Student é o aluno da escola (AL-01). ID é o mesmo da conta de acesso, quando
// ela existe (D1): é por ele que chamada, notas e avaliações o reconhecem.
type Student struct {
	ID               string
	TenantID         string
	Name             string
	RegistrationCode string
	Email            string
	Status           Status
	// UserID é a conta de acesso do aluno; vazio enquanto não há acesso.
	UserID    string
	CreatedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Input são os campos editáveis do cadastro.
type Input struct {
	Name             string
	RegistrationCode string
	Email            string
}

// Key normaliza texto para comparar sem diferença de caixa, acento e espaços
// repetidos: "  Ana  Júlia" e "ana julia" dão a mesma chave.
func Key(s string) string {
	return strings.Join(strings.Fields(identity.FoldAccents(strings.ToLower(s))), " ")
}

// NameKey é a chave do nome, para a busca e o aviso de homônimo (AL-03).
func (s Student) NameKey() string { return Key(s.Name) }

// CodeKey é a chave do código de matrícula, única na escola (AL-02).
func (s Student) CodeKey() string { return Key(s.RegistrationCode) }

// IsActive diz se o aluno está ativo na escola.
func (s Student) IsActive() bool { return s.Status != StatusInactive }

// Apply valida e aplica os campos do cadastro.
func (s *Student) Apply(in Input, now time.Time) error {
	name := strings.Join(strings.Fields(in.Name), " ")
	code := strings.TrimSpace(in.RegistrationCode)
	email := identity.NormalizeEmail(in.Email)
	var fe []lessonplan.FieldError
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		fe = append(fe, lessonplan.FieldError{Field: "name", Reason: "required"})
	case n < MinNameLen:
		fe = append(fe, lessonplan.FieldError{Field: "name", Reason: "too_short"})
	case n > MaxNameLen:
		fe = append(fe, lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	if utf8.RuneCountInString(code) > MaxCodeLen {
		fe = append(fe, lessonplan.FieldError{Field: "registration_code", Reason: "too_long"})
	}
	if utf8.RuneCountInString(email) > MaxEmailLen {
		fe = append(fe, lessonplan.FieldError{Field: "email", Reason: "too_long"})
	} else if email != "" && (!strings.Contains(email, "@") || strings.ContainsAny(email, " ")) {
		fe = append(fe, lessonplan.FieldError{Field: "email", Reason: "invalid"})
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira os dados do aluno", fe...)
	}
	s.Name, s.RegistrationCode, s.Email, s.UpdatedAt = name, code, email, now
	return nil
}

// New cria o aluno ativo.
func New(id, tenantID, createdBy string, in Input, now time.Time) (*Student, error) {
	s := &Student{ID: id, TenantID: tenantID, Status: StatusActive, CreatedBy: createdBy, CreatedAt: now}
	if err := s.Apply(in, now); err != nil {
		return nil, err
	}
	return s, nil
}

// EnrollmentStatus é a situação da matrícula.
type EnrollmentStatus string

const (
	EnrollmentActive EnrollmentStatus = "active"
	EnrollmentEnded  EnrollmentStatus = "ended"
)

// EndReason é por que a matrícula foi encerrada (MT-05).
type EndReason string

const (
	ReasonTransferred EndReason = "transferred"
	ReasonLeftSchool  EndReason = "left_school"
	ReasonYearClosed  EndReason = "year_closed"
	ReasonCorrection  EndReason = "correction"
)

// ValidReason diz se o motivo é um dos quatro.
func ValidReason(r EndReason) bool {
	switch r {
	case ReasonTransferred, ReasonLeftSchool, ReasonYearClosed, ReasonCorrection:
		return true
	}
	return false
}

// Enrollment liga um aluno a uma turma num ano letivo (MT-01). Um aluno tem no
// máximo uma matrícula ativa por ano (MT-02, garantido por índice).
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
	CreatedBy  string
	EndedBy    string
}

// IsActive diz se a matrícula está valendo.
func (e Enrollment) IsActive() bool { return e.Status == EnrollmentActive }

// CountsForClass diz se o aluno aparece na turma: matrícula ativa, ou
// encerrada com o fim do ano letivo (o histórico da turma). Transferido, saída
// e correção somem da lista da turma.
func (e Enrollment) CountsForClass() bool {
	return e.IsActive() || e.EndReason == ReasonYearClosed
}

// End encerra a matrícula, sem apagar.
func (e *Enrollment) End(reason EndReason, by string, now time.Time) error {
	if !ValidReason(reason) {
		return lessonplan.Invalid("motivo inválido", lessonplan.FieldError{Field: "reason", Reason: "invalid"})
	}
	if !e.IsActive() {
		return lessonplan.Conflict("a matrícula já está encerrada")
	}
	e.Status, e.EndReason, e.EndedBy, e.EndedAt = EnrollmentEnded, reason, by, now
	return nil
}
