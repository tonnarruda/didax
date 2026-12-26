package literacy

import (
	"context"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/stt"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Leitura simples do 2º ano, lida inteira e certa pelo reconhecedor simulado.
func readOnce(t *testing.T, f *flow) *lit.ReadingAttempt {
	t.Helper()
	ctx := context.Background()
	texts, _ := f.s.ListReadingTexts(ctx, prof, ports.ReadingTextFilter{Grade: "EF2"})
	a, err := f.s.CreateReadingActivity(ctx, prof, lit.ReadingActivityInput{TextID: texts[0].ID, ClassIDs: []string{"cls_2a"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	f.s.speech.(*stt.Fake).Text = a.Text.Content
	at, _ := f.s.OpenReadingAttempt(ctx, student("al6"), a.ID)
	if _, err := f.s.RecordReadingPart(ctx, student("al6"), at.ID, lit.PartText, []byte("OggS fake"), "audio/webm", 40); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SubmitReading(ctx, student("al6"), at.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	return f.reload(t, at.ID)
}

func (f *flow) reload(t *testing.T, id string) *lit.ReadingAttempt {
	t.Helper()
	got, _, err := f.s.GetReadingAttempt(context.Background(), prof, id)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestReadingDiagnosisFlow(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	at := readOnce(t, f)
	if d := at.Diagnosis; d == nil || d.Status != lit.DiagnosisDone || !d.Apt() || d.Model != "fake" || f.ai.Literacy.DiagnoseCalls != 1 {
		t.Fatalf("diagnóstico = %+v", at.Diagnosis)
	}
	if in := f.ai.Literacy.LastReading; in.Mark == nil || in.Mark.WCPM != 65 || len(in.Deviations) != 0 || in.Grade != "2º ano" {
		t.Fatalf("pedido à IA = %+v", in)
	}
	// Corrigir palavra muda a medida: a análise é refeita.
	edits := []lit.WordEdit{}
	for i := range 10 {
		edits = append(edits, lit.WordEdit{Index: i, Op: lit.OpSubstitution, Read: "pato"})
	}
	if at, err := f.s.ReviewReadingWords(ctx, prof, at.ID, lit.PartText, edits, 0, "ouvi"); err != nil || at.Diagnosis.Status != lit.DiagnosisPending {
		t.Fatalf("correção = %v", err)
	}
	f.drain(t)
	at = f.reload(t, at.ID)
	if at.Diagnosis.Apt() || len(f.ai.Literacy.LastReading.Deviations) != 10 {
		t.Fatalf("depois da correção = %+v", at.Diagnosis)
	}
	if _, err := f.s.DiagnoseReading(ctx, prof, at.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("repetir análise pronta = %v", err)
	}
	if _, err := f.s.SetReadingLevel(ctx, prof2, at.ID, lit.LevelFluent, "x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor muda a categoria = %v", err)
	}
	if _, err := f.s.SetReadingLevel(ctx, student("al6"), at.ID, lit.LevelFluent, "x"); err == nil {
		t.Fatal("aluno mudou a própria categoria")
	}
	if at, err := f.s.SetReadingLevel(ctx, prof, at.ID, lit.LevelFluent, "ouvi a gravação"); err != nil || !at.Diagnosis.Apt() || at.Diagnosis.SetBy != prof.UserID {
		t.Fatalf("decisão do professor = %v", err)
	}
}

// Resposta que contraria os cortes não chega à tela: falha, e o professor pode
// tentar de novo.
func TestReadingDiagnosisRefusedAndRetried(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	f.ai.Literacy.ReadingLevel = lit.LevelPreReader
	at := readOnce(t, f)
	for range 4 { // a nova tentativa espera na fila
		f.clock.T = f.clock.T.Add(20 * 60 * 1e9)
		f.drain(t)
	}
	at = f.reload(t, at.ID)
	if at.Diagnosis.Status != lit.DiagnosisFailed || at.Diagnosis.Level != "" || f.ai.Literacy.DiagnoseCalls != 2 || at.Status != lit.ReadingCompleted {
		t.Fatalf("recusada = %+v, chamadas %d", at.Diagnosis, f.ai.Literacy.DiagnoseCalls)
	}
	f.ai.Literacy.ReadingLevel = ""
	if _, err := f.s.DiagnoseReading(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if at = f.reload(t, at.ID); !at.Diagnosis.Apt() {
		t.Fatalf("nova tentativa = %+v", at.Diagnosis)
	}
}
