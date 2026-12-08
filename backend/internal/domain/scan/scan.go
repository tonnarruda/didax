// Package scan contém o lote de folhas enviadas e as páginas lidas pelo OMR
// (SPEC-021 SC-10 a SC-26).
package scan

import (
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
)

// Status é o estado da página.
type Status string

const (
	StatusQueued      Status = "queued"
	StatusProcessing  Status = "processing"
	StatusNeedsReview Status = "needs_review"
	StatusCommitted   Status = "committed"
	StatusDuplicate   Status = "duplicate"
	StatusFailed      Status = "failed"
	StatusDiscarded   Status = "discarded"
)

// Motivos de falha ou de revisão (o front traduz).
const (
	ReasonInvalidQR       = "invalid_qr"
	ReasonWrongAssessment = "wrong_assessment"
	ReasonStudentRemoved  = "student_removed"
	ReasonNoMarkers       = "no_markers"
	ReasonLayoutChanged   = "layout_changed"
	ReasonOldSheet        = "old_sheet_version"
	ReasonUnsupported     = "unsupported_image"
	ReasonNoImage         = "pdf_page_without_image"
	ReasonBlurry          = "blurry"
	ReasonPendingItems    = "pending_items"
	ReasonCommitBlocked   = "commit_blocked"
	ReasonAlreadyGraded   = "already_graded"
	ReasonProcessing      = "processing_error"
)

// MaxAttempts é o limite de leituras de uma página (SC-12).
const MaxAttempts = 3

// LeaseFor é quanto tempo o worker segura a página.
const LeaseFor = 5 * time.Minute

// Estados de leitura de uma questão (espelham omr.State).
const (
	StateRecognized = "recognized"
	StateBlank      = "blank"
	StateMultiple   = "multiple"
	StateAmbiguous  = "ambiguous"
	StateUnreadable = "unreadable"
)

// Answer é a leitura de uma questão da página.
type Answer struct {
	ItemIndex int
	Type      question.Type
	State     string
	// Choice é a alternativa (0 = A; em V/F 0 = V, 1 = F) ou -1 = em branco.
	Choice     int
	Fills      []float64
	Confidence float64
	// Reviewed: o professor decidiu esta questão na revisão.
	Reviewed bool
}

// Resolved diz se a questão já tem resposta definida (lida ou revisada).
func (a Answer) Resolved() bool {
	return a.Reviewed || a.State == StateRecognized || a.State == StateBlank
}

// Batch é um envio de arquivos de uma avaliação.
type Batch struct {
	ID, TenantID, OwnerID, AssessmentID string
	CreatedAt                           time.Time
}

// Page é uma folha a ler.
type Page struct {
	ID, TenantID, OwnerID  string
	BatchID, AssessmentID  string
	FileName               string
	PageNumber             int
	Status                 Status
	Reason                 string
	ImageKey, ImageType    string
	Normalized             bool
	SheetID                string
	StudentID, StudentName string
	ClassID                string
	Answers                []Answer
	Sharpness              float64
	Attempts               int
	LeaseUntil             *time.Time
	SubmissionID           string
	ReviewedBy             string
	ReviewedAt             *time.Time
	LastError              string
	CreatedAt, UpdatedAt   time.Time
}

// Open diz se a página ainda pode ser revista, reprocessada ou descartada.
func (p *Page) Open() bool {
	switch p.Status {
	case StatusCommitted, StatusDiscarded, StatusDuplicate:
		return false
	}
	return true
}

// Pending conta as questões sem resposta definida.
func (p *Page) Pending() int {
	n := 0
	for _, a := range p.Answers {
		if !a.Resolved() {
			n++
		}
	}
	return n
}

// Fail marca a página como falha definitiva.
func (p *Page) Fail(reason string, now time.Time) {
	p.Status, p.Reason, p.LeaseUntil, p.UpdatedAt = StatusFailed, reason, nil, now
}

// Review aplica a decisão do professor: choice nil = em branco. Questão que
// não está na página é recusada; alternativa fora das bolhas também.
func (p *Page) Review(decisions map[int]*int, choicesOf map[int]int, userID string, now time.Time) error {
	if !p.Open() || p.Status == StatusQueued || p.Status == StatusProcessing {
		return lessonplan.Conflict("esta página não está em revisão")
	}
	if len(p.Answers) == 0 {
		return lessonplan.Conflict("esta página não tem leitura para revisar")
	}
	idx := make(map[int]int, len(p.Answers))
	for i, a := range p.Answers {
		idx[a.ItemIndex] = i
	}
	for item, choice := range decisions {
		i, ok := idx[item]
		if !ok {
			return lessonplan.Invalid("questão fora da folha", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_not_on_sheet", item)})
		}
		c := -1
		if choice != nil {
			c = *choice
			if c < 0 || c >= choicesOf[item] {
				return lessonplan.Invalid("alternativa inválida", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_invalid_choice", item)})
			}
		}
		p.Answers[i].Choice, p.Answers[i].Reviewed = c, true
	}
	p.ReviewedBy, p.ReviewedAt, p.UpdatedAt = userID, &now, now
	return nil
}

// TrueFalseText é como a resposta V/F vira texto para a correção.
var TrueFalseText = [2]string{"Verdadeiro", "Falso"}

// CorrectionAnswers converte a leitura em respostas para a correção pelo
// gabarito: a alternativa vira o texto dela, como na prova digital. Em branco
// não gera resposta. choices é a lista de alternativas de cada questão.
func (p *Page) CorrectionAnswers(choices map[int][]string) []correction.Answer {
	out := make([]correction.Answer, 0, len(p.Answers))
	for _, a := range p.Answers {
		if a.Choice < 0 || !a.Resolved() {
			continue
		}
		text := ""
		switch a.Type {
		case question.TypeTrueFalse:
			if a.Choice < 2 {
				text = TrueFalseText[a.Choice]
			}
		default:
			if opts := choices[a.ItemIndex]; a.Choice < len(opts) {
				text = opts[a.Choice]
			}
		}
		if text != "" {
			out = append(out, correction.Answer{ItemIndex: a.ItemIndex, Text: text})
		}
	}
	return out
}
