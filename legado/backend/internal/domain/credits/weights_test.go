package credits

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

func TestValidateWeights(t *testing.T) {
	if err := ValidateWeights(Weights()); err != nil {
		t.Fatalf("tabela do código recusada: %v", err)
	}
	cases := map[string]func(map[usage.Feature]int){
		"faltando":      func(m map[usage.Feature]int) { delete(m, usage.FeatureChat) },
		"zero":          func(m map[usage.Feature]int) { m[usage.FeatureChat] = 0 },
		"acima do teto": func(m map[usage.Feature]int) { m[usage.FeatureChat] = MaxWeight + 1 },
		"desconhecida":  func(m map[usage.Feature]int) { m[usage.FeatureUnknown] = 3 },
	}
	for name, mutate := range cases {
		m := Weights()
		mutate(m)
		if err := ValidateWeights(m); lessonplan.CodeOf(err) != lessonplan.CodeValidation {
			t.Errorf("%s: erro = %v", name, err)
		}
	}
	m := Weights()
	m[usage.FeatureChat] = MaxWeight
	if err := ValidateWeights(m); err != nil {
		t.Errorf("teto aceito: %v", err)
	}
}

func TestNextVersion(t *testing.T) {
	dec := time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)
	if v := NextVersion(dec, []string{"2026-12-v1"}); v != "2026-12-v2" {
		t.Errorf("depois da do código = %s", v)
	}
	if v := NextVersion(dec, []string{"2026-12-v1", "2026-12-v10", "2026-12-v3", "2026-11-v9"}); v != "2026-12-v11" {
		t.Errorf("maior do mês = %s", v)
	}
	// 1º de janeiro às 01h UTC ainda é 31/12 em Brasília.
	if v := NextVersion(time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC), []string{"2026-12-v4"}); v != "2026-12-v5" {
		t.Errorf("virada em Brasília = %s", v)
	}
	if v := NextVersion(time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC), []string{"2026-12-v4"}); v != "2027-01-v1" {
		t.Errorf("mês novo = %s", v)
	}
}
