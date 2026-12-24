package school

import "testing"

func TestURLSlugPrefersTheChosenOne(t *testing.T) {
	if got := (School{ID: "sch_didax_demo"}).URLSlug(); got != "didax-demo" {
		t.Errorf("sem escolha = %q", got)
	}
	if got := (School{ID: "sch_didax_demo", Slug: "escola-demo"}).URLSlug(); got != "escola-demo" {
		t.Errorf("escolhido = %q", got)
	}
}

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
