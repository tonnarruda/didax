// Package calevent contém os eventos do calendário.
package calevent

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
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

// RefLessonPlan é o RefType de uma aula ligada a um plano de aula (P1.1).
const RefLessonPlan = "lesson_plan"

// SchoolZone é o fuso das datas letivas (horário de Brasília, sem horário de
// verão desde 2019).
var SchoolZone = time.FixedZone("America/Sao_Paulo", -3*60*60)

// Event representa um compromisso no calendário.
type Event struct {
	ID       string    `json:"id"`
	TenantID string    `json:"-"`
	OwnerID  string    `json:"-"`
	Title    string    `json:"title"`
	Kind     Kind      `json:"kind"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	ClassID  string    `json:"class_id,omitempty"`
	RefType  string    `json:"ref_type,omitempty"`
	RefID    string    `json:"ref_id,omitempty"`
	// Record é o registro pós-aula (P3.1); nil até o professor registrar.
	Record    *LessonRecord `json:"record,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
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
	var fields []lessonplan.FieldError
	if e.Title == "" {
		fields = append(fields, lessonplan.FieldError{Field: "title", Reason: "required"})
	}
	if !e.Kind.valid() {
		fields = append(fields, lessonplan.FieldError{Field: "kind", Reason: "invalid"})
	}
	if e.StartsAt.IsZero() {
		fields = append(fields, lessonplan.FieldError{Field: "starts_at", Reason: "required"})
	}
	if e.EndsAt.IsZero() || !e.EndsAt.After(e.StartsAt) {
		fields = append(fields, lessonplan.FieldError{Field: "ends_at", Reason: "must_be_after_starts_at"})
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("evento inválido", fields...)
	}
	return nil
}

func (k Kind) valid() bool {
	return k == KindClass || k == KindAssessment || k == KindDelivery || k == KindMeeting
}
