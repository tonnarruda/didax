package gradebook

import "testing"

func TestAnnual(t *testing.T) {
	cases := []struct {
		name     string
		complete bool
		sum      float64
		n, p, s  int
		want     string
		avg      float64
	}{
		{"aprovado", true, 28, 4, 90, 100, SituationApproved, 7},
		{"abaixo", true, 20, 4, 90, 100, SituationBelowGrade, 5},
		{"frequencia", true, 32, 4, 70, 100, SituationLowAtt, 8},
		{"ambos", true, 20, 4, 70, 100, SituationBoth, 5},
		{"sem_nota", true, 0, 0, 90, 100, SituationNoData, 0},
	}
	for _, c := range cases {
		got := annual(c.complete, c.sum, c.n, c.p, c.s, 6, 75)
		if got.Situation != c.want || (c.n > 0 && *got.Average != c.avg) {
			t.Fatalf("%s: %+v", c.name, got)
		}
	}
	if got := annual(false, 28, 4, 90, 100, 6, 75); got.Complete || got.Average != nil || got.Situation != "" {
		t.Fatalf("ano incompleto = %+v", got)
	}
}
