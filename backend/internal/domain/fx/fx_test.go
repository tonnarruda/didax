package fx

import (
	"testing"
	"time"
)

func TestScheduleOn(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	s := NewSchedule([]Rate{
		{ID: "b", BRLPerUSDCents: 550, ValidFrom: "2026-12-20", CreatedAt: t0},
		{ID: "a", BRLPerUSDCents: 600, ValidFrom: "2026-12-01", CreatedAt: t0},
		{ID: "c", BRLPerUSDCents: 560, ValidFrom: "2026-12-20", CreatedAt: t0.Add(time.Hour)},
	})
	if _, ok := s.On("2026-11-30"); ok {
		t.Fatal("antes da primeira cotação não há câmbio")
	}
	if r, _ := s.On("2026-12-19"); r.BRLPerUSDCents != 600 {
		t.Fatalf("dia 19 = %d", r.BRLPerUSDCents)
	}
	if r, _ := s.On("2026-12-25"); r.ID != "c" {
		t.Fatalf("no mesmo dia vale a cadastrada por último, veio %s", r.ID)
	}
	h := s.History()
	if h[0].ID != "c" || h[1].ID != "b" || !h[1].Superseded || h[2].ValidTo != "2026-12-19" {
		t.Fatalf("histórico = %+v", h)
	}
}

func TestRateValidate(t *testing.T) {
	ok := Rate{BRLPerUSDCents: 543, ValidFrom: "2026-12-18"}
	if err := ok.Validate("2026-12-18"); err != nil {
		t.Fatal(err)
	}
	for _, r := range []Rate{
		{BRLPerUSDCents: 543, ValidFrom: "2026-12-17"},
		{BRLPerUSDCents: 99, ValidFrom: "2026-12-18"},
		{BRLPerUSDCents: 543, ValidFrom: "18/12/2026"},
	} {
		if r.Validate("2026-12-18") == nil {
			t.Errorf("aceitou %+v", r)
		}
	}
}
