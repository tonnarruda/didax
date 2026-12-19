package operator_test

import (
	"strings"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// SPEC-016 BO-01.
func TestOperatorValidate(t *testing.T) {
	ok := operator.Operator{ID: "opr_1", Email: " Ops@Didax.com.br ", Name: "Ops", Status: operator.StatusActive}
	if err := ok.Validate(); err != nil || !ok.Active() {
		t.Fatalf("válido recusado: %v", err)
	}
	bad := []operator.Operator{
		{Email: "a@b.c", Name: "A", Status: operator.StatusActive},
		{ID: "o", Email: "sem-arroba", Name: "A", Status: operator.StatusActive},
		{ID: "o", Email: "a@b.c", Name: " ", Status: operator.StatusActive},
		{ID: "o", Email: "a@b.c", Name: strings.Repeat("n", 121), Status: operator.StatusActive},
		{ID: "o", Email: "a@b.c", Name: "A", Status: "banido"},
	}
	for i, o := range bad {
		if err := o.Validate(); err == nil {
			t.Errorf("caso %d deveria falhar: %+v", i, o)
		}
	}
	disabled := ok
	disabled.Status = operator.StatusDisabled
	if disabled.Active() {
		t.Fatal("desativado ativo")
	}
	if operator.NormalizeEmail(" A@B.C ") != "a@b.c" {
		t.Fatal("normalização")
	}
}
