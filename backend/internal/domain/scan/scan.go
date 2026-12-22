// Package scan contém o lote de folhas enviadas e as páginas lidas pelo OMR
// (SPEC-021 SC-10 a SC-26).
package scan

import (
	"fmt"
	"math"
	"strings"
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
	// ReasonAIBudget: a franquia de IA da escola acabou no mês; a página fica
	// para o professor digitar as respostas (DIDAX-COM-003 §6).
	ReasonAIBudget      = "ai_budget"
	ReasonPendingItems  = "pending_items"
	ReasonCommitBlocked = "commit_blocked"
	ReasonAlreadyGraded = "already_graded"
	ReasonProcessing    = "processing_error"
	// Página de respostas discursivas (PRD correcao-unificada, RN-U06):
	// letra ilegível em algum quadro.
	ReasonIllegible = "illegible"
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
	// StateOverMax: linha de nota com valor acima da nota máxima da questão
	// (RN-P2-03). Vai para revisão.
	StateOverMax = "over_max"
)

// Answer é a leitura de uma questão da página.
type Answer struct {
	ItemIndex int
	Type      question.Type
	State     string
	// Choice é a alternativa (0 = A; em V/F 0 = V, 1 = F) ou -1 = em branco.
	// Na linha de nota (Type open), é a bolha inteira marcada.
	Choice int
	// Half: a bolha "+½" da linha de nota está marcada.
	Half bool
	// Points é a nota da discursiva lida da folha ou dada na revisão (linha
	// de nota resolvida); Max é a nota máxima da questão.
	Points, Max float64
	Fills       []float64
	Confidence  float64
	// Reviewed: o professor decidiu esta questão na revisão.
	Reviewed bool
	// Written: resposta discursiva escrita pelo aluno na página de respostas
	// discursivas e transcrita pela IA (PRD correcao-unificada, RN-U05). Text
	// é o que foi lido (ou digitado na revisão). State: recognized (lida),
	// blank (quadro em branco) ou unreadable (letra ilegível, vai para
	// revisão, RN-U06).
	Written bool
	Text    string
	// Number é o número da questão que o aluno viu na folha (prova
	// embaralhada, 17/12/2026). 0 em leitura anterior: vale ItemIndex+1.
	Number int
}

// ShownNumber é o número da questão como impresso na folha do aluno.
func (a Answer) ShownNumber() int {
	if a.Number > 0 {
		return a.Number
	}
	return a.ItemIndex + 1
}

// GradeRow diz se a leitura é de uma linha de nota do professor (P2).
func (a Answer) GradeRow() bool { return a.Type == question.TypeOpen && !a.Written }

// Resolved diz se a questão já tem resposta definida (lida ou revisada). Na
// linha de nota, em branco não resolve: nota esquecida nunca vira zero
// (RN-P2-05).
func (a Answer) Resolved() bool {
	if a.Reviewed || a.State == StateRecognized {
		return true
	}
	if a.Written {
		return a.State == StateBlank
	}
	return a.State == StateBlank && !a.GradeRow()
}

