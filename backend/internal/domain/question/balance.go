package question

import (
	"math/rand/v2"
	"regexp"
	"strings"
)

// positionalChoice reconhece alternativas que dependem da ordem ("todas as
// anteriores", "nenhuma das alternativas acima", "A e B"): trocar a posição
// delas muda o sentido da questão.
var positionalChoice = regexp.MustCompile(`(?i)\b(todas|nenhuma|ambas)\b.*\b(anteriores|acima|alternativas|op[çc][õo]es)\b|^[a-e]\s+e\s+[a-e]$`)

// BalanceAnswers decide no servidor a posição do gabarito das questões de
// múltipla escolha. A IA tende a escrever a correta primeiro: em produção
// (2026-12-08) as 50 questões de uma avaliação saíram com gabarito A. Entre
// as questões com o mesmo número de alternativas, as letras saem
// equilibradas (50 com 4 alternativas: 12 ou 13 de cada) e em ordem
// aleatória; os distratores são embaralhados nas outras posições. O gabarito
// é guardado como texto, então só a ordem de Choices muda.
//
// Fica como veio a questão cuja resposta não bate com uma alternativa, que
// tem alternativas repetidas, com letra no texto ("A) ...") ou que dependem
// da ordem ("todas as anteriores").
func BalanceAnswers(items []Input, r *rand.Rand) {
	groups := map[int][]int{} // número de alternativas → índices das questões
	for i, item := range items {
		if shuffleable(item) {
			n := len(item.Choices)
			groups[n] = append(groups[n], i)
		}
	}
	for n, idx := range groups {
		// Letras em rodízio (A, B, C, D, A, …) e depois embaralhadas: a
		// contagem fica equilibrada e a sequência não tem padrão.
		targets := make([]int, len(idx))
		for k := range targets {
			targets[k] = k % n
		}
		r.Shuffle(len(targets), func(a, b int) { targets[a], targets[b] = targets[b], targets[a] })
		for k, i := range idx {
			items[i].Choices = placeAnswer(items[i].Choices, items[i].Answer, targets[k], r)
		}
	}
}

// placeAnswer devolve as alternativas com a correta na posição target e os
// distratores embaralhados nas demais.
func placeAnswer(choices []string, answer string, target int, r *rand.Rand) []string {
	distractors := make([]string, 0, len(choices)-1)
	for _, c := range choices {
		if c != answer {
			distractors = append(distractors, c)
		}
	}
	r.Shuffle(len(distractors), func(a, b int) { distractors[a], distractors[b] = distractors[b], distractors[a] })
	out := make([]string, 0, len(choices))
	out = append(out, distractors[:target]...)
	out = append(out, answer)
	return append(out, distractors[target:]...)
}

func shuffleable(item Input) bool {
	if item.Type != TypeMCQ || len(item.Choices) < 2 {
		return false
	}
	seen := map[string]bool{}
	hits := 0
	for _, c := range item.Choices {
		key := strings.ToLower(strings.TrimSpace(c))
		if seen[key] || choiceLetterPrefix.MatchString(c) || positionalChoice.MatchString(c) {
			return false
		}
		seen[key] = true
		if c == item.Answer {
			hits++
		}
	}
	return hits == 1
}
