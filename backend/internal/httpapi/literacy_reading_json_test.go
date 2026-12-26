package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Modelo, transcrição e dúvida de acento são da escola: o aluno não recebe.
func TestReadingAnalysisOnlyForTeacher(t *testing.T) {
	now := time.Now()
	a := &lit.ReadingActivity{ID: "rac", Text: lit.ReadingText{Content: "A avó saiu"}}
	at := lit.NewReadingAttempt("rat", "sch", "rac", "al", "Ana", "c", "EF3", now)
	at.Parts = []lit.ReadingPartResult{{Part: lit.PartText, AudioSeconds: 5}}
	rec := lit.Recognition{Model: "modelo-x", Transcript: "a avô saiu original"}
	for i, w := range []string{"a", "avô", "saiu"} {
		rec.Words = append(rec.Words, lit.RecognizedWord{Text: w, Start: float64(i), End: float64(i) + 0.5, Confidence: 0.9})
	}
	if err := at.ApplyRecognition(a, lit.PartText, rec, lit.DefaultConfidencePolicy, now); err != nil {
		t.Fatal(err)
	}
	at.Status = lit.ReadingPublished
	for _, teacher := range []bool{true, false} {
		b, err := json.Marshal(toReadingAttemptJSON(at, a, teacher))
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"modelo-x", "a avô saiu original", `"accent_doubt":true`, `"accent_doubts":1`, `"confidence":{`, `"repetitions":0`, `"hesitations":0`} {
			if strings.Contains(string(b), field) != teacher {
				t.Errorf("professor=%v, campo %s: %s", teacher, field, b)
			}
		}
	}
}

// O aluno sabe que precisa gravar de novo, mas não recebe versões nem motivos.
func TestReadingVersionsOnlyForTeacher(t *testing.T) {
	now := time.Now()
	a := &lit.ReadingActivity{ID: "rac", Text: lit.ReadingText{Content: "A avó saiu"}}
	at := lit.NewReadingAttempt("rat", "sch", "rac", "al", "Ana", "c", "EF3", now)
	at.Status = lit.ReadingCompleted
	at.Parts = []lit.ReadingPartResult{{Part: lit.PartText, Metrics: &lit.ReadingMetrics{}}}
	if err := at.Reanalyze("prof", "motivo secreto", now); err != nil {
		t.Fatal(err)
	}
	at.Versions = append(at.Versions, lit.ReadingVersion{Number: 2, Cause: lit.CauseNewRecording, Status: lit.ReadingRejected})
	at.Status = lit.ReadingInProgress
	for _, teacher := range []bool{true, false} {
		b, err := json.Marshal(toReadingAttemptJSON(at, a, teacher))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"rerecording":true`) {
			t.Errorf("professor=%v sem o pedido de nova gravação", teacher)
		}
		for _, field := range []string{"motivo secreto", `"versions"`} {
			if strings.Contains(string(b), field) != teacher {
				t.Errorf("professor=%v, campo %s: %s", teacher, field, b)
			}
		}
	}
}

// O aluno recebe a mensagem, nunca a categoria nem o apto.
func TestReadingDiagnosisOnlyForTeacher(t *testing.T) {
	now := time.Now()
	a := &lit.ReadingActivity{ID: "rac", Text: lit.ReadingText{Content: "A avó saiu"}}
	at := lit.NewReadingAttempt("rat", "sch", "rac", "al", "Ana", "c", "EF3", now)
	at.Diagnosis = &lit.ReadingDiagnosis{Status: lit.DiagnosisDone, DiagnosisText: lit.DiagnosisText{Level: lit.LevelBeginner, Summary: "resumo-prof", StudentMessage: "mensagem-aluno"}}
	for _, st := range []lit.ReadingAttemptStatus{lit.ReadingCompleted, lit.ReadingPublished} {
		at.Status = st
		b, _ := json.Marshal(toReadingAttemptJSON(at, a, false))
		if s := string(b); strings.Contains(s, "resumo-prof") || strings.Contains(s, "leitor_iniciante") || strings.Contains(s, `"apt"`) ||
			strings.Contains(s, "mensagem-aluno") != (st == lit.ReadingPublished) {
			t.Errorf("aluno, %s: %s", st, s)
		}
	}
	if b, _ := json.Marshal(toReadingAttemptJSON(at, a, true)); !strings.Contains(string(b), `"level_label":"Leitor iniciante"`) {
		t.Errorf("professor: %s", b)
	}
}
