package usage

import (
	"math"
	"sort"
)

// Tokens é o consumo de uma chamada ao modelo, como o provedor informa.
type Tokens struct {
	Input      int64 // entrada sem cache
	Output     int64
	CacheRead  int64
	CacheWrite int64
}

// Add soma o consumo de outra chamada.
func (t Tokens) Add(o Tokens) Tokens {
	return Tokens{
		Input: t.Input + o.Input, Output: t.Output + o.Output,
		CacheRead: t.CacheRead + o.CacheRead, CacheWrite: t.CacheWrite + o.CacheWrite,
	}
}

// price é o preço de lista em US$ por milhão de tokens. Como 1 US$/MTok é
// 1 micro-dólar por token, o número também é o custo de um token em µUS$.
type price struct{ input, output, cacheRead, cacheWrite float64 }

// Tabela de preços de lista da API da Anthropic (consulta de 2026-11-03).
// Entrada e saída vêm da tabela oficial. Escrita em cache usa 1,25x a entrada
// (TTL de 5 min); leitura em cache usa o valor oficial quando conhecido e
// 0,1x a entrada nos demais. O Didax não liga cache de prompt hoje, então
// essas duas colunas quase não pesam.
//
// Ao trocar de modelo ou o preço mudar, atualize aqui: modelo fora da tabela
// é contado como "sem preço" no painel, nunca como custo zero silencioso.
var prices = map[string]price{
	"claude-fable-5-2":  {8, 40, 0.20, 10},
	"claude-mythos-5-2": {8, 40, 0.20, 10},
	"claude-fable-5-1":  {10, 50, 1, 12.5},
	"claude-mythos-5-1": {10, 50, 1, 12.5},
	"claude-fable-5":    {10, 50, 1, 12.5},
	"claude-opus-5-5":   {4, 20, 0.20, 5},
	"claude-opus-5":     {5, 25, 0.5, 6.25},
	"claude-opus-4-8":   {5, 25, 0.5, 6.25},
	"claude-opus-4-7":   {5, 25, 0.5, 6.25},
	"claude-opus-4-6":   {5, 25, 0.5, 6.25},
	"claude-sonnet-5-5": {2, 10, 0.10, 2.5},
	"claude-sonnet-5":   {2, 10, 0.2, 2.5},
	"claude-sonnet-4-6": {3, 15, 0.3, 3.75},
	"claude-haiku-5-5":  {0.10, 0.50, 0.01, 0.125},
	"claude-haiku-4-5":  {1, 5, 0.1, 1.25},
}

// O Haiku 5.5 cobra mais caro em prompts acima de 100 mil tokens.
const haiku55LongPrompt = 100_000

var haiku55Long = price{0.50, 2.50, 0.05, 0.625}

// Rates são preços em US$ por milhão de tokens (= µUS$ por token).
type Rates struct {
	Input, Output, CacheRead, CacheWrite float64
}

// Cost é o custo do consumo nas taxas dadas, em micro-dólares (1e-6 US$).
func Cost(r Rates, t Tokens) int64 {
	c := float64(t.Input)*r.Input + float64(t.Output)*r.Output +
		float64(t.CacheRead)*r.CacheRead + float64(t.CacheWrite)*r.CacheWrite
	return int64(math.Round(c))
}

// CacheSaving é quanto o cache de prompt poupou: o que a leitura em cache
// custaria como entrada comum, menos o que custou, menos o sobrepreço pago
// para gravar no cache. Negativo quando gravar custou mais do que as leituras
// pouparam.
func CacheSaving(r Rates, t Tokens) int64 {
	s := float64(t.CacheRead)*(r.Input-r.CacheRead) - float64(t.CacheWrite)*(r.CacheWrite-r.Input)
	return int64(math.Round(s))
}

// PromptTokens é o tamanho do prompt: entrada com e sem cache.
func (t Tokens) PromptTokens() int64 { return t.Input + t.CacheRead + t.CacheWrite }

func codeRates(model string, t Tokens) (Rates, bool) {
	p, ok := prices[model]
	if !ok {
		return Rates{}, false
	}
	if model == "claude-haiku-5-5" && t.PromptTokens() > haiku55LongPrompt {
		p = haiku55Long
	}
	return Rates{Input: p.input, Output: p.output, CacheRead: p.cacheRead, CacheWrite: p.cacheWrite}, true
}

// CostMicroUSD é o custo pela tabela de lista do código. Só para quem não tem
// o cadastro de preços (testes, CLI): em produção vale o cadastro do
// backoffice (DIDAX-RF-001), que nasce desta tabela.
func CostMicroUSD(model string, t Tokens) (cost int64, ok bool) {
	r, ok := codeRates(model, t)
	if !ok {
		return 0, false
	}
	return Cost(r, t), true
}

// CacheSavingMicroUSD é CacheSaving pela tabela do código.
func CacheSavingMicroUSD(model string, t Tokens) (saving int64, ok bool) {
	r, ok := codeRates(model, t)
	if !ok {
		return 0, false
	}
	return CacheSaving(r, t), true
}

// LongPromptTokens é o limite da faixa de prompt longo do Haiku 5.5.
const LongPromptTokens = haiku55LongPrompt

// PriceListDate é a data da consulta da tabela de preços de lista acima.
const PriceListDate = "2026-11-03"

// ModelPrice é uma linha da tabela de preços, em US$ por milhão de tokens.
type ModelPrice struct {
	Model      string
	Tier       string // vazio = preço padrão; "prompt>100k" para a faixa longa
	Input      float64
	Output     float64
	CacheRead  float64
	CacheWrite float64
}

// PriceList devolve a tabela de preços em uso, ordenada por modelo, para o
// backoffice exibir (DIDAX-BACKOFFICE-001 §3.5). Só leitura: o custo de cada
// chamada já é gravado na hora, então mudar a tabela não recalcula o passado.
func PriceList() []ModelPrice {
	out := make([]ModelPrice, 0, len(prices)+1)
	for m, p := range prices {
		out = append(out, ModelPrice{Model: m, Input: p.input, Output: p.output, CacheRead: p.cacheRead, CacheWrite: p.cacheWrite})
	}
	h := haiku55Long
	out = append(out, ModelPrice{Model: "claude-haiku-5-5", Tier: "prompt>100k", Input: h.input, Output: h.output, CacheRead: h.cacheRead, CacheWrite: h.cacheWrite})
	sort.Slice(out, func(i, j int) bool {
		if out[i].Model != out[j].Model {
			return out[i].Model < out[j].Model
		}
		return out[i].Tier < out[j].Tier
	})
	return out
}
