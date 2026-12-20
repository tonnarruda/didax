// Package assessment é a avaliação da escola.
package assessment

import (
	"errors"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Status é a situação da avaliação.
type Status string

const (
	// StatusDraft é rascunho.
	StatusDraft Status = "draft"
	// StatusPublished é publicada para a turma.
	StatusPublished Status = "published"
)

// Origin diz como a avaliação nasceu.
type Origin string

const (
	// OriginManual é criação manual.
	OriginManual Origin = "manual"
	// OriginAI é geração com IA.
	OriginAI Origin = "ai"
	// OriginPlan é criação a partir de um plano.
	OriginPlan Origin = "plan"
)

// Application é o modo de aplicação.
type Application string

const (
	// ApplicationDigital é prova no sistema.
	ApplicationDigital Application = "digital"
	// ApplicationPrint é prova impressa com folha QR.
	ApplicationPrint Application = "print"
	// ApplicationHybrid mistura digital e impressa.
	ApplicationHybrid Application = "hybrid"
)

// AttemptStatus é a situação da resposta do aluno.
type AttemptStatus string

const (
	// AttemptDraft é rascunho salvo.
	AttemptDraft AttemptStatus = "draft"
	// AttemptSubmitted é prova enviada.
	AttemptSubmitted AttemptStatus = "submitted"
)

// Item é uma questão da avaliação.
type Item struct {
	QuestionID string
	Prompt     string
	Type       question.Type
	Choices    []string
	Answer     string
	Points     float64
	SkillCodes []string
}

// Assessment é a prova da escola.
type Assessment struct {
	ID           string
	TenantID     string
	OwnerID      string
	Title        string
	Subject      string
	Grade        string
	ClassIDs     []string
	Status       Status
	Origin       Origin
	SourcePlanID string
	Application  Application
	Items        []Item
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Input são os dados editáveis.
type Input struct {
	Title        string
	Subject      string
	Grade        string
	ClassIDs     []string
	SourcePlanID string
	Application  Application
	Items        []Item
}

// Patch é uma atualização parcial.
type Patch struct {
	Title       *string
	Subject     *string
	Grade       *string
	ClassIDs    *[]string
	Application *Application
	Items       *[]Item
}

// Answer é a resposta de uma questão.
type Answer struct {
	ItemIndex int
	Text      string
}

// Attempt é o rascunho ou envio do aluno.
type Attempt struct {
	ID           string
	TenantID     string
	AssessmentID string
	StudentID    string
	Answers      []Answer
	Status       AttemptStatus
	Score        float64
	UpdatedAt    time.Time
}

// Sheet é a folha impressa com QR.
type Sheet struct {
	Token        string
	AssessmentID string
	StudentID    string
	StudentName  string
	ClassID      string
	QRText       string
}

// Export é a prova pronta para impressão ou arquivo.
type Export struct {
	Title   string
	Subject string
	Grade   string
	Items   []Item
}

// SkillResult é o resultado agregado de uma habilidade.
type SkillResult struct {
	Code    string
	Total   int
	Correct int
}

// New cria a avaliação em rascunho.
func New(id, tenantID, ownerID string, in Input, origin Origin, now time.Time) (*Assessment, error) {
	in = normalize(in)
	if err := validate(in); err != nil {
		return nil, err
	}
	if origin == "" {
		origin = OriginManual
	}
	return &Assessment{
		ID: id, TenantID: tenantID, OwnerID: ownerID, Title: in.Title, Subject: in.Subject, Grade: in.Grade,
		ClassIDs: in.ClassIDs, Status: StatusDraft, Origin: origin, SourcePlanID: in.SourcePlanID,
		Application: in.Application, Items: in.Items, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// Update altera o rascunho.
func (a *Assessment) Update(p Patch, now time.Time) error {
	if a.Status != StatusDraft {
		return errors.New("somente rascunho pode ser editado")
	}
	in := Input{
		Title: a.Title, Subject: a.Subject, Grade: a.Grade, ClassIDs: a.ClassIDs,
		SourcePlanID: a.SourcePlanID, Application: a.Application, Items: a.Items,
	}
	if p.Title != nil {
		in.Title = *p.Title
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
	if p.Application != nil {
		in.Application = *p.Application
	}
	if p.Items != nil {
		in.Items = *p.Items
	}
	in = normalize(in)
	if err := validate(in); err != nil {
		return err
	}
	a.Title, a.Subject, a.Grade, a.ClassIDs = in.Title, in.Subject, in.Grade, in.ClassIDs
	a.Application, a.Items, a.UpdatedAt = in.Application, in.Items, now
	return nil
}

// Publish libera a avaliação para a turma.
func (a *Assessment) Publish(now time.Time) error {
	if a.Status != StatusDraft {
		return errors.New("somente rascunho pode ser publicado")
	}
	if len(a.Items) == 0 {
		return errors.New("avaliação sem questão não pode ser publicada")
	}
	if len(a.ClassIDs) == 0 {
		return errors.New("avaliação sem turma não pode ser publicada")
	}
	if a.Application == "" {
		a.Application = ApplicationDigital
	}
	a.Status = StatusPublished
	a.UpdatedAt = now
	return nil
}

// StudentView devolve a prova sem gabarito.
func (a Assessment) StudentView() Assessment {
	out := a
	out.Items = make([]Item, len(a.Items))
	for i, item := range a.Items {
		item.Answer = ""
		out.Items[i] = item
	}
	return out
}

// ScoreObjective soma pontos das objetivas.
func (a Assessment) ScoreObjective(answers []Answer) float64 {
	byIndex := map[int]string{}
	for _, answer := range answers {
		byIndex[answer.ItemIndex] = strings.TrimSpace(answer.Text)
	}
	var score float64
	for i, item := range a.Items {
		if item.Type == question.TypeOpen {
			continue
		}
		if strings.EqualFold(byIndex[i], strings.TrimSpace(item.Answer)) {
			points := item.Points
			if points == 0 {
				points = 1
			}
			score += points
		}
	}
	return score
}

func normalize(in Input) Input {
	in.Title = strings.TrimSpace(in.Title)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	in.SourcePlanID = strings.TrimSpace(in.SourcePlanID)
	in.ClassIDs = cleanList(in.ClassIDs)
	if in.Application == "" {
		in.Application = ApplicationDigital
	}
	items := make([]Item, 0, len(in.Items))
	for _, item := range in.Items {
		item.Prompt = strings.TrimSpace(item.Prompt)
		item.Answer = strings.TrimSpace(item.Answer)
		item.Choices = cleanList(item.Choices)
		item.SkillCodes = cleanList(item.SkillCodes)
		if item.Points == 0 {
			item.Points = 1
		}
		if item.Prompt != "" {
			items = append(items, item)
		}
	}
	in.Items = items
	return in
}

func validate(in Input) error {
	if in.Title == "" {
		return errors.New("título da avaliação é obrigatório")
	}
	if in.Application != ApplicationDigital && in.Application != ApplicationPrint && in.Application != ApplicationHybrid {
		return errors.New("aplicação inválida")
	}
	for _, item := range in.Items {
		if item.Type != question.TypeMCQ && item.Type != question.TypeOpen && item.Type != question.TypeTrueFalse {
			return errors.New("tipo de questão inválido")
		}
	}
	return nil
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
