package literacy

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func testActivity(t *testing.T) *ReadingActivity {
	t.Helper()
	now := time.Now()
	text, _ := NewReadingText("rt", "sch", "u", ReadingTextInput{Title: "O rio", Content: strings.Repeat("O menino foi ao rio pescar com o avô. ", 10), Grade: "EF2"}, now)
	a, err := NewReadingActivity("ra", "sch", "u", text, ReadingActivityInput{Kind: ReadingTest, ClassIDs: []string{"c"},
		Words: strings.Fields("casa bola sapo mala dado gato pato rato vaca fada mesa"), Pseudowords: strings.Fields("bapo cuta delo fime gosa hupa"),
		Questions: []ReadingQuestion{{ID: "q1", Kind: "mcq", Prompt: "Quem pescava?", Choices: []string{"O menino", "A mãe"}, Answer: 0}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestReadingAttemptFlow(t *testing.T) {
	now := time.Now()
	a := testActivity(t)
	at := NewReadingAttempt("rat", "sch", a.ID, "al", "Ana", "c", "EF2", now)
	if _, err := at.RecordPart(a, PartText, "k1", "audio/webm", 30, now); err != nil {
		t.Fatal(err)
	}
	if err := at.Submit(a, now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("enviar sem todas as partes = %v", err)
	}
	old, _ := at.RecordPart(a, PartText, "k2", "audio/webm", 30, now)
	if old != "k1" {
		t.Fatalf("regravar devolve o áudio antigo: %q", old)
	}
	_, _ = at.RecordPart(a, PartWords, "kw", "audio/webm", 60, now)
	_, _ = at.RecordPart(a, PartPseudowords, "kp", "audio/webm", 60, now)
	zero := 0
	if err := at.Answer(a, []ReadingAnswer{{QuestionID: "q1", Choice: &zero}}, now); err != nil {
		t.Fatal(err)
	}
	if s := at.ComprehensionScore(); s == nil || *s != 1 {
		t.Fatalf("compreensão = %v", s)
	}
	if err := at.Submit(a, now); err != nil {
		t.Fatal(err)
	}
	_ = at.ApplyRecognition(a, PartWords, Recognition{Words: words(strings.Join(a.Words, " "), 0.9)}, DefaultConfidencePolicy, now)
	_ = at.ApplyRecognition(a, PartPseudowords, Recognition{Words: words(strings.Join(a.Pseudowords, " "), 0.9)}, DefaultConfidencePolicy, now)
	if at.Status != ReadingSubmitted {
		t.Fatal("completou antes da última parte")
	}
	// Texto lido devagar: 20 palavras em 60 s → iniciante (11 palavras e 6 pseudopalavras).
	slow := []RecognizedWord{}
	for i, w := range TokenizeReference(a.Text.Content)[:20] {
		slow = append(slow, RecognizedWord{Text: w, Start: float64(i) * 3, End: float64(i)*3 + 0.4, Confidence: 0.9})
	}
	_ = at.ApplyRecognition(a, PartText, Recognition{Words: slow}, DefaultConfidencePolicy, now)
	if at.Status != ReadingCompleted || at.Profile != ReaderBeginner || at.ProfileNeedsConfirm {
		t.Fatalf("perfil = %s confirmar=%v status=%s", at.Profile, at.ProfileNeedsConfirm, at.Status)
	}
	// Ajuste do professor: registrado e recalcula.
	if err := at.AdjustCounts(a, PartPseudowords, CountsEdit{Correct: 3, Omissions: 3}, "prof", "o reconhecedor aceitou pseudopalavra errada", now); err != nil {
		t.Fatal(err)
	}
	if at.Profile != PreReader4 || !at.ProfileNeedsConfirm || len(at.Adjustments) != 2 {
		t.Fatalf("depois do ajuste: perfil %s, ajustes %d", at.Profile, len(at.Adjustments))
	}
	if err := at.Publish("prof", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("publicar sem confirmar Pré-leitor = %v", err)
	}
	if err := at.ConfirmProfile(PreReader3, "prof", now); err != nil {
		t.Fatal(err)
	}
	if err := at.Publish("prof", now); err != nil || at.Status != ReadingPublished {
		t.Fatalf("publicar = %v", err)
	}
}

// D-05: no 3º ano a leitura mede, mas não dá perfil.
func TestReadingNoProfileOutsideSecondGrade(t *testing.T) {
	now := time.Now()
	a := testActivity(t)
	at := NewReadingAttempt("rat", "sch", a.ID, "al", "Ana", "c", "EF3", now)
	for _, p := range a.Parts() {
		_, _ = at.RecordPart(a, p, "k"+string(p), "audio/webm", 50, now)
	}
	_ = at.Submit(a, now)
	for _, p := range a.Parts() {
		_ = at.ApplyRecognition(a, p, Recognition{Words: words(a.Reference(p), 0.9)}, DefaultConfidencePolicy, now)
	}
	if at.Status != ReadingCompleted || at.Profile != "" || at.ProfileScale != "" {
		t.Fatalf("3º ano com perfil: %+v", at.Profile)
	}
	if err := at.ConfirmProfile(ReaderFluent, "prof", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("confirmar perfil no 3º ano = %v", err)
	}
}

// T02: a parte guarda modelo, versão e transcrição original, e o ajuste não mexe nela.
func TestReadingAnalysisIsRecordedAndKept(t *testing.T) {
	now := time.Now()
	a := testActivity(t)
	at := NewReadingAttempt("rat", "sch", a.ID, "al", "Ana", "c", "EF3", now)
	for _, p := range a.Parts() {
		_, _ = at.RecordPart(a, p, "k", "audio/webm", 50, now)
	}
	_ = at.Submit(a, now)
	for _, p := range a.Parts() {
		if err := at.ApplyRecognition(a, p, Recognition{Model: "m1", Transcript: "O menino.", Words: words("o menino", 0.9)}, DefaultConfidencePolicy, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := at.AdjustCounts(a, PartText, CountsEdit{Correct: 1}, "prof", "ouvi de novo", now); err != nil {
		t.Fatal(err)
	}
	r, _ := at.PartResult(PartText)
	want := ReadingAnalysis{Model: "m1", Version: ReadingAnalysisVersion, Transcript: "O menino.", At: now}
	if r.Analysis == nil || *r.Analysis != want || len(r.Words) != 2 {
		t.Fatalf("análise = %+v, palavras = %d", r.Analysis, len(r.Words))
	}
}
