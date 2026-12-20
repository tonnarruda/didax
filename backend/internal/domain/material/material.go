// Package material é o material didático da escola.
package material

import (
	"errors"
	"strings"
	"time"
)

// Type é o formato do material.
type Type string

const (
	// TypeSlides é apresentação.
	TypeSlides Type = "slides"
	// TypeWorksheet é folha de atividades.
	TypeWorksheet Type = "worksheet"
	// TypeOther é outro material.
	TypeOther Type = "other"
)

// Status é a situação do material.
type Status string

const (
	// StatusDraft é rascunho.
	StatusDraft Status = "draft"
	// StatusPublished é publicado para a turma.
	StatusPublished Status = "published"
)

// Origin diz como o material nasceu.
type Origin string

const (
	// OriginManual é criação manual.
	OriginManual Origin = "manual"
	// OriginAI é geração com IA.
	OriginAI Origin = "ai"
	// OriginPlan é criação a partir de um plano.
	OriginPlan Origin = "plan"
)

// SlideItem é um bloco numerado ou um lado da comparação.
type SlideItem struct {
	Label string
	Text  string
}

// Slide é uma página da apresentação. Notes é a fala do professor.
type Slide struct {
	Layout  string
	Kicker  string
	Title   string
	Bullets []string
	Items   []SlideItem
	Quote   string
	Source  string
	Answer  int
	Notes   string
}

