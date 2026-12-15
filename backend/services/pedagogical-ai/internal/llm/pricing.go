package llm

// Preços de tabela em US$ por milhão de tokens (BR-47; Anthropic, 2026-11).
// Escrita em cache custa 1,25× a entrada; leitura, 0,1×. Modelo fora da tabela
// fica com priced=false: custo desconhecido, nunca zero.
type price struct {
	in, out float64
	// longIn e longOut valem quando a entrada passa de longAbove tokens (Haiku 5.5).
	longAbove       int64
	longIn, longOut float64
}

var prices = map[string]price{
	"claude-sonnet-5":   {in: 2, out: 10},
	"claude-sonnet-5-5": {in: 2, out: 10},
	"claude-haiku-5-5":  {in: 0.10, out: 0.50, longAbove: 100_000, longIn: 0.50, longOut: 2.50},
	"claude-haiku-4-5":  {in: 1, out: 5},
	"claude-opus-5-5":   {in: 4, out: 20},
}

// Cost devolve o custo em micro-dólares (1 US$ = 1.000.000).
func Cost(model string, in, out, cacheRead, cacheWrite int64) (micro int64, priced bool) {
	p, ok := prices[model]
	if !ok {
		return 0, false
	}
	inRate, outRate := p.in, p.out
	if p.longAbove > 0 && in+cacheRead+cacheWrite > p.longAbove {
		inRate, outRate = p.longIn, p.longOut
	}
	// US$ por milhão de tokens = micro-dólares por token.
	total := float64(in)*inRate + float64(out)*outRate + float64(cacheRead)*inRate*0.1 + float64(cacheWrite)*inRate*1.25
	return int64(total + 0.5), true
}
