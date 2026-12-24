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
	ID string
	// Slug é o endereço escolhido para a escola; vazio = sai do ID (URLSlug).
	Slug      string
	Name      string
	LegalName string
	CNPJ      string // só dígitos
	Address   Address
	Contact   Contact
	Status    Status
	// Modules são os recursos ligados (DIDAX-COM-004). nil = escola gravada
	// antes da SPEC-022 = todos. A lista lida do banco já vem no formato novo
	// (ModulesFromStored). Use HasModule.
	Modules []Module
	// ModulesVersion sobe a cada troca de módulos pelo backoffice: duas abas
	// abertas não se sobrescrevem (MD-40).
	ModulesVersion int
	// TeacherLimit é o máximo de professores do plano; 0 = sem limite
	// (SPEC-022 LP-01).
	TeacherLimit int
	// FluencyLimit é quantos professores têm o Letramento; 0 = todos os
	// professores da escola (como antes do limite existir).
	FluencyLimit int
	// FluencyTeachers são os professores com Letramento, escolhidos pela
	// direção, pela coordenação ou pela equipe Didax. Só vale com limite.
	FluencyTeachers []string
	// LiteracyWriting é a feature flag da Produção Textual do Letramento
	// (SPEC-023 D-07): a equipe Didax liga escola por escola, e só com o
	// módulo contratado. Ver LiteracyWritingOn.
	LiteracyWriting bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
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
		Modules:   CoreModules(), // MD-05: escola nova nasce no Core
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
	if s.TeacherLimit < 0 || s.TeacherLimit > MaxTeacherLimit {
		return lessonplan.Invalid("o limite de professores deve ficar entre 0 (sem limite) e 100.000",
			lessonplan.FieldError{Field: "teacher_limit", Reason: "out_of_range"})
	}
	for _, m := range s.Modules {
		if !m.Valid() {
			return lessonplan.Invalid("módulo desconhecido: "+string(m),
				lessonplan.FieldError{Field: "modules", Reason: "invalid"})
		}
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
