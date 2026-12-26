package literacy

import (
	"context"
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/adapters/stt"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

var testWords = strings.Fields("casa bola sapo mala dado gato pato rato vaca fada mesa")
var testPseudo = strings.Fields("bapo cuta delo fime gosa hupa")

func readingTest(t *testing.T, f *flow) *lit.ReadingActivity {
	t.Helper()
	ctx := context.Background()
	texts, err := f.s.ListReadingTexts(ctx, prof, ports.ReadingTextFilter{Grade: "EF2"})
	if err != nil || len(texts) == 0 {
		t.Fatalf("textos do 2º ano = %v %v", texts, err)
	}
	a, err := f.s.CreateReadingActivity(ctx, prof, lit.ReadingActivityInput{TextID: texts[0].ID, Kind: lit.ReadingTest, ClassIDs: []string{"cls_2a"},
		Words: testWords, Pseudowords: testPseudo,
		Questions: []lit.ReadingQuestion{{Kind: "mcq", Prompt: "Quem deu a pipa?", Choices: []string{"O avô", "A mãe"}, Answer: 0}}}, true)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// FL-03..09: grava, envia, reconhece, sugere perfil, ajusta, confirma, publica.
func TestReadingFluencyFlow(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	speech := f.s.speech.(*stt.Fake)
	a := readingTest(t, f)
	if _, err := f.s.CreateReadingActivity(ctx, prof, lit.ReadingActivityInput{TextID: a.TextID, ClassIDs: []string{"cls_7b"}}, true); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("publicar na turma de outro professor = %v", err)
	}
	at, err := f.s.OpenReadingAttempt(ctx, student("al6"), a.ID)
	if err != nil || at.Grade != "EF2" {
		t.Fatalf("abrir = %+v %v", at, err)
	}
	if _, err := f.s.OpenReadingAttempt(ctx, student("al1"), a.ID); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("aluno de outra turma abre = %v", err)
	}
	for _, p := range a.Parts() {
		if at, err = f.s.RecordReadingPart(ctx, student("al6"), at.ID, p, []byte("OggS fake audio"), "audio/webm", 50); err != nil {
			t.Fatal(err)
		}
	}
	zero := 0
	if at, err = f.s.AnswerReading(ctx, student("al6"), at.ID, []lit.ReadingAnswer{{QuestionID: "q1", Choice: &zero}}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SubmitReading(ctx, student("al6"), at.ID); err != nil {
		t.Fatal(err)
	}
	// O fake "lê" as palavras, as pseudopalavras e o começo do texto (rápido e certo).
	speech.Text = strings.Join(testWords, " ") + " " + strings.Join(testPseudo, " ")
	f.drain(t)
	got, act, err := f.s.GetReadingAttempt(ctx, prof, at.ID)
	if err != nil || got.Status != lit.ReadingCompleted || act.ID != a.ID {
		t.Fatalf("depois da fila = %+v %v", got, err)
	}
	w, _ := got.PartResult(lit.PartWords)
	if w.Metrics.Correct != len(testWords) {
		t.Fatalf("palavras corretas = %d", w.Metrics.Correct)
	}
	if w.Analysis == nil || w.Analysis.Model != "fake" || w.Analysis.Transcript != speech.Text || w.Analysis.Version != lit.ReadingAnalysisVersion {
		t.Fatalf("análise = %+v", w.Analysis)
	}
	if c := w.Metrics.Confidence; c == nil || c.ReviewBelow != 70 {
		t.Fatalf("confiança = %+v", c)
	}
	if got.Profile != lit.ReaderBeginner {
		t.Fatalf("perfil = %s", got.Profile)
	}
	if _, err := f.s.AdjustReadingCounts(ctx, prof2, at.ID, lit.PartPseudowords, lit.CountsEdit{Correct: 2}, "x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor ajusta = %v", err)
	}
	got, err = f.s.AdjustReadingCounts(ctx, prof, at.ID, lit.PartPseudowords, lit.CountsEdit{Correct: 2, Substitutions: 4}, "pseudopalavras lidas como palavras reais")
	if err != nil || got.Profile != lit.PreReader4 || !got.ProfileNeedsConfirm {
		t.Fatalf("ajuste = %+v %v", got, err)
	}
	if _, err := f.s.PublishReading(ctx, prof, at.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("publicar sem confirmar = %v", err)
	}
	if _, err := f.s.ConfirmReadingProfile(ctx, prof, at.ID, lit.PreReader4); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.PublishReading(ctx, prof, at.ID); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("publicar com a análise em andamento = %v", err)
	}
	f.drain(t)
	if _, err := f.s.PublishReading(ctx, prof, at.ID); err != nil {
		t.Fatal(err)
	}
	if data, _, err := f.s.ReadingAudio(ctx, student("al6"), at.ID, lit.PartText, 0); err != nil || len(data) == 0 {
		t.Fatalf("aluno ouve a própria gravação = %v", err)
	}
	hist, err := f.s.StudentReadingHistory(ctx, student("al6"), "al6")
	if err != nil || len(hist) != 1 {
		t.Fatalf("histórico = %d %v", len(hist), err)
	}
	// Rejeitar tira do aluno e dos indicadores; só quem avalia pode.
	if _, err := f.s.RejectReading(ctx, prof2, at.ID, "x"); lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		t.Fatalf("outro professor rejeita = %v", err)
	}
	if _, err := f.s.RejectReading(ctx, student("al6"), at.ID, "x"); err == nil {
		t.Fatal("aluno rejeitou a leitura")
	}
	if _, err := f.s.ReviewReadingWords(ctx, student("al6"), at.ID, lit.PartText, []lit.WordEdit{{Op: lit.OpCorrect}}, 0, "x"); err == nil {
		t.Fatal("aluno corrigiu a própria leitura")
	}
	if _, err := f.s.RejectReading(ctx, prof, at.ID, "ruído"); err != nil {
		t.Fatal(err)
	}
	if hist, _ := f.s.StudentReadingHistory(ctx, prof, "al6"); len(hist) != 0 {
		t.Fatalf("rejeitada ficou no histórico = %d", len(hist))
	}
	list, _ := f.s.ListReadingAttempts(ctx, prof, a.ID)
	if len(list) != 1 {
		t.Fatalf("relatório = %d", len(list))
	}
}

