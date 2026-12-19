// Package gradebook guarda o fechamento de período e a foto do boletim
// (SPEC-017 BL-07, BL-08).
package gradebook

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Status do período de uma turma.
type Status string

const (
	// StatusOpen aceita lançamentos.
	StatusOpen Status = "open"
	// StatusClosed congela notas e chamada do período.
	StatusClosed Status = "closed"
)

// Reopen registra uma reabertura feita pela coordenação.
type Reopen struct {
	By     string
	ByName string
	At     time.Time
	Reason string
}

// Closure é o estado de fechamento de uma disciplina da turma em um período
// (por disciplina desde a F1-02).
type Closure struct {
	TenantID     string
	ClassID      string
	Subject      string
	PeriodID     string
	Status       Status
	ClosedBy     string
	ClosedByName string
	ClosedAt     *time.Time
	// Version sobe a cada fechamento; a foto vigente é a desta versão.
	Version   int
	Reopens   []Reopen
	UpdatedAt time.Time
}

// IsClosed indica se o período está fechado.
func (c *Closure) IsClosed() bool { return c != nil && c.Status == StatusClosed }

// Close fecha o período e devolve a nova versão.
func (c *Closure) Close(by, byName string, now time.Time) error {
	if c.IsClosed() {
		return lessonplan.Conflict("o período já está fechado")
	}
	c.Status, c.ClosedBy, c.ClosedByName = StatusClosed, by, byName
	at := now
	c.ClosedAt = &at
	c.Version++
	c.UpdatedAt = now
	return nil
}

// MinReasonLen é o tamanho mínimo do motivo de reabertura.
const MinReasonLen = 10

// ReopenPeriod reabre com motivo obrigatório (BL-08).
func (c *Closure) ReopenPeriod(by, byName, reason string, now time.Time) error {
	if !c.IsClosed() {
		return lessonplan.Conflict("o período não está fechado")
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) < MinReasonLen {
		return lessonplan.Invalid("explique o motivo da reabertura (mínimo de 10 caracteres)",
			lessonplan.FieldError{Field: "reason", Reason: "too_short"})
	}
	c.Reopens = append(c.Reopens, Reopen{By: by, ByName: byName, At: now, Reason: reason})
	c.Status = StatusOpen
	c.UpdatedAt = now
	return nil
}

// ResultItem é uma avaliação na foto do aluno.
type ResultItem struct {
	AssessmentID string
	Title        string
	Kind         string
	Counts       bool
	Weight       float64
	// Score nulo: sem nota corrigida (fora da média).
	Score *float64
}

// StudentResult é a foto do aluno no fechamento (BL-07).
type StudentResult struct {
	TenantID    string
	ClassID     string
	Subject     string
	PeriodID    string
	StudentID   string
	StudentName string
	Average     *float64
	Attendance  *float64
	Present     int
	Sessions    int
	Items       []ResultItem
	Version     int
	ClosedAt    time.Time
}
