package lessonplan

import (
	"strings"
	"testing"
	"time"
)

func TestRecordReviewStoresCommentAndDue(t *testing.T) {
	p := &Plan{Status: StatusDraft}
	now := time.Date(2026, 9, 8, 12, 0, 0, 0, time.UTC)
	due := now.Add(48 * time.Hour)
	if err := p.RecordReview("ajuste a BNCC", &due, "usr_coord", now); err != nil {
		t.Fatalf("RecordReview: %v", err)
	}
	if p.ReviewComment != "ajuste a BNCC" || p.ReviewedBy != "usr_coord" || p.ReviewedAt != now {
		t.Fatalf("review = %+v", p)
	}
	if p.ReviewDueAt == nil || !p.ReviewDueAt.Equal(due) {
		t.Fatalf("due = %v", p.ReviewDueAt)
	}
}

func TestRecordReviewRejectsTooLongComment(t *testing.T) {
	p := &Plan{Status: StatusDraft}
	long := strings.Repeat("a", maxListItemLen+1)
	if err := p.RecordReview(long, nil, "usr_coord", time.Now()); CodeOf(err) != CodeValidation {
		t.Fatalf("RecordReview longo = %v", err)
	}
}

func TestReturnForRevisionRequiresComment(t *testing.T) {
	p := &Plan{Status: StatusDraft}
	now := time.Now()
	if err := p.ReturnForRevision("  ", nil, "usr_coord", now); CodeOf(err) != CodeValidation {
		t.Fatalf("comentário vazio = %v", err)
	}
	if err := p.ReturnForRevision("refaça os objetivos", nil, "usr_coord", now); err != nil {
		t.Fatalf("ReturnForRevision: %v", err)
	}
	if p.Status != StatusDraft {
		t.Fatalf("status = %s, quer draft", p.Status)
	}
	if p.ReviewComment != "refaça os objetivos" {
		t.Fatalf("comment = %q", p.ReviewComment)
	}
}

func TestReturnForRevisionRejectsTrashed(t *testing.T) {
	p := &Plan{Status: StatusTrashed}
	if err := p.ReturnForRevision("x", nil, "usr_coord", time.Now()); CodeOf(err) != CodeConflict {
		t.Fatalf("lixeira = %v", err)
	}
}

func TestHandoffCloneIsolatesSlices(t *testing.T) {
	h := Handoff{
		Module: "avaliacoes",
		Seed: HandoffSeed{
			Title: "T", Objectives: []string{"o"}, Outline: []string{"a"},
			Skills: []BNCCRef{{Code: "EF01"}},
		},
	}
	c := h.Clone()
	c.Seed.Objectives[0] = "mutado"
	c.Seed.Skills[0].Code = "X"
	if h.Seed.Objectives[0] != "o" || h.Seed.Skills[0].Code != "EF01" {
		t.Fatalf("clone vazou: %+v", h.Seed)
	}
}

func TestValidHandoffModule(t *testing.T) {
	if !ValidHandoffModule("avaliacoes") || !ValidHandoffModule("slides") {
		t.Fatal("módulos conhecidos deveriam ser válidos")
	}
	if ValidHandoffModule("") || ValidHandoffModule("fluencia") {
		t.Fatal("módulo desconhecido deveria ser inválido")
	}
}

// BACKLOG P0-4: estado "enviado para aprovação".
func TestSubmitForReviewLifecycle(t *testing.T) {
	now := time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC)
	p := draft()
	p.Content.Objectives = []string{"Identificar as causas"}
	p.Content.Stages = []Stage{{Name: "Desenvolvimento", DurationMinutes: 30}}
	if p.AwaitingReview() {
		t.Fatal("rascunho novo não aguarda revisão")
	}
	if err := p.SubmitForReview(now); err != nil || !p.AwaitingReview() {
		t.Fatalf("enviar = %v, aguardando=%v", err, p.AwaitingReview())
	}
	if err := p.SubmitForReview(now); CodeOf(err) != CodeConflict {
		t.Fatalf("reenviar sem devolutiva = %v", err)
	}
	if err := p.ReturnForRevision("inclua a BNCC", nil, "usr_coord", now); err != nil || p.AwaitingReview() {
		t.Fatalf("devolver = %v, aguardando=%v", err, p.AwaitingReview())
	}
	if err := p.SubmitForReview(now); err != nil {
		t.Fatalf("reenviar após devolutiva = %v", err)
	}
	if err := p.Publish(now); err != nil || p.AwaitingReview() || p.SubmittedAt != nil {
		t.Fatalf("publicar não limpou o envio: %v %+v", err, p.SubmittedAt)
	}
	if err := p.SubmitForReview(now); CodeOf(err) != CodeConflict {
		t.Fatalf("enviar publicado = %v", err)
	}

	untitled := draft()
	untitled.Info.Title = "  "
	if err := untitled.SubmitForReview(now); CodeOf(err) != CodeValidation {
		t.Fatalf("sem título = %v", err)
	}
	archived := draft()
	_ = archived.Archive(now)
	if err := archived.SubmitForReview(now); err == nil {
		t.Fatal("arquivado não pode ser enviado")
	}
}

// Conteúdo mínimo (decisão de 2026-11-08): título, objetivo e etapa ou atividade.
func TestReadyForReviewMinimumContent(t *testing.T) {
	now := time.Date(2026, 11, 8, 10, 0, 0, 0, time.UTC)
	p := draft()
	p.Content = Content{Objectives: []string{"  "}}
	err := p.SubmitForReview(now)
	if CodeOf(err) != CodeValidation || p.AwaitingReview() {
		t.Fatalf("sem objetivo e sem etapa deveria recusar: %v", err)
	}
	if !strings.Contains(err.Error(), "ao menos um objetivo") || !strings.Contains(err.Error(), "etapa ou atividade") {
		t.Fatalf("mensagem deveria dizer o que falta: %v", err)
	}
	p.Content.Objectives = []string{"Ler o mapa"}
	if err := p.SubmitForReview(now); CodeOf(err) != CodeValidation {
		t.Fatalf("sem etapa nem atividade deveria recusar: %v", err)
	}
	// Atividade basta no lugar da etapa.
	p.Content.Activities = []Activity{{Title: "Leitura em dupla"}}
	if err := p.SubmitForReview(now); err != nil {
		t.Fatalf("objetivo + atividade deveria bastar: %v", err)
	}
}
