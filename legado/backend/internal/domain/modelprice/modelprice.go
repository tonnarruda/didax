// Package modelprice é o cadastro de preços dos modelos de IA, por provedor
// (DIDAX-RF-001, DIDAX-BACKOFFICE-001 §3.5). Cada preço vale a partir de uma
// data e nunca é alterado nem apagado. O custo de cada chamada é gravado na
// hora, pelo preço em vigor: mudar um preço não recalcula o passado.
package modelprice

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

const (
	dayLayout = "2006-01-02"
	maxNote   = 300
	// MaxRate é o teto de sanidade, em US$ por milhão de tokens.
	MaxRate = 1000
	// SeedValidFrom é a vigência dos preços migrados do código: valem para
	// todo o histórico (o custo passado já está gravado, nada é recalculado).
	SeedValidFrom = "2000-01-01"
)

// Price é o preço de um modelo de um provedor.
type Price struct {
	ID       string
	Provider string
	Model    string
	usage.Rates
	// LongPromptAbove e LongPrompt: faixa de prompt longo (ex.: Haiku 5.5 acima
	// de 100 mil tokens). Zero/nil quando o modelo não tem faixa.
	LongPromptAbove int64
	LongPrompt      *usage.Rates
	ValidFrom       string
	Note            string
	CreatedAt       time.Time
	CreatedBy       string
}

// RatesFor são as taxas que valem para o consumo (faixa longa quando aplicável).
func (p Price) RatesFor(t usage.Tokens) usage.Rates {
	if p.LongPrompt != nil && p.LongPromptAbove > 0 && t.PromptTokens() > p.LongPromptAbove {
		return *p.LongPrompt
	}
	return p.Rates
}

func validRates(r usage.Rates) bool {
	for _, v := range []float64{r.Input, r.Output, r.CacheRead, r.CacheWrite} {
		if v < 0 || v > MaxRate {
			return false
		}
	}
	return r.Input > 0 && r.Output > 0
}

// Validate confere o preço novo. today (AAAA-MM-DD): a vigência não começa no passado.
func (p Price) Validate(today string) error {
	if strings.TrimSpace(p.Provider) == "" {
		return lessonplan.Invalid("informe o provedor", lessonplan.FieldError{Field: "provider", Reason: "required"})
	}
	if strings.TrimSpace(p.Model) == "" {
		return lessonplan.Invalid("informe o modelo", lessonplan.FieldError{Field: "model", Reason: "required"})
	}
	if !validRates(p.Rates) {
		return lessonplan.Invalid("preços inválidos: entrada e saída maiores que zero, todos até US$ 1.000 por milhão de tokens",
			lessonplan.FieldError{Field: "rates", Reason: "invalid"})
	}
	if (p.LongPrompt != nil) != (p.LongPromptAbove > 0) || (p.LongPrompt != nil && !validRates(*p.LongPrompt)) {
		return lessonplan.Invalid("faixa de prompt longo incompleta: informe o limite e os preços da faixa",
			lessonplan.FieldError{Field: "long_prompt", Reason: "invalid"})
	}
	if _, err := time.Parse(dayLayout, p.ValidFrom); err != nil {
		return lessonplan.Invalid("início de vigência inválido: use AAAA-MM-DD", lessonplan.FieldError{Field: "valid_from", Reason: "invalid"})
	}
	if p.ValidFrom < today {
		return lessonplan.Invalid("a vigência não pode começar no passado: o custo já gravado não muda",
			lessonplan.FieldError{Field: "valid_from", Reason: "past"})
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Note)) > maxNote {
		return lessonplan.Invalid("observação longa demais", lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	return nil
}

// Book é o cadastro inteiro, para achar o preço de um modelo num dia.
type Book struct {
	byKey map[string][]Price // provedor|modelo, ordenado por vigência e cadastro
}

func key(provider, model string) string { return provider + "|" + model }

// NewBook organiza os preços.
func NewBook(prices []Price) Book {
	b := Book{byKey: map[string][]Price{}}
	for _, p := range prices {
		k := key(p.Provider, p.Model)
		b.byKey[k] = append(b.byKey[k], p)
	}
	for _, list := range b.byKey {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].ValidFrom != list[j].ValidFrom {
				return list[i].ValidFrom < list[j].ValidFrom
			}
			return list[i].CreatedAt.Before(list[j].CreatedAt)
		})
	}
	return b
}

// Empty indica cadastro vazio.
func (b Book) Empty() bool { return len(b.byKey) == 0 }

// On devolve o preço em vigor no dia (AAAA-MM-DD).
func (b Book) On(provider, model, day string) (Price, bool) {
	var found Price
	ok := false
	for _, p := range b.byKey[key(provider, model)] {
		if p.ValidFrom > day {
			break
		}
		found, ok = p, true
	}
	return found, ok
}

// Cost é o custo do consumo pelo preço do dia.
func (b Book) Cost(provider, model, day string, t usage.Tokens) (int64, bool) {
	p, ok := b.On(provider, model, day)
	if !ok {
		return 0, false
	}
	return usage.Cost(p.RatesFor(t), t), true
}

// CacheSaving é a economia do cache pelo preço do dia.
func (b Book) CacheSaving(provider, model, day string, t usage.Tokens) (int64, bool) {
	p, ok := b.On(provider, model, day)
	if !ok {
		return 0, false
	}
	return usage.CacheSaving(p.RatesFor(t), t), true
}

// Current lista o preço vigente de cada provedor e modelo no dia, por provedor e modelo.
func (b Book) Current(day string) []Price {
	out := make([]Price, 0, len(b.byKey))
	for _, list := range b.byKey {
		if len(list) == 0 {
			continue
		}
		if p, ok := b.On(list[0].Provider, list[0].Model, day); ok {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Provider != out[j].Provider {
			return out[i].Provider < out[j].Provider
		}
		return out[i].Model < out[j].Model
	})
	return out
}

// History lista todas as versões, da mais nova para a mais antiga.
func (b Book) History() []Price {
	out := make([]Price, 0)
	for _, list := range b.byKey {
		out = append(out, list...)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out
}

// Seed é a tabela de lista do código, para a primeira carga do cadastro.
func Seed(provider string, now time.Time) []Price {
	out := make([]Price, 0)
	idx := map[string]int{}
	long := map[string]usage.Rates{}
	for _, mp := range usage.PriceList() {
		r := usage.Rates{Input: mp.Input, Output: mp.Output, CacheRead: mp.CacheRead, CacheWrite: mp.CacheWrite}
		if mp.Tier != "" {
			long[mp.Model] = r
			continue
		}
		idx[mp.Model] = len(out)
		out = append(out, Price{Provider: provider, Model: mp.Model, Rates: r, ValidFrom: SeedValidFrom,
			Note: "Migrado da tabela de lista do código (consulta de " + usage.PriceListDate + ")", CreatedAt: now, CreatedBy: "migracao"})
	}
	for model, r := range long {
		if i, ok := idx[model]; ok {
			rr := r
			out[i].LongPrompt, out[i].LongPromptAbove = &rr, usage.LongPromptTokens
		}
	}
	return out
}
