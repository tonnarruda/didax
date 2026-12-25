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
