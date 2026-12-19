package contract

import "testing"

// Custo de IA de referência: franquia × US$ 0,009 por crédito, por mês e na vigência.
func TestAIReference(t *testing.T) {
	c := Contract{Teachers: 1, CreditsPerTeacher: 150, StartsOn: "2026-12-01", EndsOn: "2027-11-30"}
	m, total := c.AIReferenceMicroUSD()
	if c.Months() != 12 || m != 1_350_000 || total != 16_200_000 {
		t.Fatalf("meses=%d mensal=%d total=%d; queria 12, US$ 1,35, US$ 16,20", c.Months(), m, total)
	}
}

func TestMonths(t *testing.T) {
	for _, tc := range []struct {
		start, end string
		want       int
	}{
		{"2026-12-15", "2027-12-14", 12},
		{"2026-12-01", "2027-05-31", 6},
		{"2026-12-01", "2026-12-31", 1},
		{"2026-12-01", "2026-12-10", 1},
		{"x", "2026-12-10", 0},
	} {
		if got := (Contract{StartsOn: tc.start, EndsOn: tc.end}).Months(); got != tc.want {
			t.Errorf("%s..%s = %d, queria %d", tc.start, tc.end, got, tc.want)
		}
	}
}
