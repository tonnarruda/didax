// Package material contém as regras de materiais didáticos.
package material

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Type identifica o formato do material.
type Type string

const (
	TypeSlides    Type = "slides"
	TypeWorksheet Type = "worksheet"
	TypeOther     Type = "other"
)

// Status identifica o estado do material.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
	StatusArchived  Status = "archived"
)

// Origin identifica como o material foi criado.
type Origin string

const (
	OriginManual    Origin = "manual"
	OriginAI        Origin = "ai"
	OriginDuplicate Origin = "duplicate"
)

// Material representa um material didático.
type Material struct {
	ID, TenantID, OwnerID string
	Title                 string
	Type                  Type
	Subject, Grade        string
	ClassIDs              []string
	Status                Status
	Origin                Origin
	SourcePlanID          string
	IdempotencyKey        string
	Outline               []string
	Body                  string
	CreatedAt, UpdatedAt  time.Time
}

// Input contém os dados editáveis de um material.
type Input struct {
	Title, Subject, Grade, SourcePlanID, Body, IdempotencyKey string
	Type                                                      Type
	ClassIDs, Outline                                         []string
}

// Patch contém uma atualização parcial.
type Patch struct {
	Title, Subject, Grade, Body *string
	Type                        *Type
	ClassIDs, Outline           *[]string
	Status                      *Status
}

// New cria um material validado.
func New(id, tenantID, ownerID string, in Input, origin Origin, now time.Time) (*Material, error) {
	in = normalize(in)
	if err := validate(in, origin); err != nil {
		return nil, err
	}
	return &Material{ID: id, TenantID: tenantID, OwnerID: ownerID, Title: in.Title, Type: in.Type,
		Subject: in.Subject, Grade: in.Grade, ClassIDs: in.ClassIDs, Status: StatusDraft, Origin: origin,
		SourcePlanID: in.SourcePlanID, IdempotencyKey: strings.TrimSpace(in.IdempotencyKey),
		Outline: in.Outline, Body: in.Body, CreatedAt: now, UpdatedAt: now}, nil
}

// Update valida e aplica uma atualização parcial.
func (m *Material) Update(p Patch, now time.Time) error {
	in := Input{Title: m.Title, Type: m.Type, Subject: m.Subject, Grade: m.Grade, ClassIDs: m.ClassIDs, SourcePlanID: m.SourcePlanID, Outline: m.Outline, Body: m.Body}
	if p.Title != nil {
		in.Title = *p.Title
	}
	if p.Type != nil {
		in.Type = *p.Type
	}
	if p.Subject != nil {
		in.Subject = *p.Subject
	}
	if p.Grade != nil {
		in.Grade = *p.Grade
	}
	if p.ClassIDs != nil {
		in.ClassIDs = *p.ClassIDs
	}
	if p.Outline != nil {
		in.Outline = *p.Outline
	}
	if p.Body != nil {
		in.Body = *p.Body
	}
	in = normalize(in)
	if err := validate(in, m.Origin); err != nil {
		return err
	}
	status := m.Status
	if p.Status != nil {
		status = *p.Status
		if !status.valid() {
			return lessonplan.Invalid("status inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
		}
	}
	m.Title, m.Type, m.Subject, m.Grade, m.ClassIDs = in.Title, in.Type, in.Subject, in.Grade, in.ClassIDs
	m.Outline, m.Body, m.Status, m.UpdatedAt = in.Outline, in.Body, status, now
	return nil
}

// Publish publica um material em rascunho.
func (m *Material) Publish(now time.Time) error {
	if m.Status != StatusDraft {
		return lessonplan.Conflict("somente materiais em rascunho podem ser publicados")
	}
	m.Status, m.UpdatedAt = StatusPublished, now
	return nil
}

func normalize(in Input) Input {
	in.Title, in.Subject, in.Grade = strings.TrimSpace(in.Title), strings.TrimSpace(in.Subject), strings.TrimSpace(in.Grade)
	in.SourcePlanID, in.Body = strings.TrimSpace(in.SourcePlanID), strings.TrimSpace(in.Body)
	in.ClassIDs, in.Outline = clean(in.ClassIDs), clean(in.Outline)
	return in
}

func validate(in Input, origin Origin) error {
	var fields []lessonplan.FieldError
	if in.Title == "" {
		fields = append(fields, lessonplan.FieldError{Field: "title", Reason: "required"})
	}
	if in.Type != TypeSlides && in.Type != TypeWorksheet && in.Type != TypeOther {
		fields = append(fields, lessonplan.FieldError{Field: "type", Reason: "invalid"})
	}
	if origin != OriginManual && origin != OriginAI && origin != OriginDuplicate {
		fields = append(fields, lessonplan.FieldError{Field: "origin", Reason: "invalid"})
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("material inválido", fields...)
	}
	return nil
}

func (s Status) valid() bool { return s == StatusDraft || s == StatusPublished || s == StatusArchived }
func clean(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}
