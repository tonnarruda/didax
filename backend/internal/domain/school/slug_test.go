package school

import "testing"

func TestSlug(t *testing.T) {
	for id, want := range map[string]string{
		"sch_colegio-azul": "colegio-azul",
		"sch_didax_demo":   "didax-demo",
		"sch_a":            "a",
		"sch_-x_":          "x",
		"sch___":           "",
	} {
		if got := Slug(id); got != want {
			t.Errorf("Slug(%q) = %q, quero %q", id, got, want)
		}
	}
}
