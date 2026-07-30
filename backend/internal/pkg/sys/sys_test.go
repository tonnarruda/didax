package sys_test

import (
	"regexp"
	"testing"

	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var uuidRE = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewUUIDIsVersion4(t *testing.T) {
	ids := sys.NewIDGen()
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		id := ids.NewUUID()
		if !uuidRE.MatchString(id) {
			t.Fatalf("NewUUID() = %q, não é UUID v4", id)
		}
		if seen[id] {
			t.Fatalf("NewUUID() repetiu %q", id)
		}
		seen[id] = true
	}
}

func TestSeqIDGenNewUUIDIsDeterministic(t *testing.T) {
	var g sys.SeqIDGen
	a := g.NewUUID()
	b := g.NewUUID()
	if a == b {
		t.Fatalf("SeqIDGen gerou UUID repetido: %q", a)
	}
	if !uuidRE.MatchString(a) || !uuidRE.MatchString(b) {
		t.Fatalf("SeqIDGen.NewUUID fora do formato UUID v4: %q, %q", a, b)
	}
	if a != "00000000-0000-4000-8000-000000000001" {
		t.Errorf("primeiro = %q, quer 00000000-0000-4000-8000-000000000001", a)
	}
	if b != "00000000-0000-4000-8000-000000000002" {
		t.Errorf("segundo = %q, quer 00000000-0000-4000-8000-000000000002", b)
	}
}

func TestNewIDKeepsPrefix(t *testing.T) {
	id := sys.NewIDGen().NewID("shr")
	if len(id) < 5 || id[:4] != "shr_" {
		t.Fatalf("NewID(shr) = %q, quer prefixo shr_", id)
	}
}
