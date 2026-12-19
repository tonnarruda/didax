package aiquality

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

func TestDiff(t *testing.T) {
	a, b, c, d := Fingerprint("q1"), Fingerprint("q2"), Fingerprint("q3"), Fingerprint("q1 reescrita")
	cases := []struct {
		name string
		cur  []string
		want int
	}{
		{"igual", []string{a, b, c}, 0},
		{"só a ordem", []string{c, a, b}, 0},
		{"uma reescrita", []string{d, b, c}, 1},
		{"uma tirada", []string{a, b}, 1},
		{"uma a mais", []string{a, b, c, d}, 1},
		{"tudo trocado", []string{d}, 3},
	}
	for _, tc := range cases {
		if got := Diff([]string{a, b, c}, tc.cur); got != tc.want {
			t.Errorf("%s: %d, quer %d", tc.name, got, tc.want)
		}
	}
}

func TestPublishedOnlyOnce(t *testing.T) {
	tr := New("prova", []string{"x", "y"}, t0)
	if tr.Edited() != nil {
		t.Fatal("rascunho não tem edição medida")
	}
	tr.Published([]string{"x", "y"}, t0.Add(time.Hour))
	if e := tr.Edited(); e == nil || *e || tr.Total != 2 {
		t.Fatalf("publicada sem editar: %+v", tr)
	}
	// Republicar depois de editar não reescreve o registro da primeira vez.
	tr.Published([]string{"z"}, t0.Add(2*time.Hour))
	if *tr.Edited() || !tr.PublishedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("segunda publicação mudou o registro: %+v", tr)
	}
	var none *Track
	none.Published([]string{"a"}, t0) // sem acompanhamento: nada acontece
	if none.Edited() != nil || none.Clone() != nil {
		t.Fatal("nil")
	}
}
