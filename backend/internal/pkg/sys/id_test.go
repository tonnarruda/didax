package sys

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewIDIsGoogleUUID(t *testing.T) {
	t.Parallel()

	first := NewID()
	second := NewID()
	if first == second {
		t.Fatal("dois identificadores iguais")
	}
	parsed, err := uuid.Parse(first)
	if err != nil {
		t.Fatalf("NewID() = %q: %v", first, err)
	}
	if parsed.Version() != 4 {
		t.Fatalf("versão = %d, quer UUID v4", parsed.Version())
	}
	if first != parsed.String() {
		t.Fatalf("formato canônico = %q, quer %q", first, parsed.String())
	}
}

func TestValidID(t *testing.T) {
	t.Parallel()

	if !ValidID(NewID()) {
		t.Fatal("UUID gerado deveria ser válido")
	}
	for _, id := range []string{"", "sch_demo", "usr_ana", "not-a-uuid"} {
		if ValidID(id) {
			t.Fatalf("ValidID(%q) = true", id)
		}
	}
}
