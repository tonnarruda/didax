// Package correctionpack é o pacote de correções do Letramento
// (DIDAX-COM-002): a escola compra N correções válidas por alguns meses.
// Uma correção é um texto de aluno corrigido pela IA, com a transcrição da
// foto inclusa; gerar tema não consome, mas o custo dele entra no preço.
package correctionpack

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Partes que consomem correção (DIDAX-COM-004 R-04): a fluência leitora não
// consome (o reconhecimento de fala não é cobrado).
var chargedParts = []school.Module{school.ModuleProducaoTextual, school.ModuleRedacaoEnem}

// ChargedParts devolve as partes que consomem correção.
func ChargedParts() []school.Module { return append([]school.Module(nil), chargedParts...) }

// covers diz se o escopo cobre a parte. Escopo vazio (pacote antigo) cobre
// todas as partes cobradas.
func covers(scope []school.Module, part school.Module) bool {
	if len(scope) == 0 {
		return true
	}
	for _, m := range scope {
		if m == part {
			return true
		}
	}
	return false
}

// normalizeScope ordena e confere o escopo.
func normalizeScope(scope []school.Module) ([]school.Module, bool) {
	if len(scope) == 0 {
		return nil, true
	}
	norm, err := school.NormalizeModules(scope)
	if err != nil {
		return nil, false
	}
	for _, m := range norm {
		if !covers(chargedParts, m) {
			return nil, false
		}
	}
	return norm, true
}

// Limites de entrada.
const (
	MaxCorrections = 1_000_000
	MaxMonths      = 36
	MaxPriceCents  = 100_000_000_00
	MaxName        = 80
	MaxNote        = 300
)

