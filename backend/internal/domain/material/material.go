// Package material contém as regras de materiais didáticos.
package material

import (
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"strconv"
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

// MaxSlides limita o tamanho de uma apresentação (MAT-S3).
const MaxSlides = 60

// MaxSlideItems limita os blocos de um slide de cards ou de comparação.
const MaxSlideItems = 6

// Layout define como um slide é desenhado. Vazio equivale a LayoutBullets,
// que é o formato dos slides anteriores aos layouts.
type Layout string

const (
	LayoutBullets Layout = "bullets" // título e tópicos
	LayoutCover   Layout = "cover"   // capa: título grande e subtítulo (Bullets)
	LayoutCards   Layout = "cards"   // blocos numerados com rótulo e texto (Items)
	LayoutCompare Layout = "compare" // duas colunas lado a lado (Items)
	LayoutQuote   Layout = "quote"   // citação (Quote) com autoria (Source)
	LayoutQuiz    Layout = "quiz"    // pergunta (Title), alternativas (Bullets) e gabarito (Answer)
)

func (l Layout) valid() bool {
	switch l {
	case LayoutBullets, LayoutCover, LayoutCards, LayoutCompare, LayoutQuote, LayoutQuiz:
		return true
	}
	return false
}

// Theme é o tema visual da apresentação. Vazio equivale a ThemeClassic.
type Theme string

const (
	ThemeClassic Theme = "classico"
	ThemeDark    Theme = "escuro"
	ThemeSky     Theme = "ceu"
	ThemeNature  Theme = "natureza"
)

func (t Theme) valid() bool {
	return t == "" || t == ThemeClassic || t == ThemeDark || t == ThemeSky || t == ThemeNature
}

// SlideItem é um bloco de um slide de cards ou de comparação.
type SlideItem struct {
	Label string
	Text  string
}

// Slide é uma página de apresentação. Notes é a fala do professor: não vai
// para a projeção nem para a impressão. Kicker é o rótulo curto acima do
// título. Answer é a alternativa correta do quiz, contada a partir de 1; 0 é
// quiz sem gabarito.
type Slide struct {
	Layout  Layout
	Kicker  string
	Title   string
	Bullets []string
	Items   []SlideItem
	Quote   string
	Source  string
	Answer  int
	Notes   string
}

// Material representa um material didático.
type Material struct {
	ID, TenantID, OwnerID string
	Title                 string
	Type                  Type
	Subject, Grade        string
	ClassIDs              []string
	// StudentIDs direciona o material a alguns alunos (F2-06): vazio é a
	// turma inteira.
	StudentIDs     []string
	Status         Status
	Origin         Origin
	SourcePlanID   string
	IdempotencyKey string
	Outline        []string
	Body           string
	Slides         []Slide
	Theme          Theme
	// AITrack acompanha o conteúdo gerado pela IA (F2-10).
	AITrack              *aiquality.Track
	CreatedAt, UpdatedAt time.Time
}

// Input contém os dados editáveis de um material.
type Input struct {
	Title, Subject, Grade, SourcePlanID, Body, IdempotencyKey string
	Type                                                      Type
	ClassIDs, Outline                                         []string
	StudentIDs                                                []string
	Slides                                                    []Slide
	Theme                                                     Theme
}

// Patch contém uma atualização parcial.
type Patch struct {
	Title, Subject, Grade, Body *string
	// SourcePlanID associa o material a um plano de aula; vazio desfaz.
	SourcePlanID      *string
	Type              *Type
	ClassIDs, Outline *[]string
	// StudentIDs troca os alunos do material direcionado; vazio volta a turma.
	StudentIDs *[]string
	Slides     *[]Slide
	Theme      *Theme
	Status     *Status
}

// SlidesText escreve os slides como texto: título e tópicos, um slide por
// bloco. É o body de um material com slides (MAT-S4).
func SlidesText(slides []Slide) string {
	blocks := make([]string, 0, len(slides))
	for _, s := range slides {
		lines := make([]string, 0, len(s.Bullets)+len(s.Items)+2)
		if s.Title != "" {
			lines = append(lines, s.Title)
		}
		if s.Quote != "" {
			quote := "\u201c" + s.Quote + "\u201d"
			if s.Source != "" {
				quote += " \u2014 " + s.Source
			}
			lines = append(lines, quote)
		}
		for _, b := range s.Bullets {
			lines = append(lines, "- "+b)
		}
		for _, item := range s.Items {
			lines = append(lines, "- "+itemText(item))
		}
		if len(lines) > 0 {
			blocks = append(blocks, strings.Join(lines, "\n"))
		}
	}
	return strings.Join(blocks, "\n\n")
}

func itemText(item SlideItem) string {
	switch {
	case item.Label == "":
		return item.Text
	case item.Text == "":
		return item.Label
	}
	return item.Label + ": " + item.Text
}

// New cria um material validado.
func New(id, tenantID, ownerID string, in Input, origin Origin, now time.Time) (*Material, error) {
	in = normalize(in)
	if err := validate(in, origin); err != nil {
		return nil, err
	}
	var track *aiquality.Track
	if origin == OriginAI {
		track = aiquality.New(string(usage.FeatureMaterial), contentUnits(in.Body, in.Slides), now)
	}
	return &Material{AITrack: track, ID: id, TenantID: tenantID, OwnerID: ownerID, Title: in.Title, Type: in.Type,
		Subject: in.Subject, Grade: in.Grade, ClassIDs: in.ClassIDs, StudentIDs: in.StudentIDs, Status: StatusDraft, Origin: origin,
		SourcePlanID: in.SourcePlanID, IdempotencyKey: strings.TrimSpace(in.IdempotencyKey),
		Outline: in.Outline, Body: in.Body, Slides: in.Slides, Theme: in.Theme, CreatedAt: now, UpdatedAt: now}, nil
}

// Update valida e aplica uma atualização parcial.
func (m *Material) Update(p Patch, now time.Time) error {
	in := Input{Title: m.Title, Type: m.Type, Subject: m.Subject, Grade: m.Grade, ClassIDs: m.ClassIDs, StudentIDs: m.StudentIDs, SourcePlanID: m.SourcePlanID, Outline: m.Outline, Body: m.Body, Slides: m.Slides, Theme: m.Theme}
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
	if p.StudentIDs != nil {
		in.StudentIDs = *p.StudentIDs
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
	if p.SourcePlanID != nil {
		in.SourcePlanID = *p.SourcePlanID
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
	m.Title, m.Type, m.Subject, m.Grade, m.ClassIDs, m.StudentIDs = in.Title, in.Type, in.Subject, in.Grade, in.ClassIDs, in.StudentIDs
	m.SourcePlanID = in.SourcePlanID
	m.Outline, m.Body, m.Slides, m.Theme, m.Status, m.UpdatedAt = in.Outline, in.Body, in.Slides, in.Theme, status, now
	return nil
}

// Publish publica um material em rascunho.
func (m *Material) Publish(now time.Time) error {
	if m.Status != StatusDraft {
		return lessonplan.Conflict("somente materiais em rascunho podem ser publicados")
	}
	m.Status, m.UpdatedAt = StatusPublished, now
	// Primeira publicação do que a IA gerou: quanto o professor mudou (F2-10).
	m.AITrack.Published(contentUnits(m.Body, m.Slides), now)
	return nil
}

// contentUnits são as impressões do material para medir a edição (F2-10):
// cada slide; sem slides (folha de atividades), o texto. Com slides o texto
// é derivado deles e contaria a mesma edição duas vezes.
func contentUnits(body string, slides []Slide) []string {
	out := []string{}
	if b := strings.TrimSpace(body); b != "" && len(slides) == 0 {
		out = append(out, aiquality.Fingerprint("body", b))
	}
	for _, sl := range slides {
		items := make([]string, 0, len(sl.Items))
		for _, it := range sl.Items {
			items = append(items, fmt.Sprintf("%+v", it))
		}
		out = append(out, aiquality.Fingerprint("slide", string(sl.Layout), sl.Kicker, sl.Title, strings.Join(sl.Bullets, "\x1e"),
			strings.Join(items, "\x1e"), sl.Quote, sl.Source, strconv.Itoa(sl.Answer), sl.Notes))
	}
	return out
}

func normalize(in Input) Input {
	in.Title, in.Subject, in.Grade = strings.TrimSpace(in.Title), strings.TrimSpace(in.Subject), strings.TrimSpace(in.Grade)
	in.SourcePlanID, in.Body = strings.TrimSpace(in.SourcePlanID), strings.TrimSpace(in.Body)
	in.ClassIDs, in.Outline = clean(in.ClassIDs), clean(in.Outline)
	in.StudentIDs = unique(clean(in.StudentIDs))
	in.Slides = cleanSlides(in.Slides)
	in.Theme = Theme(strings.TrimSpace(string(in.Theme)))
	if in.Theme == ThemeClassic {
		in.Theme = ""
	}
	if len(in.Slides) > 0 {
		in.Body = SlidesText(in.Slides)
	}
	return in
}

// cleanSlides apara os textos e descarta slides vazios (MAT-S3).
func cleanSlides(slides []Slide) []Slide {
	if len(slides) == 0 {
		return nil
	}
	out := make([]Slide, 0, len(slides))
	for _, s := range slides {
		s = cleanSlide(s)
		if s.Title == "" && len(s.Bullets) == 0 && len(s.Items) == 0 && s.Quote == "" && s.Notes == "" {
			continue
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// cleanSlide apara os textos, descarta blocos vazios e campos que o layout
// não usa, e zera o gabarito que não aponta para uma alternativa.
func cleanSlide(s Slide) Slide {
	out := Slide{
		Layout: Layout(strings.TrimSpace(string(s.Layout))), Kicker: strings.TrimSpace(s.Kicker),
		Title: strings.TrimSpace(s.Title), Bullets: clean(s.Bullets), Notes: strings.TrimSpace(s.Notes),
	}
	if out.Layout == "" {
		out.Layout = LayoutBullets
	}
	switch out.Layout {
	case LayoutCards, LayoutCompare:
		for _, item := range s.Items {
			item = SlideItem{Label: strings.TrimSpace(item.Label), Text: strings.TrimSpace(item.Text)}
			if item.Label != "" || item.Text != "" {
				out.Items = append(out.Items, item)
			}
		}
		out.Bullets = nil
	case LayoutQuote:
		out.Quote, out.Source = strings.TrimSpace(s.Quote), strings.TrimSpace(s.Source)
		out.Bullets = nil
	case LayoutQuiz:
		if s.Answer >= 1 && s.Answer <= len(out.Bullets) {
			out.Answer = s.Answer
		}
	}
	return out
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
	if len(in.StudentIDs) > 0 && len(in.ClassIDs) == 0 {
		fields = append(fields, lessonplan.FieldError{Field: "student_ids", Reason: "requires_class"})
	}
	if len(in.Slides) > MaxSlides {
		fields = append(fields, lessonplan.FieldError{Field: "slides", Reason: "too_many"})
	}
	for i, s := range in.Slides {
		if !s.Layout.valid() {
			fields = append(fields, lessonplan.FieldError{Field: fmt.Sprintf("slides[%d].layout", i), Reason: "invalid"})
		}
		if len(s.Items) > MaxSlideItems {
			fields = append(fields, lessonplan.FieldError{Field: fmt.Sprintf("slides[%d].items", i), Reason: "too_many"})
		}
	}
	if !in.Theme.valid() {
		fields = append(fields, lessonplan.FieldError{Field: "theme", Reason: "invalid"})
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

// Targeted diz se o material é direcionado a alguns alunos (F2-06).
func (m *Material) Targeted() bool { return m != nil && len(m.StudentIDs) > 0 }

// VisibleTo diz se o aluno recebe o material: a turma inteira, ou ele está na
// lista do material direcionado. A turma é conferida à parte.
func (m *Material) VisibleTo(studentID string) bool {
	if m == nil {
		return false
	}
	if len(m.StudentIDs) == 0 {
		return true
	}
	for _, id := range m.StudentIDs {
		if id == studentID {
			return true
		}
	}
	return false
}

func unique(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := in[:0]
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