// Sem reconhecedor: a leitura fica medida com zero palavras, pedindo revisão.
func TestReadingWithoutSpeech(t *testing.T) {
	ctx := context.Background()
	f := newFlow(t)
	f.s.speech = nil
	texts, _ := f.s.ListReadingTexts(ctx, prof, ports.ReadingTextFilter{Grade: "EF2"})
	a, err := f.s.CreateReadingActivity(ctx, prof, lit.ReadingActivityInput{TextID: texts[0].ID, ClassIDs: []string{"cls_2a"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	at, _ := f.s.OpenReadingAttempt(ctx, student("al6"), a.ID)
	_, _ = f.s.RecordReadingPart(ctx, student("al6"), at.ID, lit.PartText, []byte("OggS fake"), "audio/webm", 40)
	_, _ = f.s.SubmitReading(ctx, student("al6"), at.ID)
	f.drain(t)
	got, _, _ := f.s.GetReadingAttempt(ctx, prof, at.ID)
	tx, _ := got.PartResult(lit.PartText)
	if got.Status != lit.ReadingCompleted || !got.NeedsReview || !strings.Contains(strings.Join(tx.Metrics.ReviewReasons, " "), "não configurado") {
		t.Fatalf("sem reconhecedor = %+v", got)
	}
	if tx.Analysis == nil || tx.Analysis.Model != "" || tx.Metrics.Confidence != nil {
		t.Fatalf("sem reconhecedor não há modelo: %+v", tx.Analysis)
	}
	if got.Profile != "" {
		t.Fatal("leitura simples não tem perfil")
	}
}
