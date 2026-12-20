package term

import "testing"

func TestDefaultTermHasFourBimesters(t *testing.T) {
	got := Default("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", 2026)
	if len(got.Periods) != 4 {
		t.Fatalf("períodos = %d", len(got.Periods))
	}
	if got.Periods[0].Name != "1º bimestre" {
		t.Fatalf("primeiro período = %s", got.Periods[0].Name)
	}
}

func TestTermRejectsOverlap(t *testing.T) {
	got := Default("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11", 2026)
	got.Periods[1].Start = "2026-04-01"
	if err := got.Validate(); err == nil {
		t.Fatal("períodos sobrepostos deveriam falhar")
	}
}
