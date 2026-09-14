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
	p := &Plan{Status: StatusDraft, AwaitingReview: true}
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
	if p.AwaitingReview {
		t.Fatal("devolutiva deve tirar o plano da fila de aprovação")
	}
}

func TestSubmitForReviewRequiresDraft(t *testing.T) {
	now := time.Now().UTC()
	p := &Plan{Status: StatusDraft}
	if err := p.SubmitForReview(now); err != nil {
		t.Fatalf("SubmitForReview: %v", err)
	}
	if !p.AwaitingReview {
		t.Fatal("AwaitingReview deveria ser true")
	}
	published := &Plan{Status: StatusPublished}
	if err := published.SubmitForReview(now); CodeOf(err) != CodeConflict {
		t.Fatalf("publicado = %v", err)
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
