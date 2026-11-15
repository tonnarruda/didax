package usage_test

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// BO-15: o dia é o de Brasília, não o UTC.
func TestDayUsesBrasiliaTime(t *testing.T) {
	// 02:30 UTC do dia 8 ainda é 23:30 do dia 7 em Brasília.
	at := time.Date(2026, 11, 8, 2, 30, 0, 0, time.UTC)
	if got := usage.Day(at); got != "2026-11-07" {
		t.Fatalf("Day = %s", got)
	}
	if got := usage.Day(time.Date(2026, 11, 8, 3, 0, 0, 0, time.UTC)); got != "2026-11-08" {
		t.Fatalf("meia-noite em Brasília = %s", got)
	}
	if got := usage.DaysBack(at, 6); got != "2026-11-01" {
		t.Fatalf("DaysBack = %s", got)
	}
}
