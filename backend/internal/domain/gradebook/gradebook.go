// Package gradebook guarda o fechamento do diário de notas.
package gradebook

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Status do período de uma disciplina.
type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

// MinReasonLen é o mínimo do motivo de reabertura.
const MinReasonLen = 10

// Reopen registra uma reabertura.
type Reopen struct {
	By     string
	ByName string
	At     time.Time
	Reason string
}

// Closure é o fechamento de uma disciplina da turma no período.
type Closure struct {
	TenantID     string
	ClassID      string
	Subject      string
	PeriodID     string
	Status       Status
	ClosedBy     string
	ClosedByName string
	ClosedAt     *time.Time
	Reopens      []Reopen
	UpdatedAt    time.Time
}

// IsClosed diz se o período está fechado.
func (c *Closure) IsClosed() bool { return c != nil && c.Status == StatusClosed }

// Close fecha o período.
func (c *Closure) Close(by, byName string, now time.Time) error {
	if c.IsClosed() {
		return errors.New("o período já está fechado")
	}
	c.Status, c.ClosedBy, c.ClosedByName = StatusClosed, by, byName
	at := now
	c.ClosedAt = &at
	c.UpdatedAt = now
	return nil
}

// ReopenPeriod reabre com motivo.
func (c *Closure) ReopenPeriod(by, byName, reason string, now time.Time) error {
	if !c.IsClosed() {
		return errors.New("o período não está fechado")
	}
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) < MinReasonLen {
		return errors.New("explique o motivo da reabertura (mínimo de 10 caracteres)")
	}
	c.Reopens = append(c.Reopens, Reopen{By: by, ByName: byName, At: now, Reason: reason})
	c.Status = StatusOpen
	c.UpdatedAt = now
	return nil
}
