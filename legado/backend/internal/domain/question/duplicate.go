package question

import (
	"strings"
	"unicode"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// Questões repetidas (QA IA-PROFESSOR A-20): os lotes de uma geração saem em
// paralelo e devolviam a mesma questão com outros números ("Marina dividiu
// uma barra de chocolate…" com 2/4 e 4/8 numa, 6/12 e 2/4 na outra). Duas
// questões são repetidas quando o enunciado tem quase as mesmas palavras de
// conteúdo, ignorando números, acentos, caixa e palavras curtas.

// duplicateThreshold é a fração de palavras de conteúdo em comum (Jaccard)
// a partir da qual duas questões contam como a mesma. Calibrado com as
// questões reais da rodada de QA: repetidas deram 0,58 a 1,00 (mesmo
// cenário ou mesmo molde com outro número); diferentes do mesmo tema, 0,36
// ou menos.
const duplicateThreshold = 0.5

// contentWords são as palavras de conteúdo do enunciado: 4 letras ou mais,
// sem números, sem acento.
func contentWords(prompt string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(identity.FoldAccents(strings.ToLower(prompt)), func(r rune) bool {
		return !unicode.IsLetter(r)
	}) {
		if len([]rune(w)) >= 4 && !duplicateStopwords[w] {
			out[w] = true
		}
	}
	return out
}

var duplicateStopwords = map[string]bool{
	"qual": true, "quais": true, "para": true, "como": true, "sobre": true, "entre": true, "isso": true,
	"esta": true, "este": true, "essa": true, "esse": true, "afirmacao": true, "alternativa": true,
	"correta": true, "verdadeiro": true, "falso": true, "explique": true, "responda": true, "abaixo": true,
}

// NearDuplicate diz se dois enunciados são a mesma questão.
func NearDuplicate(a, b string) bool {
	return similarity(contentWords(a), contentWords(b)) >= duplicateThreshold
}

func similarity(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for w := range a {
		if b[w] {
			inter++
		}
	}
	return float64(inter) / float64(len(a)+len(b)-inter)
}

// DuplicateIndexes devolve as posições (a partir de 0) das questões que
// repetem uma anterior da lista ou um dos enunciados de avoid (questões que já
// existem no banco). A primeira de cada par fica; a seguinte é a repetida.
func DuplicateIndexes(items []Input, avoid []string) []int {
	seen := make([]map[string]bool, 0, len(items)+len(avoid))
	for _, p := range avoid {
		seen = append(seen, contentWords(p))
	}
	var dups []int
	for i, it := range items {
		words := contentWords(it.Prompt)
		dup := false
		for _, s := range seen {
			if similarity(words, s) >= duplicateThreshold {
				dup = true
				break
			}
		}
		if dup {
			dups = append(dups, i)
			continue
		}
		seen = append(seen, words)
	}
	return dups
}
