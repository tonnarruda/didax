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
	// Devolvido sai da fila até o professor reenviar (BACKLOG P0-4).
	p.SubmittedAt = nil
	return nil
}

// SubmitForReview envia o rascunho para a fila de aprovação da coordenação
// (BACKLOG P0-4). Reenviar depois de uma devolutiva é permitido.
func (p *Plan) SubmitForReview(now time.Time) error {
	if err := p.EnsureMutable(); err != nil {
		return err
	}
	if p.Status != StatusDraft {
		return Conflict("apenas rascunhos podem ser enviados para aprovação")
	}
	if err := p.ReadyForReview(); err != nil {
		return err
	}
	if p.SubmittedAt != nil {
		return Conflict("o plano já foi enviado e aguarda a coordenação")
	}
	t := now
	p.SubmittedAt = &t
	p.UpdatedAt = now
	return nil
}

// ReadyForReview é o conteúdo mínimo para enviar ou aprovar (BACKLOG-PILOTO,
// decisão de 2026-11-08): título, ao menos um objetivo e ao menos uma etapa
// ou atividade. É o mínimo para o aluno ver uma aula, não um título solto.
func (p *Plan) ReadyForReview() error {
	var fields []FieldError
	if strings.TrimSpace(p.Info.Title) == "" {
		fields = append(fields, FieldError{Field: "info.title", Reason: "required"})
	}
	if !hasText(p.Content.Objectives) {
		fields = append(fields, FieldError{Field: "content.objectives", Reason: "required"})
	}
	if len(p.Content.Stages) == 0 && len(p.Content.Activities) == 0 {
		fields = append(fields, FieldError{Field: "content.stages", Reason: "required"})
	}
	if len(fields) == 0 {
		return nil
	}
	return Invalid("plano incompleto: "+missingLabel(fields), fields...)
}

func hasText(items []string) bool {
	for _, s := range items {
		if strings.TrimSpace(s) != "" {
			return true
		}
	}
	return false
}

func missingLabel(fields []FieldError) string {
	labels := map[string]string{
		"info.title":         "título",
		"content.objectives": "ao menos um objetivo",
		"content.stages":     "ao menos uma etapa ou atividade",
	}
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		out = append(out, labels[f.Field])
	}
	return "preencha " + strings.Join(out, ", ")
}

// AwaitingReview indica se o plano está na fila de aprovação.
func (p *Plan) AwaitingReview() bool {
	return p.Status == StatusDraft && p.SubmittedAt != nil
}

func copyTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}
