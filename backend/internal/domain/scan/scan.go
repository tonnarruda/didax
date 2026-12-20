// Package scan é o lote de folhas fotografadas da avaliação.
package scan

import (
	"errors"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
)

// Status é a situação da página.
type Status string

const (
	// StatusNeedsReview pede revisão do professor.
	StatusNeedsReview Status = "needs_review"
	// StatusCommitted a folha virou entrega.
	StatusCommitted Status = "committed"
	// StatusDuplicate a folha já tinha sido lida.
	StatusDuplicate Status = "duplicate"
	// StatusDiscarded a folha foi descartada.
	StatusDiscarded Status = "discarded"
)

// Reason explica por que a página precisa de revisão.
type Reason string

const (
	// ReasonIllegible a página não pôde ser lida.
	ReasonIllegible Reason = "illegible"
	// ReasonUnidentified o aluno não foi identificado.
	ReasonUnidentified Reason = "unidentified"
	// ReasonDuplicate a folha já existe.
	ReasonDuplicate Reason = "duplicate"
)

// ReadResult é o que o leitor devolve da folha.
type ReadResult struct {
	Readable bool
	QRText   string
}

// Batch é o lote de envio.
type Batch struct {
	ID           string
	TenantID     string
	AssessmentID string
	CreatedAt    time.Time
}

// Page é uma folha do lote.
type Page struct {
	ID        string
	BatchID   string
	TenantID  string
	Filename  string
	QRText    string
	Readable  bool
	StudentID string
	Answers   []assessment.Answer
	Status    Status
	Reason    Reason
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewBatch cria o lote.
func NewBatch(id, tenantID, assessmentID string, now time.Time) (*Batch, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(tenantID) == "" || strings.TrimSpace(assessmentID) == "" {
		return nil, errors.New("lote incompleto")
	}
	return &Batch{ID: id, TenantID: tenantID, AssessmentID: assessmentID, CreatedAt: now}, nil
}

// NewPage cria a página ainda não lida.
func NewPage(id, batchID, tenantID, filename string, now time.Time) (*Page, error) {
	filename = strings.TrimSpace(filename)
	if strings.TrimSpace(id) == "" || strings.TrimSpace(batchID) == "" || strings.TrimSpace(tenantID) == "" || filename == "" {
		return nil, errors.New("página incompleta")
	}
	return &Page{ID: id, BatchID: batchID, TenantID: tenantID, Filename: filename, Status: StatusNeedsReview, CreatedAt: now, UpdatedAt: now}, nil
}

// Read aplica o resultado da leitura.
func (p *Page) Read(result ReadResult, now time.Time) {
	p.Readable = result.Readable
	p.QRText = strings.TrimSpace(result.QRText)
	p.UpdatedAt = now
	if !result.Readable {
		p.Status = StatusNeedsReview
		p.Reason = ReasonIllegible
		return
	}
	if p.QRText == "" && p.StudentID == "" {
		p.Status = StatusNeedsReview
		p.Reason = ReasonUnidentified
		return
	}
	p.Reason = ""
}

// MarkDuplicate marca folha repetida.
func (p *Page) MarkDuplicate(now time.Time) {
	p.Status = StatusDuplicate
	p.Reason = ReasonDuplicate
	p.UpdatedAt = now
}

// Commit marca a folha como entrega gravada.
func (p *Page) Commit(studentID string, now time.Time) {
	p.StudentID = studentID
	p.Status = StatusCommitted
	p.Reason = ""
	p.UpdatedAt = now
}

// Discard tira a folha do lote.
func (p *Page) Discard(now time.Time) {
	p.Status = StatusDiscarded
	p.UpdatedAt = now
}