// Material é o recurso didático da escola.
type Material struct {
	ID           string
	TenantID     string
	OwnerID      string
	Title        string
	Type         Type
	Subject      string
	Grade        string
	ClassIDs     []string
	Status       Status
	Origin       Origin
	SourcePlanID string
	Outline      []string
	Body         string
	Slides       []Slide
	Theme        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Input são os dados editáveis.
type Input struct {
	Title        string
	Type         Type
	Subject      string
	Grade        string
	ClassIDs     []string
	SourcePlanID string
	Outline      []string
	Body         string
	Slides       []Slide
	Theme        string
}

// Patch é uma atualização parcial.
type Patch struct {
	Title    *string
	Type     *Type
	Subject  *string
	Grade    *string
	ClassIDs *[]string
	Outline  *[]string
	Body     *string
	Slides   *[]Slide
	Theme    *string
}

// Export é o material pronto para arquivo.
type Export struct {
	Title   string
	Subject string
	Grade   string
	HTML    string
}

// New cria o material em rascunho.
func New(id, tenantID, ownerID string, in Input, origin Origin, now time.Time) (*Material, error) {
	in = normalize(in)
	if err := validate(in); err != nil {
		return nil, err
	}
	if origin == "" {
		origin = OriginManual
	}
	return &Material{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Title: in.Title, Type: in.Type,
		Subject: in.Subject, Grade: in.Grade, ClassIDs: in.ClassIDs, Status: StatusDraft, Origin: origin,
		SourcePlanID: in.SourcePlanID, Outline: in.Outline, Body: in.Body, Slides: in.Slides, Theme: in.Theme,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Update altera o material.
func (m *Material) Update(p Patch, now time.Time) error {
	in := Input{
		Title: m.Title, Type: m.Type, Subject: m.Subject, Grade: m.Grade, ClassIDs: m.ClassIDs,
		SourcePlanID: m.SourcePlanID, Outline: m.Outline, Body: m.Body, Slides: m.Slides, Theme: m.Theme,
	}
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
	if p.Slides != nil {
		in.Slides = *p.Slides
	}
	if p.Theme != nil {
		in.Theme = *p.Theme
	}
	in = normalize(in)
	if err := validate(in); err != nil {
		return err
	}
	m.Title, m.Type, m.Subject, m.Grade = in.Title, in.Type, in.Subject, in.Grade
	m.ClassIDs, m.Outline, m.Body, m.Slides, m.Theme, m.UpdatedAt = in.ClassIDs, in.Outline, in.Body, in.Slides, in.Theme, now
	return nil
}

// Publish libera o material para a turma.
func (m *Material) Publish(now time.Time) error {
	if m.Status != StatusDraft {
		return errors.New("somente rascunho pode ser publicado")
	}
	if len(m.ClassIDs) == 0 {
		return errors.New("material sem turma não pode ser publicado")
	}
	if strings.TrimSpace(m.Body) == "" && len(m.Slides) == 0 {
		return errors.New("material sem conteúdo não pode ser publicado")
	}
	m.Status = StatusPublished
	m.UpdatedAt = now
	return nil
}

// StudentView devolve o material sem a fala do professor.
func (m Material) StudentView() Material {
	out := m
	out.SourcePlanID = ""
	out.Outline = nil
	out.Slides = make([]Slide, len(m.Slides))
	for i, slide := range m.Slides {
		slide.Notes = ""
		slide.Bullets = append([]string(nil), slide.Bullets...)
		slide.Items = append([]SlideItem(nil), slide.Items...)
		out.Slides[i] = slide
	}
	return out
}

func normalize(in Input) Input {
	in.Title = strings.TrimSpace(in.Title)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	in.SourcePlanID = strings.TrimSpace(in.SourcePlanID)
	in.Body = strings.TrimSpace(in.Body)
	in.Theme = strings.TrimSpace(in.Theme)
	if in.Theme == "" {
		in.Theme = "classico"
	}
	in.ClassIDs = cleanList(in.ClassIDs)
	in.Outline = cleanList(in.Outline)
	in.Slides = cleanSlides(in.Slides)
	if in.Type == "" {
		in.Type = TypeWorksheet
	}
	if len(in.Slides) > 0 {
		in.Body = slidesText(in.Slides)
		if in.Type != TypeSlides {
			in.Type = TypeSlides
		}
	}
	return in
}

func validate(in Input) error {
	if in.Title == "" {
		return errors.New("título do material é obrigatório")
	}
	if in.Type != TypeSlides && in.Type != TypeWorksheet && in.Type != TypeOther {
		return errors.New("tipo de material inválido")
	}
	return nil
}

func cleanSlides(slides []Slide) []Slide {
	out := make([]Slide, 0, len(slides))
	for _, slide := range slides {
		slide.Layout = strings.TrimSpace(slide.Layout)
		if slide.Layout == "" {
			slide.Layout = "bullets"
		}
		slide.Kicker = strings.TrimSpace(slide.Kicker)
		slide.Title = strings.TrimSpace(slide.Title)
		slide.Quote = strings.TrimSpace(slide.Quote)
		slide.Source = strings.TrimSpace(slide.Source)
		slide.Notes = strings.TrimSpace(slide.Notes)
		slide.Bullets = cleanList(slide.Bullets)
		slide.Items = cleanItems(slide.Items)
		if slide.Title == "" && len(slide.Bullets) == 0 && len(slide.Items) == 0 && slide.Quote == "" && slide.Notes == "" {
			continue
		}
		out = append(out, slide)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func slidesText(slides []Slide) string {
	blocks := make([]string, 0, len(slides))
	for _, slide := range slides {
		lines := make([]string, 0, len(slide.Bullets)+1)
		if slide.Title != "" {
			lines = append(lines, slide.Title)
		}
		for _, bullet := range slide.Bullets {
			lines = append(lines, "- "+bullet)
		}
		for _, item := range slide.Items {
			text := strings.TrimSpace(strings.Join([]string{item.Label, item.Text}, ": "))
			if text != ":" && text != "" {
				lines = append(lines, "- "+strings.Trim(text, ": "))
			}
		}
		if slide.Quote != "" {
			lines = append(lines, slide.Quote)
		}
		if len(lines) > 0 {
			blocks = append(blocks, strings.Join(lines, "\n"))
		}
	}
	return strings.Join(blocks, "\n\n")
}

func cleanItems(in []SlideItem) []SlideItem {
	out := make([]SlideItem, 0, len(in))
	for _, item := range in {
		item.Label = strings.TrimSpace(item.Label)
		item.Text = strings.TrimSpace(item.Text)
		if item.Label == "" && item.Text == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func cleanList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, value := range in {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}
