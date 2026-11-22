package usage

import "testing"

func TestCostMicroUSD(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		model  string
		tokens Tokens
		want   int64
		ok     bool
	}{
		// US$ 2 e 10 por MTok: 1000*2 + 500*10 = 7000 µUS$ (US$ 0,007).
		{"sonnet 5", "claude-sonnet-5", Tokens{Input: 1000, Output: 500}, 7000, true},
		// Opus 5.5: entrada 4, saída 20, leitura de cache 0,20, escrita 5.
		{"opus 5.5 com cache", "claude-opus-5-5", Tokens{Input: 100, Output: 10, CacheRead: 1000, CacheWrite: 100}, 400 + 200 + 200 + 500, true},
		// Haiku 5.5 até 100 mil tokens de prompt: 0,10 e 0,50.
		{"haiku 5.5 curto", "claude-haiku-5-5", Tokens{Input: 100_000, Output: 1000}, 10_000 + 500, true},
		// Acima de 100 mil: 0,50 e 2,50.
		{"haiku 5.5 longo", "claude-haiku-5-5", Tokens{Input: 100_001, Output: 1000}, 50_001 + 2500, true},
		{"modelo desconhecido", "gpt-qualquer", Tokens{Input: 1000, Output: 1000}, 0, false},
		{"sem tokens", "claude-sonnet-5", Tokens{}, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := CostMicroUSD(tc.model, tc.tokens)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("CostMicroUSD(%s, %+v) = %d, %v; quero %d, %v", tc.model, tc.tokens, got, ok, tc.want, tc.ok)
			}
		})
	}
}
