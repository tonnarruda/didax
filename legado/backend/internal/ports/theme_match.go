package ports

import (
	"strings"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// A busca do catálogo casa com qualquer palavra do assunto: "Ciclo da água"
// trazia EF06CI01 (misturas: "água e sal") como relacionada, no plano e nas
// questões, e a IA a escolhia (QA IA-PROFESSOR A-08). RelatedSkills decide
// primeiro se a série trata do assunto: cada palavra significativa dele
// precisa aparecer em alguma habilidade do recorte ("Razão e proporção": razão
// em EF07MA09, proporção em EF07MA17). "Ciclo da água" no 6º ano de Ciências
// não trata: "ciclo" não aparece em nenhuma.

// ThemeStems devolve o radical (4 primeiras letras, sem acento) de cada
// palavra significativa do assunto: palavras de 4 letras ou mais, fora as
// muito comuns. "Frações equivalentes" → [frac equi].
func ThemeStems(theme string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(identity.FoldAccents(strings.ToLower(theme)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len([]rune(w)) < 4 || themeStopwords[w] {
			continue
		}
		r := []rune(w)
		out = append(out, string(r[:4]))
	}
	return out
}

var themeStopwords = map[string]bool{
	"para": true, "como": true, "entre": true, "sobre": true, "pelo": true, "pela": true, "seus": true, "suas": true,
	"aula": true, "estudo": true, "introducao": true, "nocoes": true, "nocao": true,
	"elementos": true, "formas": true, "forma": true, "tipos": true, "conceito": true, "grau": true,
}

// MentionsAll diz se o texto tem uma palavra começando por cada radical.
func MentionsAll(text string, stems []string) bool {
	words := strings.FieldsFunc(identity.FoldAccents(strings.ToLower(text)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, stem := range stems {
		found := false
		for _, w := range words {
			if strings.HasPrefix(w, stem) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// RelatedSkills devolve as habilidades do recorte ligadas ao assunto, as que
// citam mais palavras dele primeiro, e se a série trata do assunto (covered).
// Sem cobertura, nenhuma é relacionada: a citação de uma palavra solta
// ("água") não basta.
func RelatedSkills(skills []BNCCSkill, theme string) (related []BNCCSkill, covered bool) {
	stems := ThemeStems(theme)
	if len(stems) == 0 {
		return nil, false
	}
	hits := make([]int, len(skills))
	for _, stem := range stems {
		found := false
		for i, s := range skills {
			if MentionsAll(s.Description, []string{stem}) {
				hits[i]++
				found = true
			}
		}
		if !found {
			return nil, false
		}
	}
	for n := len(stems); n >= 1; n-- {
		for i, s := range skills {
			if hits[i] == n {
				related = append(related, s)
			}
		}
	}
	return related, true
}
