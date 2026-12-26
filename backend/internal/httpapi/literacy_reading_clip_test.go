package httpapi

import (
	"testing"
	"time"

	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// O tempo da palavra vai para a escola, inclusive quando ela começa no zero; a
// palavra pulada não tem tempo, e o aluno não recebe nenhum.
func TestReadingWordTimes(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	a := &lit.ReadingActivity{ID: "ra", Text: lit.ReadingText{Title: "A canoa", Content: "O menino pescava"}}
	at := &lit.ReadingAttempt{ID: "rat", Status: lit.ReadingPublished, PublishedAt: &now, Parts: []lit.ReadingPartResult{{Part: lit.PartText, AudioKey: "k", Metrics: &lit.ReadingMetrics{},
		Reviewed: []lit.AlignedWord{{Op: lit.OpCorrect, Ref: "O", Read: "o", Start: 0, End: 0.3}, {Op: lit.OpOmission, Ref: "menino"}, {Op: lit.OpCorrect, Ref: "pescava", Read: "pescava", Start: 0.9, End: 1.4}}}}}
	al := toReadingAttemptJSON(at, a, true).Parts[0].Alignment
	if len(al) != 3 || al[0].Start == nil || *al[0].Start != 0 || al[1].Start != nil || al[1].End != nil || *al[2].Start != 0.9 || *al[2].End != 1.4 {
		t.Fatalf("escola = %+v", al)
	}
	for _, w := range toReadingAttemptJSON(at, a, false).Parts[0].Alignment {
		if w.Start != nil || w.End != nil {
			t.Fatalf("aluno recebeu o tempo da palavra: %+v", w)
		}
	}
}
