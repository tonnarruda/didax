package literacy

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// D-17: sair da página entrega a redação digitada do jeito que está; vazia,
// fica "sem texto" e não vai para a IA.
func TestLeaveSubmission(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	// Curta (abaixo de 20 palavras): o envio normal recusa, sair entrega.
	sub, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	short := "Era uma vez um menino."
	if _, err := f.s.Submit(ctx, student("al1"), sub.ID); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("envio vazio = %v", err)
	}
	got, err := f.s.LeaveSubmission(ctx, student("al1"), sub.ID, &short, sub.DraftVersion)
	if err != nil || got.Status != lit.SubmissionSubmitted || !got.LeftPage || got.NoText || got.CurrentVersionID == "" {
		t.Fatalf("sair com texto curto = %+v %v", got, err)
	}
	// De novo (duas abas): não erra, não duplica.
	if again, err := f.s.LeaveSubmission(ctx, student("al1"), sub.ID, nil, 0); err != nil || again.VersionCount != 1 {
		t.Fatalf("sair duas vezes = %+v %v", again, err)
	}
	// Vazia: sem versão, sem IA.
	empty, _ := f.s.OpenSubmission(ctx, student("al2"), f.act.ID)
	blank := "   "
	got, err = f.s.LeaveSubmission(ctx, student("al2"), empty.ID, &blank, empty.DraftVersion)
	if err != nil || !got.NoText || got.CurrentVersionID != "" || got.AwaitingTeacherAI() {
		t.Fatalf("sair sem texto = %+v %v", got, err)
	}
	res, err := f.s.CorrectWithAI(ctx, prof, []string{sub.ID, empty.ID})
	if err != nil || len(res.Queued) != 1 || res.Skipped[empty.ID] != "entregue sem texto" {
		t.Fatalf("corrigir com IA = %+v %v", res, err)
	}
	// Um aluno não entrega a produção de outro.
	if _, err := f.s.LeaveSubmission(ctx, student("al1"), empty.ID, nil, 0); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("sair pela produção de outro = %v", err)
	}
}

// D-17: sem sinal do aluno por 10 minutos, a redação digitada é entregue;
// quem só abriu a página (nada digitado) não entrega nada; o sinal de
// presença adia a entrega.
func TestCloseIdleDrafts(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	f := newFlow(t)
	status := func(id string) *lit.Submission {
		got, _ := f.repo.FindWritingSubmission(ctx, "sch_a", id)
		return got
	}
	typed, _ := f.s.OpenSubmission(ctx, student("al1"), f.act.ID)
	typed, _ = f.s.SaveDraft(ctx, student("al1"), typed.ID, "Começo da minha redação", typed.DraftVersion)
	opened, _ := f.s.OpenSubmission(ctx, student("al2"), f.act.ID)

	f.clock.Advance(9 * time.Minute)
	if n := f.s.CloseIdleDrafts(ctx, log); n != 0 {
		t.Fatalf("entregou antes dos 10 min: %d", n)
	}
	f.clock.Advance(2 * time.Minute)
	if n := f.s.CloseIdleDrafts(ctx, log); n != 1 {
		t.Fatalf("entregues = %d, quer 1", n)
	}
	if got := status(typed.ID); got.Status != lit.SubmissionSubmitted || !got.LeftPage {
		t.Fatalf("digitada parada = %s, saída %v", got.Status, got.LeftPage)
	}
	if got := status(opened.ID); got.Status != lit.SubmissionDraft {
		t.Fatalf("só aberta foi entregue: %s", got.Status)
	}

	// al2 digita e continua dando sinal: não é entregue.
	present, _ := f.s.SaveDraft(ctx, student("al2"), opened.ID, "Estou pensando ainda", opened.DraftVersion)
	f.clock.Advance(9 * time.Minute)
	if err := f.s.TouchSubmission(ctx, student("al2"), present.ID); err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(2 * time.Minute) // 11 min sem salvar, sinal há 2 min
	if n := f.s.CloseIdleDrafts(ctx, log); n != 0 || status(present.ID).Status != lit.SubmissionDraft {
		t.Fatalf("entregou com o aluno na página: %d", n)
	}
	f.clock.Advance(10 * time.Minute) // parou de dar sinal
	if n := f.s.CloseIdleDrafts(ctx, log); n != 1 {
		t.Fatalf("entregues = %d, quer 1", n)
	}
}
