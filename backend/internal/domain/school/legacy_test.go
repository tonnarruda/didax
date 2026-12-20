package school

import "testing"

func TestSlugFromLegacyID(t *testing.T) {
	if got := SlugFromLegacyID("sch_colegio-sao-jose"); got != "colegio-sao-jose" {
		t.Fatalf("slug = %q", got)
	}
	if got := SlugFromLegacyID("sch_a"); got != "a" {
		t.Fatalf("slug curto = %q", got)
	}
	if got := SlugFromLegacyID("sem-prefixo"); got != "" {
		t.Fatalf("id sem prefixo = %q", got)
	}
}
