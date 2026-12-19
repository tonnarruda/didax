package lessonplan

import (
	"strings"
	"time"
)

// RecordReview grava o comentário pedagógico e o prazo da revisão.
func (p *Plan) RecordReview(comment string, dueAt *time.Time, reviewerID string, now time.Time) error {
	comment = strings.TrimSpace(comment)
	if len([]rune(comment)) > maxListItemLen {
		return Invalid("comentário pedagógico muito longo", FieldError{Field: "comment", Reason: "too_long"})
	}
	p.ReviewComment = comment
	p.ReviewDueAt = copyTimePtr(dueAt)
	p.ReviewedBy = strings.TrimSpace(reviewerID)
	p.ReviewedAt = now
	p.UpdatedAt = now
	return nil
}

// ReturnForRevision registra a devolutiva obrigatória e mantém o plano em rascunho.
func (p *Plan) ReturnForRevision(comment string, dueAt *time.Time, reviewerID string, now time.Time) error {
	if err := p.EnsureMutable(); err != nil {
		return err
	}
	if strings.TrimSpace(comment) == "" {
		return Invalid("comentário pedagógico é obrigatório na devolutiva", FieldError{Field: "comment", Reason: "required"})
	}
	if p.Status != StatusDraft {
		return Conflict("apenas rascunhos podem ser devolvidos para revisão")
	}
	if err := p.RecordReview(comment, dueAt, reviewerID, now); err != nil {
		return err
	}
	p.AwaitingReview = false
	return nil
}

// HiddenFromSchoolView diz se o plano é um rascunho ainda não enviado para
// aprovação, que a gestão da escola (coordenação e direção) não enxerga.
func (p *Plan) HiddenFromSchoolView() bool {
	return p.Status == StatusDraft && !p.AwaitingReview
}

// SubmitForReview marca o rascunho como pendente na fila do coordenador.
func (p *Plan) SubmitForReview(now time.Time) error {
	if err := p.EnsureMutable(); err != nil {
		return err
	}
	if p.Status != StatusDraft {
		return Conflict("apenas rascunhos podem ser enviados para aprovação")
	}
	p.AwaitingReview = true
	p.UpdatedAt = now
	return nil
}

func copyTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}