// Offer é um item do catálogo de pacotes, editável no backoffice.
type Offer struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Corrections    int    `json:"corrections"`
	ValidityMonths int    `json:"validity_months"`
	PriceCents     int64  `json:"price_cents"`
	// Scope são as partes do Letramento que o pacote cobre, com saldo único
	// entre elas (R-04). Vazio: produção textual e Redação ENEM.
	Scope     []school.Module `json:"scope"`
	Active    bool            `json:"active"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Normalize limpa espaços.
func (o Offer) Normalize() Offer {
	o.Name = strings.TrimSpace(o.Name)
	if norm, ok := normalizeScope(o.Scope); ok {
		o.Scope = norm
	}
	return o
}

// Validate confere o item do catálogo.
func (o Offer) Validate() error {
	var fe []lessonplan.FieldError
	add := func(f, r string) { fe = append(fe, lessonplan.FieldError{Field: f, Reason: r}) }
	if o.Name == "" {
		add("name", "required")
	} else if utf8.RuneCountInString(o.Name) > MaxName {
		add("name", "too_long")
	}
	if o.Corrections < 1 || o.Corrections > MaxCorrections {
		add("corrections", "out_of_range")
	}
	if o.ValidityMonths < 1 || o.ValidityMonths > MaxMonths {
		add("validity_months", "out_of_range")
	}
	if o.PriceCents < 0 || o.PriceCents > MaxPriceCents {
		add("price_cents", "out_of_range")
	}
	if _, ok := normalizeScope(o.Scope); !ok {
		add("scope", "invalid")
	}
	if len(fe) > 0 {
		return lessonplan.Invalid("confira o pacote de correções", fe...)
	}
	return nil
}

// Defaults é o catálogo inicial. O preço nasce zerado: a Didax ainda não
// definiu o valor e o backoffice mostra o custo medido para ajudar.
//
// O catálogo do DIDAX-COM-005 §7.2: cinco pacotes válidos por 12 meses. O
// preço nasce zerado: o backoffice sugere o mínimo pelo custo medido e pela
// margem alvo (§7.3), e o operador cadastra o definitivo.
func Defaults() []Offer {
	return []Offer{
		{ID: "pack_100_12", Name: "Letramento 100", Corrections: 100, ValidityMonths: 12, Active: true},
		{ID: "pack_300_12", Name: "Letramento 300", Corrections: 300, ValidityMonths: 12, Active: true},
		{ID: "pack_500_12", Name: "Letramento 500", Corrections: 500, ValidityMonths: 12, Active: true},
		{ID: "pack_1000_12", Name: "Letramento 1.000", Corrections: 1000, ValidityMonths: 12, Active: true},
		{ID: "pack_3000_12", Name: "Letramento 3.000", Corrections: 3000, ValidityMonths: 12, Active: true},
	}
}

// MinPriceCents é o preço mínimo de n correções para a margem dada (§7.3):
// custo ÷ (1 − margem), arredondado para cima. 0 sem custo medido.
func MinPriceCents(perCorrectionCents float64, n, marginPct int) int64 {
	if perCorrectionCents <= 0 || n <= 0 || marginPct < 0 || marginPct >= 100 {
		return 0
	}
	cost := perCorrectionCents * float64(n)
	v := cost * 100 / float64(100-marginPct)
	c := int64(v)
	if float64(c) < v {
		c++
	}
	return c
}

// MarginPct é a margem de contribuição do pacote ao preço dado, sobre o
// custo de IA medido; ok false sem preço ou sem custo.
func MarginPct(perCorrectionCents float64, n int, priceCents int64) (int, bool) {
	if priceCents <= 0 || perCorrectionCents <= 0 || n <= 0 {
		return 0, false
	}
	cost := perCorrectionCents * float64(n)
	return int((float64(priceCents) - cost) * 100 / float64(priceCents)), true
}

// Pack é um pacote lançado numa escola.
type Pack struct {
	ID          string
	TenantID    string
	OfferID     string
	Name        string
	Corrections int
	Used        int
	PriceCents  int64
	// Scope: as partes que o pacote cobre, copiadas da oferta. Vazio: todas.
	Scope []school.Module
	// StartsAt é o lançamento; ExpiresAt, o fim da validade (exclusivo).
	StartsAt  time.Time
	ExpiresAt time.Time
	Note      string
	CreatedBy string
	CreatedAt time.Time
}

// Remaining é o que sobra do pacote.
func (p Pack) Remaining() int { return max(p.Corrections-p.Used, 0) }

// Expired: a validade acabou.
func (p Pack) Expired(now time.Time) bool { return !now.Before(p.ExpiresAt) }

// Covers diz se o pacote cobre a parte.
func (p Pack) Covers(part school.Module) bool { return covers(p.Scope, part) }

// Usable: ainda vale e tem correção.
func (p Pack) Usable(now time.Time) bool { return !p.Expired(now) && p.Remaining() > 0 }

// NewPack monta o pacote a partir do catálogo, valendo de now até
// now + meses da oferta.
func NewPack(id, tenantID string, o Offer, note, by string, now time.Time) (Pack, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > MaxNote {
		return Pack{}, lessonplan.Invalid("observação longa demais", lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	if err := o.Validate(); err != nil {
		return Pack{}, err
	}
	if !o.Active {
		return Pack{}, lessonplan.Invalid("este pacote está inativo no catálogo", lessonplan.FieldError{Field: "offer_id", Reason: "inactive"})
	}
	return Pack{ID: id, TenantID: tenantID, OfferID: o.ID, Name: o.Name, Corrections: o.Corrections, PriceCents: o.PriceCents, Scope: o.Normalize().Scope,
		StartsAt: now, ExpiresAt: now.AddDate(0, o.ValidityMonths, 0), Note: note, CreatedBy: by, CreatedAt: now}, nil
}

// Use é o consumo de uma correção; Key é a chave de idempotência.
type Use struct {
	Key      string
	TenantID string
	PackID   string
	UserID   string
	At       time.Time
	Refunded bool
}

// Balance é o saldo da escola num instante.
type Balance struct {
	// Remaining soma os pacotes válidos.
	Remaining int
	// NextExpiry é o vencimento do pacote válido que vence primeiro; zero sem pacote.
	NextExpiry time.Time
	// NextExpiryRemaining é o que vence em NextExpiry.
	NextExpiryRemaining int
	// Packs vem do lançamento mais recente para o mais antigo.
	Packs []Pack
}

// Summarize monta o saldo.
func Summarize(packs []Pack, now time.Time) Balance {
	b := Balance{Packs: append([]Pack(nil), packs...)}
	sort.SliceStable(b.Packs, func(i, j int) bool { return b.Packs[i].CreatedAt.After(b.Packs[j].CreatedAt) })
	for _, p := range ConsumeOrder(packs, now) {
		b.Remaining += p.Remaining()
		if b.NextExpiry.IsZero() {
			b.NextExpiry, b.NextExpiryRemaining = p.ExpiresAt, p.Remaining()
		}
	}
	return b
}

// ForPart são os pacotes que cobrem a parte. part vazio: todos.
func ForPart(packs []Pack, part school.Module) []Pack {
	if part == "" {
		return packs
	}
	var out []Pack
	for _, p := range packs {
		if p.Covers(part) {
			out = append(out, p)
		}
	}
	return out
}

// ConsumeOrder são os pacotes usáveis, o que vence primeiro antes.
func ConsumeOrder(packs []Pack, now time.Time) []Pack {
	var out []Pack
	for _, p := range packs {
		if p.Usable(now) {
			out = append(out, p)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ExpiresAt.Before(out[j].ExpiresAt) })
	return out
}
