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

// CostMicroUSD é o custo estimado da chamada em micro-dólares (1e-6 US$),
// pelo preço de lista. ok é false quando o modelo não está na tabela.
func CostMicroUSD(model string, t Tokens) (cost int64, ok bool) {
	p, ok := prices[model]
	if !ok {
		return 0, false
	}
	if model == "claude-haiku-5-5" && t.Input+t.CacheRead+t.CacheWrite > haiku55LongPrompt {
		p = haiku55Long
	}
	c := float64(t.Input)*p.input + float64(t.Output)*p.output +
		float64(t.CacheRead)*p.cacheRead + float64(t.CacheWrite)*p.cacheWrite
	return int64(math.Round(c)), true
}

// CacheSavingMicroUSD é quanto o cache de prompt poupou na chamada: o que a
// leitura em cache custaria como entrada comum, menos o que custou, menos o
// sobrepreço pago para gravar no cache. Negativo quando gravar custou mais
// do que as leituras pouparam. ok é false quando o modelo não tem preço.
func CacheSavingMicroUSD(model string, t Tokens) (saving int64, ok bool) {
	p, ok := prices[model]
	if !ok {
		return 0, false
	}
	if model == "claude-haiku-5-5" && t.Input+t.CacheRead+t.CacheWrite > haiku55LongPrompt {
		p = haiku55Long
	}
	s := float64(t.CacheRead)*(p.input-p.cacheRead) - float64(t.CacheWrite)*(p.cacheWrite-p.input)
	return int64(math.Round(s)), true
}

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
