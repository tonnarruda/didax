package gradebook

import (
	"testing"
	"time"
)

func TestCloseAndReopenPeriod(t *testing.T) {
	now := time.Date(2026, 4, 16, 12, 0, 0, 0, time.UTC)
	c := &Closure{TenantID: "t", ClassID: "c", Subject: "Matemática", PeriodID: "2026-1", Status: StatusOpen}
	if err := c.Close("prof", "Prof. Ana", now); err != nil {
		t.Fatal(err)
	}
	if !c.IsClosed() {
		t.Fatal("período deveria fechar")
	}
	if err := c.ReopenPeriod("coord", "Coord. Célia", "curto", now); err == nil {
		t.Fatal("reabertura sem motivo suficiente deveria falhar")
	}
	if err := c.ReopenPeriod("coord", "Coord. Célia", "lançamento atrasado da prova", now); err != nil {
		t.Fatal(err)
	}
	if c.IsClosed() {
		t.Fatal("período reaberto volta a aceitar lançamento")
	}
}
