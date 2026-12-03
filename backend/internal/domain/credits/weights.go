package credits

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Tabela de pesos editável pelo backoffice (SPEC-018 CR-21). Os pesos do
// código (weights, WeightsVersion) são a tabela padrão: valem enquanto nenhum
// operador gravou uma versão. Cada gravação cria uma versão nova; nenhuma
// versão é alterada depois de gravada, e cada débito guarda a versão que usou.

// MaxWeight é o maior peso aceito por ação. Evita erro de digitação virar
// "uma mensagem de chat custa a franquia inteira".
const MaxWeight = 100

// WeightTable é uma versão da tabela de pesos.
type WeightTable struct {
	Version    string
	Weights    map[usage.Feature]int
	At         time.Time // zero na tabela padrão do código
	OperatorID string
	Note       string
	Default    bool // tabela do código, nunca gravada no banco
}

// DefaultTable devolve a tabela do código.
func DefaultTable() WeightTable {
	return WeightTable{Version: WeightsVersion, Weights: Weights(), Default: true}
}

// Weight devolve o peso da funcionalidade nesta tabela.
func (t WeightTable) Weight(f usage.Feature) (int, bool) {
	w, ok := t.Weights[f]
	return w, ok
}

// Features devolve as funcionalidades cobradas, em ordem estável.
func Features() []usage.Feature {
	out := make([]usage.Feature, 0, len(weights))
	for f := range weights {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ValidateWeights exige um peso inteiro de 1 a MaxWeight para cada
// funcionalidade cobrada, e nenhuma funcionalidade a mais: tabela incompleta
// deixaria uma rota de IA sem preço.
func ValidateWeights(in map[usage.Feature]int) error {
	var fields []lessonplan.FieldError
	for _, f := range Features() {
		w, ok := in[f]
		switch {
		case !ok:
			fields = append(fields, lessonplan.FieldError{Field: "weights." + string(f), Reason: "required"})
		case w < 1 || w > MaxWeight:
			fields = append(fields, lessonplan.FieldError{Field: "weights." + string(f), Reason: "out_of_range"})
		}
	}
	for f := range in {
		if _, ok := weights[f]; !ok {
			fields = append(fields, lessonplan.FieldError{Field: "weights." + string(f), Reason: "unknown"})
		}
	}
	if len(fields) > 0 {
		sort.Slice(fields, func(i, j int) bool { return fields[i].Field < fields[j].Field })
		return lessonplan.Invalid(fmt.Sprintf("pesos inválidos: cada funcionalidade precisa de um inteiro de 1 a %d", MaxWeight), fields...)
	}
	return nil
}

// SameWeights diz se as duas tabelas cobram igual.
func SameWeights(a, b map[usage.Feature]int) bool {
	if len(a) != len(b) {
		return false
	}
	for f, w := range a {
		if b[f] != w {
			return false
		}
	}
	return true
}

// NextVersion devolve a próxima versão no formato AAAA-MM-vN do mês de now
// (Brasília), depois da maior já usada naquele mês, contando a do código.
func NextVersion(now time.Time, used []string) string {
	prefix := Period(now) + "-v"
	n := 0
	for _, v := range used {
		if rest, ok := strings.CutPrefix(v, prefix); ok {
			if k, err := strconv.Atoi(rest); err == nil && k > n {
				n = k
			}
		}
	}
	return prefix + strconv.Itoa(n+1)
}
