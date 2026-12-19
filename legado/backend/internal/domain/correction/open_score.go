package correction

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ScoreWithOpen calcula a nota (0–10) e o resumo de uma prova com objetivas
// pelo gabarito e discursivas pelos pontos da IA (openPoints): "Corrigir pelo
// gabarito" e importação por foto. A nota tem uma casa decimal, como a do campo
// de nota do professor (step 0,1), e é a mesma de ScoreFromItems(ScoreItems).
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
		if answersMatchChoices(key.Type, key.Answer, byIndex[key.ItemIndex], key.Choices) {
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
