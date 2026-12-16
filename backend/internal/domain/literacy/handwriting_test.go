package literacy

import (
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func TestJoinTranscription(t *testing.T) {
	text, conf := JoinTranscription([]TranscriptionLine{{"Era uma vez", 0.95}, {"", 1}, {"um menino", 0.9}})
	if text != "Era uma vez\n\num menino" || conf != 0.9 {
		t.Fatalf("texto %q confiança %v", text, conf)
	}
	_, conf = JoinTranscription([]TranscriptionLine{{"o [ilegível] foi", 0.99}})
	if conf != IllegibleCap {
		t.Fatalf("ilegível não rebaixou: %v", conf)
	}
	if text, conf := JoinTranscription(nil); text != "" || conf != 0 {
		t.Fatal("transcrição vazia")
	}
}

func TestEditRatio(t *testing.T) {
	if r := EditRatio("a b c d e f g h i j", "a b c d e f g h i j"); r != 0 {
		t.Fatalf("igual = %v", r)
	}
	if r := EditRatio("a b c d e f g h i j", "a b c d e f g h i X"); r != 0.1 {
		t.Fatalf("uma troca em dez = %v", r)
	}
	if r := EditRatio("a b c d e f g h i j", "a b c X Y Z g h i j"); r != 0.3 {
		t.Fatalf("três trocas em dez = %v", r)
	}
}

func handwrittenSub(t *testing.T, now time.Time) *Submission {
	t.Helper()
	s := NewSubmission("sub", "sch", "act", "al", "Ana", "c1", now)
	if _, err := s.AttachFiles([]string{"k1"}, []string{"image/jpeg"}, "al", now); err != nil {
		t.Fatal(err)
	}
	if err := s.SubmitHandwritten(false, now); err != nil {
		t.Fatal(err)
	}
	if s.Status != SubmissionSubmitted || !s.NeedsTranscription() {
		t.Fatalf("entregue = %s (D-18: a leitura espera o professor)", s.Status)
	}
	if err := s.StartTranscription(now); err != nil {
		t.Fatal(err)
	}
	return s
}

// MS-13, MS-14, MS-20, MS-21.
func TestHandwritingFlow(t *testing.T) {
	now := time.Now()
	text := strings.Repeat("palavra ", 30)
	s := handwrittenSub(t, now)
	// Confiança alta também espera o professor (decisão do Ton, 2026-12-16).
	v, err := s.ApplyTranscription(text, 0.95, "m", "v1", now)
	if err != nil || v != nil || s.Status != SubmissionAwaitingValidation || s.TranscriptionConfidence != 0.95 {
		t.Fatalf("confiança alta = %+v %v %s", v, err, s.Status)
	}
	if v, err = s.ValidateTranscription(text, "v1", now); err != nil || v.Source != SourceTranscription || s.Status != SubmissionSubmitted {
		t.Fatalf("validação sem edição = %+v %v", v, err)
	}

	s = handwrittenSub(t, now)
	if v, _ := s.ApplyTranscription(text, 0.6, "m", "v1", now); v != nil || s.Status != SubmissionAwaitingValidation {
		t.Fatalf("confiança baixa criou versão: %s", s.Status)
	}
	small := strings.Replace(text, "palavra", "palavras", 2) // 2 de 30 ≈ 7%
	v, err = s.ValidateTranscription(small, "v1", now)
	if err != nil || v.Source != SourceTranscriptionEdited || s.NeedsReview {
		t.Fatalf("edição pequena = %+v %v review=%v", v, err, s.NeedsReview)
	}

	s = handwrittenSub(t, now)
	_, _ = s.ApplyTranscription(text, 0.6, "m", "v1", now)
	big := strings.Replace(text, "palavra", "outra", 10) // 10 de 30
	if _, err := s.ValidateTranscription(big, "v1", now); err != nil || !s.NeedsReview {
		t.Fatalf("edição grande não sinalizou: %v", err)
	}
	if _, err := s.ValidateTranscription(text, "v2", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("validar duas vezes = %v", err)
	}
	r := NewSubmission("sub2", "sch", "act", "al", "Ana", "c1", now)
	r.Rewriting = true
	if _, err := r.AttachFiles([]string{"k"}, []string{"image/png"}, "al", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("foto na reescrita = %v", err)
	}
}
