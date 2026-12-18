// Package fx é o cadastro de câmbio US$ → R$ do backoffice
// (DIDAX-BACKOFFICE-001 §3.6). Cada cotação vale a partir de uma data e nunca
// é alterada nem apagada: uma cotação nova só vale dali em diante, então o
// que já foi calculado com a antiga não muda.
package fx

import (
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Limites de sanidade da cotação, em centavos de real por dólar (R$ 1,00 a R$ 50,00).
const (
	MinBRLPerUSDCents = 100
	MaxBRLPerUSDCents = 5_000
	maxNote           = 300
	dayLayout         = "2006-01-02"
)

// Rate é uma cotação cadastrada.
type Rate struct {
	ID             string
	BRLPerUSDCents int64
	// ValidFrom é o primeiro dia (AAAA-MM-DD, horário de Brasília) em que vale.
	ValidFrom string
	Note      string
	CreatedAt time.Time
	CreatedBy string
}

// Validate confere a cotação nova. today é o dia corrente (AAAA-MM-DD): a
// vigência não começa no passado, para não mexer no que já foi feito.
func (r Rate) Validate(today string) error {
	if r.BRLPerUSDCents < MinBRLPerUSDCents || r.BRLPerUSDCents > MaxBRLPerUSDCents {
		return lessonplan.Invalid("cotação fora do intervalo de R$ 1,00 a R$ 50,00",
			lessonplan.FieldError{Field: "brl_per_usd_cents", Reason: "out_of_range"})
	}
	if _, err := time.Parse(dayLayout, r.ValidFrom); err != nil {
		return lessonplan.Invalid("início de vigência inválido: use AAAA-MM-DD",
			lessonplan.FieldError{Field: "valid_from", Reason: "invalid"})
	}
	if r.ValidFrom < today {
		return lessonplan.Invalid("a vigência não pode começar no passado: o que já foi calculado não muda",
			lessonplan.FieldError{Field: "valid_from", Reason: "past"})
	}
	if utf8.RuneCountInString(strings.TrimSpace(r.Note)) > maxNote {
		return lessonplan.Invalid("observação longa demais", lessonplan.FieldError{Field: "note", Reason: "too_long"})
	}
	return nil
}

// Schedule é o histórico de cotações, para saber a que vale em cada dia.
type Schedule struct{ rates []Rate }

// NewSchedule ordena o histórico: por início de vigência e, no mesmo dia, a
// cadastrada por último vale (correção de uma cotação ainda futura).
func NewSchedule(rates []Rate) Schedule {
	out := append([]Rate(nil), rates...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].ValidFrom != out[j].ValidFrom {
			return out[i].ValidFrom < out[j].ValidFrom
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return Schedule{rates: out}
}

// Empty indica que não há cotação cadastrada.
func (s Schedule) Empty() bool { return len(s.rates) == 0 }

// On devolve a cotação em vigor no dia (AAAA-MM-DD). ok false antes da primeira.
func (s Schedule) On(day string) (Rate, bool) {
	var found Rate
	ok := false
	for _, r := range s.rates {
		if r.ValidFrom > day {
			break
		}
		found, ok = r, true
	}
	return found, ok
}

// Period é uma cotação com o fim da vigência calculado.
type Period struct {
	Rate
	// ValidTo é o último dia em que valeu; vazio se segue em vigor.
	ValidTo string
	// Superseded: cadastrada para o mesmo dia de outra mais nova, nunca valeu.
	Superseded bool
}

// History devolve as cotações da mais nova para a mais antiga, com o fim de
// vigência de cada uma.
func (s Schedule) History() []Period {
	n := len(s.rates)
	out := make([]Period, 0, n)
	for i, r := range s.rates {
		p := Period{Rate: r}
		if i+1 < n {
			next := s.rates[i+1]
			if next.ValidFrom == r.ValidFrom {
				p.Superseded = true
			} else if d, err := time.Parse(dayLayout, next.ValidFrom); err == nil {
				p.ValidTo = d.AddDate(0, 0, -1).Format(dayLayout)
			}
		}
		out = append(out, p)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
