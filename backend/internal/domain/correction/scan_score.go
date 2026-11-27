package correction

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ScoreScan calcula a nota (0–10) de uma prova importada por scan.
//
// A IA só lê as respostas e dá os pontos das questões abertas (openPoints,
// por ItemIndex). As objetivas são corrigidas aqui, pelo gabarito, como no
// "Corrigir pelo gabarito". Antes a nota inteira vinha da IA, que errava a
// soma e contava resposta errada como certa mesmo lendo tudo certo (QA
// HAIKU-PROMPTS R4: 4 de 10 notas fora do esperado, com leitura 100% certa).
//
// Pontos de aberta são limitados a [0, peso]. Aberta sem pontuação da IA
// vale 0 e aparece no resumo, para o professor revisar.
func ScoreScan(keys []ItemKey, answers []Answer, openPoints map[int]float64) (float64, string) {
	if len(keys) == 0 {
		return 0, "sem questões para corrigir"
	}
	byIndex := make(map[int]string, len(answers))
	for _, a := range answers {
		byIndex[a.ItemIndex] = a.Text
	}
	var earned, total, openEarned, openTotal float64
	objCount, objRight := 0, 0
	var wrong, unscored []string
	for _, key := range keys {
		weight := key.Points
		if weight <= 0 {
			weight = 1
		}
		total += weight
		label := strconv.Itoa(key.ItemIndex + 1)
		if key.Type == "open" {
			openTotal += weight
			p, ok := openPoints[key.ItemIndex]
			if !ok {
				unscored = append(unscored, label)
				continue
			}
			p = math.Max(0, math.Min(weight, p))
			openEarned += p
			earned += p
			continue
		}
		objCount++
		if answersMatch(key.Type, key.Answer, byIndex[key.ItemIndex]) {
			objRight++
			earned += weight
		} else {
			wrong = append(wrong, label)
		}
	}
	score := math.Round(earned/total*10*100) / 100

	var b strings.Builder
	fmt.Fprintf(&b, "%s: objetivas %d/%d certas pelo gabarito", AutoPrefix, objRight, objCount)
	if len(wrong) > 0 {
		fmt.Fprintf(&b, " (erradas ou em branco: %s)", strings.Join(wrong, ", "))
	}
	if openTotal > 0 {
		fmt.Fprintf(&b, "; discursivas %s/%s pontos pela IA", formatPoints(openEarned), formatPoints(openTotal))
		if len(unscored) > 0 {
			fmt.Fprintf(&b, " (sem pontuação da IA, revise: %s)", strings.Join(unscored, ", "))
		}
	}
	fmt.Fprintf(&b, ". Nota %s/10.", formatPoints(score))
	return score, b.String()
}

func formatPoints(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
}
