package correctionpack

import (
	"testing"
	"time"
)

func TestSummarizeConsumesEarliestExpiryAndSkipsExpired(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	packs := []Pack{
		{ID: "a", Corrections: 100, Used: 10, ExpiresAt: now.AddDate(0, 6, 0), CreatedAt: now.AddDate(0, -1, 0)},
		{ID: "b", Corrections: 50, Used: 0, ExpiresAt: now.AddDate(0, 1, 0), CreatedAt: now.AddDate(0, -2, 0)},
		{ID: "c", Corrections: 999, ExpiresAt: now, CreatedAt: now.AddDate(-1, 0, 0)},       // vencido agora
		{ID: "d", Corrections: 5, Used: 5, ExpiresAt: now.AddDate(1, 0, 0), CreatedAt: now}, // esgotado
	}
	b := Summarize(packs, now)
	if b.Remaining != 140 {
		t.Fatalf("Remaining = %d, want 140", b.Remaining)
	}
	if !b.NextExpiry.Equal(now.AddDate(0, 1, 0)) || b.NextExpiryRemaining != 50 {
		t.Fatalf("NextExpiry = %v/%d", b.NextExpiry, b.NextExpiryRemaining)
	}
	order := ConsumeOrder(packs, now)
	if len(order) != 2 || order[0].ID != "b" || order[1].ID != "a" {
		t.Fatalf("ordem = %+v", order)
	}
}

func TestNewPackRejectsInactiveOffer(t *testing.T) {
	now := time.Now()
	o := Offer{ID: "x", Name: "X", Corrections: 10, ValidityMonths: 3}
	if _, err := NewPack("p", "t", o, "", "op", now); err == nil {
		t.Fatal("pacote inativo foi aceito")
	}
	o.Active = true
	p, err := NewPack("p", "t", o, "", "op", now)
	if err != nil || !p.ExpiresAt.Equal(now.AddDate(0, 3, 0)) || p.Remaining() != 10 {
		t.Fatalf("p=%+v err=%v", p, err)
	}
}
