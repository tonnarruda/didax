package literacy

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

func publishedList(class string, n int, at time.Time) []PublishedReading {
	var out []PublishedReading
	for i := range n {
		out = append(out, PublishedReading{ID: fmt.Sprintf("%s_%02d", class, i), ClassID: class, PublishedAt: at, SubmittedAt: at, HasAudio: true})
	}
	return out
}

func TestSampleSize(t *testing.T) {
	for n, want := range map[int]int{0: 0, 1: 1, 9: 1, 10: 1, 11: 2, 30: 3, 31: 4} {
		if got := SampleSize(n, 10); got != want {
			t.Errorf("amostra de %d = %d, quer %d", n, got, want)
		}
	}
}

func TestDrawIsReproducible(t *testing.T) {
	now := time.Now()
	list := append(publishedList("a", 31, now), publishedList("b", 3, now)...)
	classes, _ := SampleCandidates(list, nil, now)
	d, err := NewReadingDraw("d1", "sch", 1, "coord", "semente", classes, now)
	if err != nil {
		t.Fatal(err)
	}
	if u, c := d.Size(); u != 34 || c != 5 || !d.Reproduces() {
		t.Fatalf("sorteio = %d de %d", c, u)
	}
	// A ordem de leitura do banco não muda o resultado; a semente, sim.
	slices.Reverse(list)
	again, _ := SampleCandidates(list, nil, now)
	d2, _ := NewReadingDraw("d2", "sch", 1, "coord", "semente", again, now)
	if !slices.Equal(d.Classes[0].Chosen, d2.Classes[0].Chosen) {
		t.Fatal("a ordem mudou o sorteio")
	}
	d3, _ := NewReadingDraw("d3", "sch", 1, "coord", "outra", again, now)
	if slices.Equal(d.Classes[0].Chosen, d3.Classes[0].Chosen) {
		t.Fatal("semente diferente deu o mesmo sorteio")
	}
	d.Classes[0].Chosen[0] = "a_trocada"
	if d.Reproduces() {
		t.Fatal("sorteio adulterado passou")
	}
}

func TestCandidatesSkipDrawnAndExpired(t *testing.T) {
	now := time.Now()
	list := publishedList("a", 10, now)
	classes, _ := SampleCandidates(list, nil, now)
	d, _ := NewReadingDraw("d1", "sch", 1, "coord", "s", classes, now)
	draws := []*ReadingDraw{d}
	if again, _ := SampleCandidates(list, draws, now); len(again) != 0 {
		t.Fatalf("sorteou de novo: %+v", again)
	}
	if _, err := NewReadingDraw("d2", "sch", 2, "coord", "s", nil, now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sorteio vazio = %v", err)
	}
	chosen := d.Classes[0].Chosen[0]
	later := now.Add(time.Hour)
	for i := range list {
		list[i].PublishedAt = later // todas aprovadas de novo
	}
	// A sorteada continua em conferência; não entra em outro sorteio.
	again, _ := SampleCandidates(list, draws, later)
	if len(again[0].Universe) != 9 || slices.ContainsFunc(again[0].Universe, func(e SampleEntry) bool { return e.AttemptID == chosen }) {
		t.Fatalf("universo = %+v", again)
	}
	old := publishedList("b", 2, now.Add(-81*24*time.Hour))
	anon := publishedList("c", 1, now)
	anon[0].HasAudio = false
	if got, expired := SampleCandidates(append(old, anon...), nil, now); len(got) != 0 || expired != 3 {
		t.Fatalf("sem áudio = %+v, %d", got, expired)
	}
}

func TestCheckSample(t *testing.T) {
	now := time.Now()
	at, _ := reviewed(t)
	if err := at.CheckSample("d1", true, "coord", "", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("sem aprovar = %v", err)
	}
	_ = at.Publish("prof", now)
	if err := at.CheckSample("d1", true, "prof", "", now); lessonplan.CodeOf(err) != lessonplan.CodeForbidden {
		t.Fatalf("quem aprovou confere = %v", err)
	}
	if err := at.CheckSample("d1", false, "coord", " ", now); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
		t.Fatalf("devolver sem motivo = %v", err)
	}
	if err := at.CheckSample("d1", false, "coord", "ouça a palavra 3", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if at.Status != ReadingCompleted || at.PublishedAt != nil || at.SampleState("d1") != SampleReturned || at.QueueReasons()[0] != "devolvida pela coordenação: ouça a palavra 3" || !at.WaitingSince().Equal(now.Add(time.Minute)) {
		t.Fatalf("devolvida = %+v", at)
	}
	// Aprovada de novo, volta à coordenação.
	_ = at.Publish("prof", now)
	if at.SampleState("d1") != SamplePending {
		t.Fatal("não voltou à conferência")
	}
	if err := at.CheckSample("d1", true, "coord", "", now); err != nil || at.SampleState("d1") != SampleDone || at.Status != ReadingPublished {
		t.Fatalf("confere = %v", err)
	}
	if err := at.CheckSample("d1", true, "coord", "", now); lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		t.Fatalf("conferir duas vezes = %v", err)
	}
}
