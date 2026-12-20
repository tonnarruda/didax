package tip

import (
	"testing"
	"time"
)

func TestForDayIsStableOnTheSameDate(t *testing.T) {
	day := time.Date(2026, 3, 2, 8, 0, 0, 0, time.UTC)
	first := ForDay(day)
	second := ForDay(day.Add(10 * time.Hour))
	if first.Text == "" || first.Text != second.Text {
		t.Fatalf("dica do dia = %+v %+v", first, second)
	}
}

func TestForDayChangesAcrossDays(t *testing.T) {
	a := ForDay(time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC))
	b := ForDay(time.Date(2026, 3, 3, 12, 0, 0, 0, time.UTC))
	if a.Text == b.Text {
		t.Fatal("dias diferentes precisam de dicas diferentes no ciclo")
	}
}