// GradeFromMarks junta a leitura da nota inteira e da "+½" numa resposta de
// linha de nota (RN-P2-03 e P2-05). intState/intChoice vêm da linha 0…N;
// halfState da bolha "+½". "+½" sozinha, dúvida em qualquer parte ou nota
// acima do máximo ficam sem nota, para revisão.
func GradeFromMarks(itemIndex int, max float64, intState string, intChoice int, halfState string, fills []float64, confidence float64) Answer {
	a := Answer{ItemIndex: itemIndex, Type: question.TypeOpen, Choice: -1, Max: max, Fills: fills, Confidence: confidence}
	half := halfState == StateRecognized
	switch {
	case intState == StateUnreadable || halfState == StateUnreadable:
		a.State = StateUnreadable
	case intState == StateMultiple:
		a.State = StateMultiple
	case intState == StateAmbiguous || halfState == StateAmbiguous:
		a.State = StateAmbiguous
	case intState == StateBlank && half:
		a.State, a.Half = StateAmbiguous, true
	case intState == StateBlank:
		a.State = StateBlank
	default:
		a.Choice, a.Half = intChoice, half
		pts := float64(intChoice)
		if half {
			pts += 0.5
		}
		if pts > max+1e-9 {
			a.State = StateOverMax
		} else {
			a.State, a.Points = StateRecognized, pts
		}
	}
	return a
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
	// DiscPage: página de respostas discursivas do caderno (1…); 0 é a
	// folha de bolhas (PRD correcao-unificada, D3).
	DiscPage             int
	CreatedAt, UpdatedAt time.Time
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

// Decision é o que o professor decidiu numa questão na revisão: Choice para
// objetiva (nil = em branco) ou Points para linha de nota (obrigatório).
type Decision struct {
	Choice *int
	Points *float64
	// Text: resposta escrita digitada pelo professor quando a letra está
	// ilegível (vazio = em branco).
	Text *string
}

// Review aplica a decisão do professor. Questão que não está na página é
// recusada; alternativa fora das bolhas também. Na linha de nota, a nota vai de
// 0 à nota máxima, com até uma casa decimal.
func (p *Page) Review(decisions map[int]Decision, choicesOf map[int]int, userID string, now time.Time) error {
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
	for item, d := range decisions {
		i, ok := idx[item]
		if !ok {
			return lessonplan.Invalid("questão fora da folha", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_not_on_sheet", item)})
		}
		a := &p.Answers[i]
		if a.Written {
			if d.Text == nil {
				return lessonplan.Invalid("digite a resposta do aluno ou deixe em branco", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_text_required", item)})
			}
			a.Text = strings.TrimSpace(*d.Text)
			a.State = StateRecognized
			if a.Text == "" {
				a.State = StateBlank
			}
			a.Reviewed = true
			continue
		}
		if a.GradeRow() {
			if d.Points == nil {
				return lessonplan.Invalid("informe a nota da discursiva", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_points_required", item)})
			}
			v := math.Round(*d.Points*10) / 10
			if v < 0 || v > a.Max+1e-9 || math.Abs(v-*d.Points) > 1e-9 {
				return lessonplan.Invalid("nota fora da escala da questão", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_invalid_points", item)})
			}
			a.Points, a.Reviewed = v, true
			continue
		}
		c := -1
		if d.Choice != nil {
			c = *d.Choice
			if c < 0 || c >= choicesOf[item] {
				return lessonplan.Invalid("alternativa inválida", lessonplan.FieldError{Field: "answers", Reason: fmt.Sprintf("item_%d_invalid_choice", item)})
			}
		}
		a.Choice, a.Reviewed = c, true
	}
	p.ReviewedBy, p.ReviewedAt, p.UpdatedAt = userID, &now, now
	return nil
}

// OpenPoints devolve a nota de cada linha de nota resolvida, por questão.
func (p *Page) OpenPoints() map[int]float64 {
	out := map[int]float64{}
	for _, a := range p.Answers {
		if a.GradeRow() && a.Resolved() {
			out[a.ItemIndex] = a.Points
		}
	}
	return out
}

// TrueFalseText é como a resposta V/F vira texto para a correção.
var TrueFalseText = [2]string{"Verdadeiro", "Falso"}

// CorrectionAnswers converte a leitura em respostas para a correção pelo
// gabarito: a alternativa vira o texto dela, como na prova digital. Em branco
// não gera resposta. choices é a lista de alternativas de cada questão.
func (p *Page) CorrectionAnswers(choices map[int][]string) []correction.Answer {
	out := make([]correction.Answer, 0, len(p.Answers))
	for _, a := range p.Answers {
		if a.Written {
			if a.Resolved() && strings.TrimSpace(a.Text) != "" {
				out = append(out, correction.Answer{ItemIndex: a.ItemIndex, Text: strings.TrimSpace(a.Text)})
			}
			continue
		}
		if a.GradeRow() || a.Choice < 0 || !a.Resolved() {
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
