package modelprice

import (
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// A semente reproduz a tabela do código: mesmo custo para o mesmo consumo,
// inclusive na faixa de prompt longo do Haiku 5.5.
func TestSeedMatchesCodeTable(t *testing.T) {
	b := NewBook(Seed("anthropic", time.Now()))
	for _, tc := range []struct {
		model string
		tok   usage.Tokens
	}{
		{"claude-sonnet-5-5", usage.Tokens{Input: 1000, Output: 500, CacheRead: 300, CacheWrite: 200}},
		{"claude-haiku-5-5", usage.Tokens{Input: 1000, Output: 500}},
		{"claude-haiku-5-5", usage.Tokens{Input: 150_000, Output: 500}},
	} {
		want, _ := usage.CostMicroUSD(tc.model, tc.tok)
		got, ok := b.Cost("anthropic", tc.model, "2026-12-18", tc.tok)
		if !ok || got != want {
			t.Errorf("%s %+v: livro=%d código=%d", tc.model, tc.tok, got, want)
		}
	}
	if _, ok := b.Cost("outro", "claude-sonnet-5-5", "2026-12-18", usage.Tokens{Input: 1}); ok {
		t.Fatal("preço de um provedor não vale para outro")
	}
}

// Falsificação: preço novo vale só da vigência em diante.
func TestBookPriceByDay(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	b := NewBook([]Price{
		{Provider: "p", Model: "m", Rates: usage.Rates{Input: 1, Output: 2}, ValidFrom: "2026-01-01", CreatedAt: t0},
		{Provider: "p", Model: "m", Rates: usage.Rates{Input: 10, Output: 20}, ValidFrom: "2026-12-20", CreatedAt: t0},
	})
	tok := usage.Tokens{Input: 1_000_000}
	if c, _ := b.Cost("p", "m", "2026-12-19", tok); c != 1_000_000 {
		t.Fatalf("antes = %d", c)
	}
	if c, _ := b.Cost("p", "m", "2026-12-20", tok); c != 10_000_000 {
		t.Fatalf("depois = %d", c)
	}
}

func TestPriceValidate(t *testing.T) {
	ok := Price{Provider: "p", Model: "m", Rates: usage.Rates{Input: 1, Output: 2}, ValidFrom: "2026-12-18"}
	if err := ok.Validate("2026-12-18"); err != nil {
		t.Fatal(err)
	}
	bad := []Price{
		{Provider: "p", Model: "m", Rates: usage.Rates{Input: 1, Output: 2}, ValidFrom: "2026-12-17"},
		{Provider: "", Model: "m", Rates: usage.Rates{Input: 1, Output: 2}, ValidFrom: "2026-12-18"},
		{Provider: "p", Model: "m", Rates: usage.Rates{Input: 0, Output: 2}, ValidFrom: "2026-12-18"},
		{Provider: "p", Model: "m", Rates: usage.Rates{Input: 1, Output: 2}, LongPromptAbove: 100, ValidFrom: "2026-12-18"},
	}
	for _, p := range bad {
		if p.Validate("2026-12-18") == nil {
			t.Errorf("aceitou %+v", p)
		}
	}
}
