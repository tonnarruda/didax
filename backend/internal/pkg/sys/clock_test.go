package sys

import (
	"testing"
	"time"
)

func TestRealClockNow(t *testing.T) {
	if (RealClock{}).Now().IsZero() {
		t.Fatal("relógio zerado")
	}
}

func TestFixedClockNow(t *testing.T) {
	want := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	if got := (FixedClock{T: want}).Now(); !got.Equal(want) {
		t.Fatalf("agora = %v", got)
	}
}
