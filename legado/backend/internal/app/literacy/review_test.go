package literacy

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// recorder guarda as entradas de auditoria.
type recorder struct{ entries []string }

func (r *recorder) Record(_ context.Context, _ lessonplan.Actor, e audit.Entry) {
	r.entries = append(r.entries, e.Action)
}

// I + J: revisar, publicar, aluno vê só o publicado, reescrever com a mesma
// versão de rubrica mesmo depois de a rubrica mudar.
func TestReviewPublishRewrite(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	rec := &recorder{}
	f.s.audit = rec
	sub := f.submit(t, "al1")
	f.drain(t)

	pending, err := f.s.PendingReviews(ctx, prof)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pendentes = %d %v", len(pending), err)
	}
	if other, _ := f.s.PendingReviews(ctx, prof2); len(other) != 0 {
		t.Fatal("outro professor vê a fila")
	}
	id := pending[0].Result.ID
	key := pending[0].Result.Final.Criteria[0].Key
	if _, err := f.s.ReviewResult(ctx, prof2, id, lit.ReviewInput{}); lessonplan.CodeOf(err) != lessonplan.CodeNotFound && lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("outro professor revisa = %v", err)
	}
	v, err := f.s.ReviewResult(ctx, prof, id, lit.ReviewInput{Criteria: []lit.CriterionEdit{{Key: key, LevelCode: lit.LevelAvancado}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.GetResult(ctx, student("al1"), id); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno lê correção pendente = %v", err)
	}
	if _, err := f.s.PublishResult(ctx, prof, id); err != nil {
		t.Fatal(err)
	}
	if len(rec.entries) != 1 || rec.entries[0] != "letramento.publicar" {
		t.Fatalf("auditoria = %v", rec.entries)
	}
	got, err := f.s.GetResult(ctx, student("al1"), id)
	if err != nil || got.Result.Score != v.Result.Score {
		t.Fatalf("aluno lê publicada = %v", err)
	}
	if n, _ := f.repo.ListNotifications(ctx, "sch_a", "al1", 10); len(n) != 2 { // atividade + feedback
		t.Fatalf("avisos da aluna = %d", len(n))
	}

	// A rubrica muda depois da publicação: a reescrita continua na versão 1.
	cp, _ := f.s.DuplicateRubric(ctx, prof, "rub_didax_ei_narrativo_v1")
	_ = cp
	original := sub.CurrentVersionID
	sub, err = f.s.StartRewrite(ctx, student("al1"), sub.ID)
	if err != nil || !sub.Rewriting {
		t.Fatalf("abrir reescrita = %v", err)
	}
	sub, _ = f.s.SaveDraft(ctx, student("al1"), sub.ID, texto+" Depois eles voltavam para casa felizes com os peixes.", sub.DraftVersion)
	if sub, err = f.s.Submit(ctx, student("al1"), sub.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	view, _ := f.s.GetSubmission(ctx, prof, sub.ID)
	if len(view.Versions) != 2 || view.Versions[0].ID != original || view.Versions[1].Source != lit.SourceRewrite {
		t.Fatalf("versões = %+v", view.Versions)
	}
	if view.Versions[0].Content != texto {
		t.Fatal("a versão original mudou")
	}
	for _, r := range view.Results {
		if r.RubricVersion != 1 {
			t.Fatalf("correção com versão de rubrica %d", r.RubricVersion)
		}
	}
	if _, err := f.s.StartRewrite(ctx, student("al1"), sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("reescrever antes da nova publicação = %v", err)
	}
}

// RV-05: publicar em lote pula quem pede atenção.
func TestPublishBatchSkipsAttention(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	f.submit(t, "al1")
	f.drain(t)
	f.ai.Literacy.LowConfidence = true
	f.submit(t, "al2")
	f.drain(t)
	pending, _ := f.s.PendingReviews(ctx, prof)
	if len(pending) != 2 || !pending[0].Result.NeedsAttention {
		t.Fatalf("fila: a que pede atenção vem primeiro: %+v", pending)
	}
	ids := []string{pending[0].Result.ID, pending[1].Result.ID}
	published, skipped, _ := f.s.PublishBatch(ctx, prof, ids)
	if len(published) != 1 || len(skipped) != 1 || skipped[0] != pending[0].Result.ID {
		t.Fatalf("lote: publicadas %v puladas %v", published, skipped)
	}
	left, _ := f.s.results.ListLiteracyResults(ctx, "sch_a", ports.ResultFilter{Status: lit.ReviewPending})
	if len(left) != 1 {
		t.Fatalf("pendentes depois do lote = %d", len(left))
	}
}
