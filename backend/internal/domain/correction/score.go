package correction

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

// ItemKey é o gabarito + peso de uma questão para correção automática.
type ItemKey struct {
	ItemIndex int
	Points    float64
	Answer    string
	Type      string
	// QuestionID e SkillCodes identificam a questão e as habilidades da BNCC
	// no momento da correção. Não pontuam: são copiados para o ItemScore.
	QuestionID string
	SkillCodes []string
	// SaebCodes: descritores do Saeb da questão (SPEC-022 SA-03), copiados
	// como SkillCodes.
	SaebCodes []string
}

// ScoreOutOfTen calcula a nota na escala 0–10 a partir dos pesos e do gabarito.
// Questões corretas somam o peso; a nota final é (acertos/total)*10.
// Usa ItemIndex de cada chave para localizar a resposta do aluno.
func ScoreOutOfTen(keys []ItemKey, answers []Answer) (float64, string) {
	if len(keys) == 0 {
		return 0, "sem questões para corrigir"
	}
	byIndex := make(map[int]string, len(answers))
	for _, a := range answers {
		byIndex[a.ItemIndex] = a.Text
	}
	var earned, total float64
	correct := 0
	for _, key := range keys {
		weight := key.Points
		if weight <= 0 {
			weight = 1
		}
		total += weight
		if answersMatch(key.Type, key.Answer, byIndex[key.ItemIndex]) {
			earned += weight
			correct++
		}
	}
	if total <= 0 {
		return 0, "pesos inválidos"
	}
	score := round1((earned / total) * 10)
	detail := fmt.Sprintf("Correção automática: %d/%d questões certas (pesos %.1f/%.1f). Nota %.1f/10.",
		correct, len(keys), earned, total, score)
	return score, detail
}

// AutoPrefix marca o resumo que a correção automática anexa ao feedback. Serve
// para trocar o resumo anterior em vez de acumular a cada clique.
const AutoPrefix = "Correção automática"

func answersMatch(kind, expected, got string) bool {
	a := normalizeAnswer(kind, expected)
	b := normalizeAnswer(kind, got)
	return a != "" && a == b
}

func normalizeAnswer(kind, raw string) string {
	s := strings.TrimSpace(strings.ToLower(raw))
	s = collapseSpaces(s)
	s = stripCorrectionComment(s)
	if kind == "true_false" {
		switch s {
		case "true", "verdadeiro", "v", "1":
			return "verdadeiro"
		case "false", "falso", "f", "0":
			return "falso"
		}
	}
	return s
}

// stripCorrectionComment remove a conferência que a IA anexa à resposta extraída
// do scan (ex.: "76 356 (errado, gabarito: 76 365)"), preservando só o que o
// aluno respondeu. Recebe o texto já em minúsculas e sem espaços duplicados.
func stripCorrectionComment(s string) string {
	open := strings.Index(s, "(")
	if open <= 0 {
		return s
	}
	inner := strings.TrimSpace(s[open+1:])
	for _, prefix := range []string{"errado", "correto", "incorreto", "gabarito"} {
		if strings.HasPrefix(inner, prefix) {
			return strings.TrimSpace(s[:open])
		}
	}
	return s
}

func collapseSpaces(s string) string {
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
