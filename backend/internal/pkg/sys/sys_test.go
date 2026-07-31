package sys_test

import (
	"regexp"
	"testing"
	"time"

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

func TestNewClockReturnsUTC(t *testing.T) {
	before := time.Now().UTC()
	got := sys.NewClock().Now()
	after := time.Now().UTC()
	if got.Before(before) || got.After(after) {
		t.Fatalf("Now() = %v, fora do intervalo [%v, %v]", got, before, after)
	}
}

func TestFixedClockAdvance(t *testing.T) {
	start := time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
	clock := &sys.FixedClock{T: start}
	clock.Advance(2 * time.Hour)
	if !clock.Now().Equal(start.Add(2 * time.Hour)) {
		t.Fatalf("Advance() = %v", clock.Now())
	}
}

func TestSeqIDGenNewID(t *testing.T) {
	var g sys.SeqIDGen
	a := g.NewID("cls")
	b := g.NewID("cls")
	if a != "cls_1" || b != "cls_2" {
		t.Fatalf("SeqIDGen = %q, %q", a, b)
	}
}
