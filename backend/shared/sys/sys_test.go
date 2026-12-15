package sys

import (
	"sync"
	"testing"
	"time"
)

func TestSystemClockIsUTCAndMillisecondPrecision(t *testing.T) {
	now := SystemClock{}.Now()
	if now.Location() != time.UTC {
		t.Fatalf("Location = %v, quero UTC", now.Location())
	}
	if now.Nanosecond()%int(time.Millisecond) != 0 {
		t.Fatalf("Now() = %v tem precisão abaixo de milissegundo", now)
	}
	if d := time.Since(now); d < 0 || d > time.Second {
		t.Fatalf("Now() distante do relógio real: %v", d)
	}
}

func TestFixedClock(t *testing.T) {
	sp := time.FixedZone("BRT", -3*3600)
	start := time.Date(2026, 12, 15, 9, 0, 0, 123_456_789, sp)
	c := NewFixedClock(start)

	want := time.Date(2026, 12, 15, 12, 0, 0, 123_000_000, time.UTC)
	if got := c.Now(); !got.Equal(want) || got.Location() != time.UTC {
		t.Fatalf("Now() = %v, quero %v em UTC truncado", got, want)
	}
	if !c.Now().Equal(c.Now()) {
		t.Fatal("FixedClock mudou sozinho")
	}

	c.Advance(90 * time.Second)
	if got := c.Now(); !got.Equal(want.Add(90 * time.Second)) {
		t.Fatalf("depois de Advance: %v", got)
	}
	c.Advance(-30 * time.Second)
	if got := c.Now(); !got.Equal(want.Add(60 * time.Second)) {
		t.Fatalf("depois de Advance negativo: %v", got)
	}

	other := time.Date(2027, 1, 1, 0, 0, 0, 999_999, time.UTC)
	c.Set(other)
	if got := c.Now(); !got.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("depois de Set: %v", got)
	}
}

func TestFixedClockConcurrent(t *testing.T) {
	c := NewFixedClock(time.Unix(0, 0))
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(2)
		go func() { defer wg.Done(); c.Advance(time.Millisecond) }()
		go func() { defer wg.Done(); _ = c.Now() }()
	}
	wg.Wait()
	if got := c.Now(); !got.Equal(time.Unix(0, 0).Add(50 * time.Millisecond).UTC()) {
		t.Fatalf("Now() = %v, quero 50ms depois da época", got)
	}
}

func TestObjectIDGen(t *testing.T) {
	g := ObjectIDGen{}
	seen := map[string]bool{}
	for range 1000 {
		id := g.NewID()
		if len(id) != 24 || !IsObjectIDHex(id) {
			t.Fatalf("NewID() = %q não é ObjectID hex", id)
		}
		if seen[id] {
			t.Fatalf("NewID() repetiu %q", id)
		}
		seen[id] = true
	}
}

func TestSequenceIDGen(t *testing.T) {
	g := NewSequenceIDGen()
	for _, want := range []string{
		"000000000000000000000001",
		"000000000000000000000002",
		"000000000000000000000003",
	} {
		got := g.NewID()
		if got != want {
			t.Fatalf("NewID() = %q, quero %q", got, want)
		}
		if !IsObjectIDHex(got) {
			t.Fatalf("%q não é ObjectID válido", got)
		}
	}
	if NewSequenceIDGen().NewID() != "000000000000000000000001" {
		t.Fatal("geradores novos não são independentes")
	}
}

func TestSequenceIDGenConcurrent(t *testing.T) {
	g := NewSequenceIDGen()
	var mu sync.Mutex
	seen := map[string]bool{}
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := g.NewID()
			mu.Lock()
			defer mu.Unlock()
			if seen[id] {
				t.Errorf("ID repetido: %s", id)
			}
			seen[id] = true
		}()
	}
	wg.Wait()
	if len(seen) != 100 {
		t.Fatalf("%d IDs distintos, quero 100", len(seen))
	}
}

func TestIsObjectIDHex(t *testing.T) {
	cases := map[string]bool{
		"507f1f77bcf86cd799439011":  true,
		"507F1F77BCF86CD799439011":  true,
		"":                          false,
		"507f1f77bcf86cd79943901":   false, // 23
		"507f1f77bcf86cd7994390111": false, // 25
		"507f1f77bcf86cd79943901g":  false, // não hex
		"EF06MA01":                  false,
	}
	for in, want := range cases {
		if got := IsObjectIDHex(in); got != want {
			t.Errorf("IsObjectIDHex(%q) = %v, quero %v", in, got, want)
		}
	}
}
