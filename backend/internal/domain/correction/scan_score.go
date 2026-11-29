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
	t := tallyWithOpen(keys, answers, openPoints)
	score := math.Round(t.earned/t.total*10*100) / 100

	var b strings.Builder
	t.writeObjectives(&b)
	if t.openTotal > 0 {
		fmt.Fprintf(&b, "; discursivas %s/%s pontos pela IA", formatPoints(t.openEarned), formatPoints(t.openTotal))
		if len(t.unscored) > 0 {
			fmt.Fprintf(&b, " (sem pontuação da IA, revise: %s)", strings.Join(t.unscored, ", "))
		}
	}
	fmt.Fprintf(&b, ". Nota %s/10.", formatPoints(score))
	return score, b.String()
}

// ScoreWithOpen calcula a nota (0–10) do "Corrigir pelo gabarito" numa prova
// com discursiva: objetivas pelo gabarito e discursivas pelos pontos sugeridos
// pela IA (openPoints). A conta é a de ScoreScan, mas a nota tem uma casa
// decimal, como a do campo de nota do professor (step 0,1): com duas casas o
// navegador recusava salvar a nota sugerida.
//
// Discursiva em branco entra em openPoints com 0 pelo serviço, sem passar pela
// IA. Discursiva ausente de openPoints vale 0 e aparece no resumo para revisão.
func ScoreWithOpen(keys []ItemKey, answers []Answer, openPoints map[int]float64) (float64, string) {
	if len(keys) == 0 {
		return 0, "sem questões para corrigir"
	}
	t := tallyWithOpen(keys, answers, openPoints)
	score := round1(t.earned / t.total * 10)

	parts := make([]string, 0, 2)
	if t.objCount > 0 {
		var b strings.Builder
		t.writeObjectives(&b)
		parts = append(parts, strings.TrimPrefix(b.String(), AutoPrefix+": "))
	}
	if t.openTotal > 0 {
		open := fmt.Sprintf("discursivas %s/%s pontos sugeridos pela IA", formatPoints(t.openEarned), formatPoints(t.openTotal))
		if len(t.unscored) > 0 {
			open += fmt.Sprintf(" (sem pontuação, revise: %s)", strings.Join(t.unscored, ", "))
		}
		parts = append(parts, open)
	}
	return score, fmt.Sprintf("%s: %s. Nota %s/10.", AutoPrefix, strings.Join(parts, "; "), formatPoints(score))
}

// openTally é a soma de uma prova com objetivas pelo gabarito e discursivas
// por pontos dados de fora (IA).
type openTally struct {
	earned, total, openEarned, openTotal float64
	objCount, objRight                   int
	wrong, unscored                      []string
}

func tallyWithOpen(keys []ItemKey, answers []Answer, openPoints map[int]float64) openTally {
	byIndex := make(map[int]string, len(answers))
	for _, a := range answers {
		byIndex[a.ItemIndex] = a.Text
	}
	var t openTally
	for _, key := range keys {
		weight := key.Points
		if weight <= 0 {
			weight = 1
		}
		t.total += weight
		label := strconv.Itoa(key.ItemIndex + 1)
		if key.Type == "open" {
			t.openTotal += weight
			p, ok := openPoints[key.ItemIndex]
			if !ok {
				t.unscored = append(t.unscored, label)
				continue
			}
			p = math.Max(0, math.Min(weight, p))
			t.openEarned += p
			t.earned += p
			continue
		}
		t.objCount++
		if answersMatch(key.Type, key.Answer, byIndex[key.ItemIndex]) {
			t.objRight++
			t.earned += weight
		} else {
			t.wrong = append(t.wrong, label)
		}
	}
	return t
}

func (t openTally) writeObjectives(b *strings.Builder) {
	fmt.Fprintf(b, "%s: objetivas %d/%d certas pelo gabarito", AutoPrefix, t.objRight, t.objCount)
	if len(t.wrong) > 0 {
		fmt.Fprintf(b, " (erradas ou em branco: %s)", strings.Join(t.wrong, ", "))
	}
}

func formatPoints(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
}
