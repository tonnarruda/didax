// Package calevent contém os eventos do calendário.
package calevent

import (
	"errors"
	"strings"
	"time"
)

// Kind identifica o tipo de evento.
type Kind string

const (
	// KindClass representa uma aula.
	KindClass Kind = "aula"
	// KindAssessment representa uma avaliação.
	KindAssessment Kind = "avaliacao"
	// KindDelivery representa uma entrega.
	KindDelivery Kind = "entrega"
	// KindMeeting representa uma reunião.
	KindMeeting Kind = "reuniao"
)

// Event representa um compromisso no calendário.
type Event struct {
	ID        string
	TenantID  string
	OwnerID   string
	Title     string
	Kind      Kind
	StartsAt  time.Time
	EndsAt    time.Time
	ClassID   string
	RefType   string
	RefID     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Patch contém os campos alteráveis de um evento.
type Patch struct {
	Title    *string
	Kind     *Kind
	StartsAt *time.Time
	EndsAt   *time.Time
	ClassID  *string
	RefType  *string
	RefID    *string
}

// New cria e valida um evento.
func New(id, tenantID, ownerID, title string, kind Kind, startsAt, endsAt time.Time, classID, refType, refID string, now time.Time) (*Event, error) {
	e := &Event{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Title: strings.TrimSpace(title),
		Kind: kind, StartsAt: startsAt, EndsAt: endsAt, ClassID: strings.TrimSpace(classID),
		RefType: strings.TrimSpace(refType), RefID: strings.TrimSpace(refID),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := e.validate(); err != nil {
		return nil, err
	}
	return e, nil
}

// Update valida e aplica uma atualização parcial.
func (e *Event) Update(p Patch, now time.Time) error {
	next := *e
	if p.Title != nil {
		next.Title = strings.TrimSpace(*p.Title)
	}
	if p.Kind != nil {
		next.Kind = *p.Kind
	}
	if p.StartsAt != nil {
		next.StartsAt = *p.StartsAt
	}
	if p.EndsAt != nil {
		next.EndsAt = *p.EndsAt
	}
	if p.ClassID != nil {
		next.ClassID = strings.TrimSpace(*p.ClassID)
	}
	if p.RefType != nil {
		next.RefType = strings.TrimSpace(*p.RefType)
	}
	if p.RefID != nil {
		next.RefID = strings.TrimSpace(*p.RefID)
	}
	if err := next.validate(); err != nil {
		return err
	}
	next.UpdatedAt = now
	*e = next
	return nil
}

func (e *Event) validate() error {
	if e.Title == "" {
		return errors.New("título do evento é obrigatório")
	}
	if !e.Kind.valid() {
		return errors.New("tipo de evento inválido")
	}
	if e.StartsAt.IsZero() {
		return errors.New("início do evento é obrigatório")
	}
	if e.EndsAt.IsZero() || !e.EndsAt.After(e.StartsAt) {
		return errors.New("o fim precisa ser depois do início")
	}
	return nil
}

func (k Kind) valid() bool {
	return k == KindClass || k == KindAssessment || k == KindDelivery || k == KindMeeting
}
