package sys

import "testing"

func TestRealClockNow(t *testing.T) {
	if (RealClock{}).Now().IsZero() {
		t.Fatal("relógio zerado")
	}
}
