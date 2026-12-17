// Package assessment contém as regras de avaliações.
package assessment

import (
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/aiquality"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Status identifica o estado da avaliação.
type Status string

const (
	// StatusDraft indica uma avaliação em edição.
	StatusDraft Status = "draft"
	// StatusPublished indica uma avaliação publicada.
	StatusPublished Status = "published"
	// StatusArchived indica uma avaliação arquivada.
	StatusArchived Status = "archived"
	// StatusTrashed indica uma avaliação na lixeira.
	StatusTrashed Status = "trashed"
)

// Origin identifica como a avaliação foi criada.
type Origin string

const (
	// OriginManual indica criação manual.
	OriginManual Origin = "manual"
	// OriginAI indica geração por IA.
	OriginAI Origin = "ai"
	// OriginDuplicate indica duplicação.
	OriginDuplicate Origin = "duplicate"
)

// AssessmentItem representa uma questão dentro da avaliação.
type AssessmentItem struct {
	QuestionID string
	Prompt     string
	Type       question.Type
	Choices    []string
	Answer     string
	Points     float64
	Difficulty question.Difficulty
	SkillCodes []string
	// SuggestedSkillCodes: sugestões da IA ainda não aceitas (F1-17). Não
	// entram na correção nem no resultado por habilidade.
	SuggestedSkillCodes []string
}

// Assessment representa uma avaliação.
type Assessment struct {
	ID       string
	TenantID string
	OwnerID  string
	Title    string
	Subject  string
	Grade    string
	ClassIDs []string
	// StudentIDs direciona a avaliação a alguns alunos das turmas (F2-06):
	// vazio é a turma inteira; com alunos, só eles a veem e a respondem.
	StudentIDs     []string
	Status         Status
	Origin         Origin
	SourcePlanID   string
	IdempotencyKey string
	Rubric         string
	Items          []AssessmentItem
	Kind           Kind
	// CountsForGrade é a escolha explícita do professor; nil segue o tipo.
	CountsForGrade *bool
	// PeriodID é o período letivo ("2026-2"). Vazio em registros antigos:
	// vale o período da data de criação (SPEC-017 BL-03).
	PeriodID string
	// Recovery é a foto do diagnóstico que originou a atividade de
	// recuperação (F2-07); nil nas demais. Não muda depois de criada.
	Recovery *Recovery
	// InterventionID é a intervenção pedagógica de que a atividade faz parte
	// (F2-08); vazio na maioria. Uma atividade pertence a uma intervenção só.
	InterventionID string
	// AITrack acompanha o conteúdo gerado pela IA (F2-10): impressões das
	// questões geradas e o que mudou até a primeira publicação. nil quando
	// não veio da IA (ou veio antes da F2-10).
	AITrack *aiquality.Track
	// ShuffleItems embaralha a ordem das questões por aluno (17/12/2026): cada
	// aluno recebe as mesmas questões numa ordem própria e estável (ItemOrder).
	// As alternativas não mudam, e as respostas seguem casadas pelo índice
	// original da questão (Answer.ItemIndex).
	ShuffleItems bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Input contém os dados editáveis de uma avaliação.
type Input struct {
	Title          string
	Subject        string
	Grade          string
	ClassIDs       []string
	StudentIDs     []string
	SourcePlanID   string
	Rubric         string
	Items          []AssessmentItem
	Kind           Kind
	CountsForGrade *bool
	PeriodID       string
	// Recovery e InterventionID só na criação (F2-07, F2-08); o Patch não
	// os altera.
	Recovery       *Recovery
	InterventionID string
	// ShuffleItems liga o embaralhamento da ordem das questões por aluno.
	ShuffleItems bool
}

// Patch contém uma atualização parcial.
type Patch struct {
	Title    *string
	Subject  *string
	Grade    *string
	ClassIDs *[]string
	// StudentIDs troca os alunos da atividade direcionada; vazio volta a
	// turma inteira.
	StudentIDs *[]string
	Rubric     *string
	Items      *[]AssessmentItem
	Status     *Status
	Kind       *Kind
	// CountsForGrade troca a escolha explícita. Para voltar ao padrão do
	// tipo, use ResetCountsForGrade.
	CountsForGrade      *bool
	ResetCountsForGrade bool
	PeriodID            *string
	// ShuffleItems liga ou desliga o embaralhamento; vale em qualquer status,
	// como os outros campos editáveis.
	ShuffleItems *bool
}

// HandoffSeed contém os dados recebidos de um plano de aula.
type HandoffSeed struct {
	SourcePlanID   string
	Title          string
	Subject        string
	Grade          string
	Objectives     []string
	Skills         []string
	Outline        []string
	IdempotencyKey string
}

// New cria uma avaliação validada.
func New(id, tenantID, ownerID string, in Input, origin Origin, now time.Time) (*Assessment, error) {
	in = normalize(in)
	if err := validate(in, origin); err != nil {
		return nil, err
	}
	if !in.Kind.Valid() {
		return nil, invalidKind()
	}
	var track *aiquality.Track
	if origin == OriginAI {
		feature := usage.FeatureAssessment
		if in.Recovery != nil {
			feature = usage.FeatureRecovery
		}
		track = aiquality.New(string(feature), itemUnits(in.Items), now)
	}
	return &Assessment{
		AITrack: track, ShuffleItems: in.ShuffleItems,
		Kind: in.Kind, CountsForGrade: copyBool(in.CountsForGrade), PeriodID: in.PeriodID,
		ID: id, TenantID: tenantID, OwnerID: ownerID, Title: in.Title, Subject: in.Subject,
		Grade: in.Grade, ClassIDs: in.ClassIDs, StudentIDs: in.StudentIDs, Status: StatusDraft, Origin: origin,
		SourcePlanID: in.SourcePlanID, Rubric: in.Rubric, Items: in.Items, Recovery: in.Recovery.Clone(), InterventionID: in.InterventionID,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

// NewFromHandoff cria uma avaliação em rascunho a partir de um plano.
func NewFromHandoff(id, tenantID, ownerID string, seed HandoffSeed, now time.Time) (*Assessment, error) {
	items := make([]AssessmentItem, 0, len(seed.Objectives)+len(seed.Outline))
	for _, objective := range seed.Objectives {
		if objective = strings.TrimSpace(objective); objective != "" {
			items = append(items, AssessmentItem{
				Prompt: "Explique: " + objective, Type: question.TypeOpen, Points: 1,
			})
		}
	}
	for _, topic := range seed.Outline {
		if topic = strings.TrimSpace(topic); topic != "" {
			items = append(items, AssessmentItem{
				Prompt: "Descreva o conteúdo de " + topic + ".", Type: question.TypeOpen, Points: 1,
			})
		}
	}
	if len(items) == 0 {
		items = append(items, AssessmentItem{
			Prompt: fmt.Sprintf("Explique os conceitos centrais de %s.", strings.TrimSpace(seed.Title)),
			Type:   question.TypeOpen, Points: 1,
		})
	}
	rubric := ""
	if len(seed.Skills) > 0 {
		rubric = "Habilidades: " + strings.Join(seed.Skills, ", ")
	}
	a, err := New(id, tenantID, ownerID, Input{
		Title: seed.Title, Subject: seed.Subject, Grade: seed.Grade,
		SourcePlanID: seed.SourcePlanID, Rubric: rubric, Items: items,
	}, OriginAI, now)
	if err != nil {
		return nil, err
	}
	a.IdempotencyKey = strings.TrimSpace(seed.IdempotencyKey)
	return a, nil
}

// Update valida e aplica uma atualização parcial.
func (a *Assessment) Update(p Patch, now time.Time) error {
	in := Input{
		Title: a.Title, Subject: a.Subject, Grade: a.Grade, ClassIDs: a.ClassIDs, StudentIDs: a.StudentIDs,
		SourcePlanID: a.SourcePlanID, Rubric: a.Rubric, Items: a.Items,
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
	if p.StudentIDs != nil {
		in.StudentIDs = *p.StudentIDs
	}
	if p.Rubric != nil {
		in.Rubric = *p.Rubric
	}
	if p.Items != nil {
		in.Items = *p.Items
	}
	in = normalize(in)
	if err := validate(in, a.Origin); err != nil {
		return err
	}
	kind := a.Kind
	if p.Kind != nil {
		kind = *p.Kind
		if !kind.Valid() {
			return invalidKind()
		}
	}
	counts := a.CountsForGrade
	if p.ResetCountsForGrade {
		counts = nil
	}
	if p.CountsForGrade != nil {
		counts = copyBool(p.CountsForGrade)
	}
	status := a.Status
	if p.Status != nil {
		status = *p.Status
		if !status.Valid() {
			return lessonplan.Invalid("status inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
		}
	}
	a.Title, a.Subject, a.Grade, a.ClassIDs, a.StudentIDs = in.Title, in.Subject, in.Grade, in.ClassIDs, in.StudentIDs
	a.Rubric, a.Items, a.Status, a.UpdatedAt = in.Rubric, in.Items, status, now
	a.Kind, a.CountsForGrade = kind, counts
	if p.PeriodID != nil {
		a.PeriodID = *p.PeriodID
	}
	if p.ShuffleItems != nil {
		a.ShuffleItems = *p.ShuffleItems
	}
	return nil
}

func copyBool(v *bool) *bool {
	if v == nil {
		return nil
	}
	b := *v
	return &b
}

// Publish publica uma avaliação em rascunho.
func (a *Assessment) Publish(now time.Time) error {
	if a.Status != StatusDraft {
		return lessonplan.Conflict("somente avaliações em rascunho podem ser publicadas")
	}
	if len(a.Items) == 0 {
		return lessonplan.Conflict("avaliação sem itens não pode ser publicada")
	}
	a.Status = StatusPublished
	a.UpdatedAt = now
	// Primeira publicação do que a IA gerou: quanto o professor mudou (F2-10).
	a.AITrack.Published(itemUnits(a.Items), now)
	return nil
}

// itemUnits são as impressões das questões, para medir a edição antes de
// publicar (F2-10). A sugestão de habilidade da IA não entra: aceitar ou não
// a sugestão já aparece em SkillCodes.
func itemUnits(items []AssessmentItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		skills := append([]string(nil), it.SkillCodes...)
		sort.Strings(skills)
		out = append(out, aiquality.Fingerprint(strings.TrimSpace(it.Prompt), string(it.Type), strings.Join(it.Choices, "\x1e"),
			strings.TrimSpace(it.Answer), strconv.FormatFloat(it.Points, 'f', -1, 64), string(it.Difficulty), strings.Join(skills, ",")))
	}
	return out
}

// Valid informa se o status é suportado.
func (s Status) Valid() bool {
	return s == StatusDraft || s == StatusPublished || s == StatusArchived || s == StatusTrashed
}

func normalize(in Input) Input {
	in.Title = strings.TrimSpace(in.Title)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Grade = strings.TrimSpace(in.Grade)
	in.SourcePlanID = strings.TrimSpace(in.SourcePlanID)
	in.Rubric = strings.TrimSpace(in.Rubric)
	in.ClassIDs = cleanStrings(in.ClassIDs)
	in.StudentIDs = uniqueStrings(cleanStrings(in.StudentIDs))
	items := make([]AssessmentItem, len(in.Items))
	for i, item := range in.Items {
		item.QuestionID = strings.TrimSpace(item.QuestionID)
		item.Prompt = strings.TrimSpace(item.Prompt)
		item.Answer = strings.TrimSpace(item.Answer)
		item.Choices = cleanStrings(item.Choices)
		item.SkillCodes = cleanStrings(item.SkillCodes)
		item.SuggestedSkillCodes = question.PendingSuggestions(cleanStrings(item.SuggestedSkillCodes), item.SkillCodes)
		items[i] = item
	}
	in.Items = items
	return in
}

func validate(in Input, origin Origin) error {
	fields := make([]lessonplan.FieldError, 0)
	if in.Title == "" {
		fields = append(fields, lessonplan.FieldError{Field: "title", Reason: "required"})
	}
	if origin != OriginManual && origin != OriginAI && origin != OriginDuplicate {
		fields = append(fields, lessonplan.FieldError{Field: "origin", Reason: "invalid"})
	}
	// Atividade direcionada (F2-06): os alunos são de alguma turma escolhida
	// (o serviço confere a matrícula), então sem turma não há aluno.
	if len(in.StudentIDs) > 0 && len(in.ClassIDs) == 0 {
		fields = append(fields, lessonplan.FieldError{Field: "student_ids", Reason: "requires_class"})
	}
	for i, item := range in.Items {
		prefix := fmt.Sprintf("items.%d.", i)
		if item.Prompt == "" {
			fields = append(fields, lessonplan.FieldError{Field: prefix + "prompt", Reason: "required"})
		}
		if item.Type != question.TypeMCQ && item.Type != question.TypeOpen && item.Type != question.TypeTrueFalse {
			fields = append(fields, lessonplan.FieldError{Field: prefix + "type", Reason: "invalid"})
		}
		if item.Points <= 0 {
			fields = append(fields, lessonplan.FieldError{Field: prefix + "points", Reason: "must_be_positive"})
		}
		if item.Type == question.TypeMCQ && (len(item.Choices) < 2 || !contains(item.Choices, item.Answer)) {
			fields = append(fields, lessonplan.FieldError{Field: prefix + "answer", Reason: "invalid"})
		}
	}
	if len(fields) > 0 {
		return lessonplan.Invalid("avaliação inválida", fields...)
	}
	return nil
}

// Targeted diz se a avaliação é direcionada a alguns alunos (F2-06).
func (a *Assessment) Targeted() bool { return a != nil && len(a.StudentIDs) > 0 }

// VisibleTo diz se o aluno recebe a avaliação: a turma inteira, ou ele está
// na lista da atividade direcionada. A turma é conferida à parte.
func (a *Assessment) VisibleTo(studentID string) bool {
	return a != nil && (len(a.StudentIDs) == 0 || contains(a.StudentIDs, studentID))
}

func uniqueStrings(in []string) []string {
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

func cleanStrings(in []string) []string {
	out := make([]string, 0, len(in))
	for _, value := range in {
		if value = strings.TrimSpace(value); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func contains(values []string, value string) bool {
	for _, current := range values {
		if current == value {
			return true
		}
	}
	return false
}

// ItemsChangeGrading informa se trocar as questões `from` por `to` muda a
// correção de quem já enviou: as respostas são casadas por posição
// (Answer.ItemIndex), então quantidade, ordem, tipo, gabarito, pontos e
// alternativas não podem mudar depois do primeiro envio (bug A7, decisão D3).
// Texto do enunciado, dificuldade e habilidades não afetam a correção.
func ItemsChangeGrading(from, to []AssessmentItem) bool {
	if len(from) != len(to) {
		return true
	}
	for i := range from {
		a, b := from[i], to[i]
		if a.Type != b.Type || a.Points != b.Points ||
			strings.TrimSpace(a.Answer) != strings.TrimSpace(b.Answer) ||
			!sameStrings(cleanStrings(a.Choices), cleanStrings(b.Choices)) {
			return true
		}
	}
	return false
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
