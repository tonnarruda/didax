package literacy

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// reviewed devolve uma leitura medida com o erro real do Whisper: "A canoa"
// ouvida como "acanou a".
func reviewed(t *testing.T) (*ReadingAttempt, *ReadingActivity) {
	t.Helper()
	a := &ReadingActivity{ID: "ra", Text: ReadingText{Content: "Com o seu avô. A canoa era pequena e azul"}}
	at := NewReadingAttempt("rat", "sch", a.ID, "al", "Ana", "c", "EF6", time.Now())
	at.Parts = []ReadingPartResult{{Part: PartText, AudioSeconds: 10}}
	rec := Recognition{Model: "m", Transcript: "com o seu avó acanou a era pequena", Words: words("com o seu avó acanou a era pequena", 0.9)}
	if err := at.ApplyRecognition(a, PartText, rec, DefaultConfidencePolicy, time.Now()); err != nil {
		t.Fatal(err)
	}
	return at, a
}

func find(t *testing.T, al []AlignedWord, text string) int {
	t.Helper()
	for i, w := range al {
		if w.Ref == text || (w.Ref == "" && w.Read == text) {
			return i
		}
	}
	t.Fatalf("%q não está em %+v", text, al)
	return -1
}

func TestReviewWords(t *testing.T) {
	now := time.Now()
	at, a := reviewed(t)
	r := &at.Parts[0]
	if m := r.Metrics; m.Correct != 7 || m.Omissions != 1 || m.Insertions != 1 || m.AccentDoubts != 1 || len(m.ReviewReasons) != 1 {
		t.Fatalf("antes = %+v %+v", m, r.Alignment(a))
	}
	al := r.Alignment(a)
	edits := []WordEdit{
		{Index: find(t, al, "avô."), Op: OpSubstitution, Read: " avó "},
		{Index: find(t, al, "canoa"), Op: OpCorrect},
		{Index: find(t, al, "acanou"), Op: WordRemove},
	}
	if err := at.ReviewWords(a, PartText, edits, at.Revision(), "prof", "ouvi", now); err != nil {
		t.Fatal(err)
	}
	m := r.Metrics
	// "e azul", no fim, continua fora: a leitura parou antes.
	if m.Correct != 7 || m.Omissions != 0 || m.Substitutions != 1 || m.Insertions != 0 || m.TotalWords != 8 || m.Accuracy != 0.875 || m.AccentDoubts != 0 || len(m.ReviewReasons) != 0 {
		t.Fatalf("depois = %+v", m)
	}
	if len(r.Words) != 8 || r.Analysis.Transcript != "com o seu avó acanou a era pequena" || m.Confidence == nil {
		t.Fatal("a análise original mudou")
	}
	if len(at.Adjustments) != 4 { // três palavras e a contagem
		t.Fatalf("histórico = %+v", at.Adjustments)
	}
	if ad := at.Adjustments[0]; ad.By != "prof" || ad.Before != "correta avô. / avó" || ad.After != "substituicao avô. / avó" || ad.Reason != "ouvi" {
		t.Fatalf("registro = %+v", ad)
	}
	// Uma segunda correção parte da primeira; marcar a última palavra estende o alcance.
	al = r.Alignment(a)
	if err := at.ReviewWords(a, PartText, []WordEdit{{Index: find(t, al, "azul"), Op: OpCorrect}}, at.Revision(), "prof", "leu o fim", now); err != nil {
		t.Fatal(err)
	}
	if m.TotalWords != 10 || m.Omissions != 1 || m.Substitutions != 1 {
		t.Fatalf("segunda correção = %+v", m)
	}
}

func TestReviewWordsRejectsBadEdits(t *testing.T) {
	now := time.Now()
	at, a := reviewed(t)
	al := at.Parts[0].Alignment(a)
	canoa, extra := find(t, al, "canoa"), find(t, al, "acanou")
	cases := map[string][]WordEdit{
		"vazio":               nil,
		"fora do texto":       {{Index: 99, Op: OpCorrect}},
		"índice negativo":     {{Index: -1, Op: OpCorrect}},
		"repetido":            {{Index: canoa, Op: OpCorrect}, {Index: canoa, Op: OpOmission}},
		"troca sem palavra":   {{Index: canoa, Op: OpSubstitution, Read: "  "}},
		"remover do texto":    {{Index: canoa, Op: WordRemove}},
		"adição como correta": {{Index: extra, Op: OpCorrect}},
		"marca desconhecida":  {{Index: canoa, Op: "x"}},
		"segunda inválida":    {{Index: canoa, Op: OpCorrect}, {Index: extra, Op: OpOmission}},
	}
	for name, edits := range cases {
		if err := at.ReviewWords(a, PartText, edits, 0, "prof", "m", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s = %v", name, err)
		}
	}
	good := []WordEdit{{Index: canoa, Op: OpCorrect}}
	if err := at.ReviewWords(a, PartText, good, 0, "prof", " ", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Errorf("sem motivo = %v", err)
	}
	if err := at.ReviewWords(a, PartText, good, 5, "prof", "m", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Errorf("tela desatualizada = %v", err)
	}
	if at.Revision() != 0 || len(at.Parts[0].Reviewed) != 0 || at.Parts[0].Metrics.Omissions != 1 {
		t.Fatalf("correção recusada deixou rastro: %+v", at)
	}
}

func TestReviewDecision(t *testing.T) {
	now := time.Now()
	at, a := reviewed(t)
	if err := at.AdjustProsody("otima", "prof", "m", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("expressividade inválida = %v", err)
	}
	if err := at.AdjustProsody("baixa", "prof", "leu sem entonação", now); err != nil || at.Parts[0].Metrics.Prosody.Label != "baixa" || !at.Parts[0].Metrics.Prosody.Adjusted {
		t.Fatalf("expressividade = %v %+v", err, at.Parts[0].Metrics.Prosody)
	}
	if err := at.Reject("prof", "", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("rejeitar sem motivo = %v", err)
	}
	if err := at.Publish("prof", now); err != nil || at.NeedsReview || at.PublishedAt == nil {
		t.Fatalf("aprovar = %v", err)
	}
	// Uma leitura já publicada pode ser retirada.
	if err := at.Reject("coord", "outra criança lendo", now); err != nil || at.Status != ReadingRejected || at.PublishedAt != nil {
		t.Fatalf("rejeitar = %v %+v", err, at)
	}
	if ad := at.Adjustments[len(at.Adjustments)-1]; ad.By != "coord" || ad.Before != "published" || ad.After != "rejected" || ad.Reason != "outra criança lendo" {
		t.Fatalf("registro = %+v", ad)
	}
	for name, err := range map[string]error{
		"publicar": at.Publish("prof", now),
		"ajustar":  at.AdjustCounts(a, PartText, CountsEdit{}, "prof", "m", now),
		"corrigir": at.ReviewWords(a, PartText, []WordEdit{{Index: 0, Op: OpOmission}}, at.Revision(), "prof", "m", now),
		"de novo":  at.Reject("prof", "m", now),
		"prosódia": at.AdjustProsody("boa", "prof", "m", now),
	} {
		if lessonplan.CodeOf(err) != lessonplan.CodeConflict {
			t.Errorf("%s depois de rejeitada = %v", name, err)
		}
	}
	if err := at.Reopen("prof", now); err != nil || at.Status != ReadingCompleted || !at.NeedsReview {
		t.Fatalf("reabrir = %v", err)
	}
	if err := at.Publish("prof", now); err != nil {
		t.Fatal(err)
	}
}
