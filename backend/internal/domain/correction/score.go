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
	// Choices são as alternativas da objetiva: a folha lida pela IA traz a
	// marcação como "C) 24", "C" ou "24", e as três casam com o gabarito
	// (QA IA-PROFESSOR A-29).
	Choices []string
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
		if answersMatchChoices(key.Type, key.Answer, byIndex[key.ItemIndex], key.Choices) {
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
	return answersMatchChoices(kind, expected, got, nil)
}

// answersMatchChoices casa a resposta com o gabarito. Na objetiva com
// alternativas, aceita a letra ("C"), a letra com o texto ("C) 24", "c. 24")
// ou só o texto ("24"). A resposta lida da folha vinha com a letra e a
// objetiva certa zerava (QA IA-PROFESSOR A-29).
func answersMatchChoices(kind, expected, got string, choices []string) bool {
	a := normalizeAnswer(kind, expected)
	b := normalizeAnswer(kind, got)
	if a == "" {
		return false
	}
	if a == b {
		return true
	}
	if kind != "mcq" || len(choices) == 0 {
		return false
	}
	letter, rest := splitChoiceLetter(b)
	if letter < 0 || letter >= len(choices) {
		return false
	}
	chosen := normalizeAnswer(kind, choices[letter])
	// Só a letra, ou letra e texto que concordam com a alternativa. Letra e
	// texto que se contradizem ("A) 24" com A = 30) não contam como certa.
	return chosen == a && (rest == "" || rest == chosen)
}

// ChoiceIndex é a posição da alternativa certa, com o gabarito em qualquer das
// formas que a correção aceita (letra, letra e texto, ou só o texto). -1 quando
// nenhuma ou mais de uma alternativa casa: o gabarito é ambíguo.
func ChoiceIndex(answer string, choices []string) int {
	a := normalizeAnswer("mcq", answer)
	if a == "" {
		return -1
	}
	found := -1
	for i, c := range choices {
		if normalizeAnswer("mcq", c) != a {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = i
	}
	if found >= 0 {
		return found
	}
	letter, rest := splitChoiceLetter(a)
	if letter < 0 || letter >= len(choices) {
		return -1
	}
	if _, text := splitChoiceLetter(normalizeAnswer("mcq", choices[letter])); rest == "" || rest == text || rest == normalizeAnswer("mcq", choices[letter]) {
		return letter
	}
	return -1
}

// splitChoiceLetter separa "c) 24" em (2, "24"); "c" em (2, ""). Sem letra de
// alternativa no começo, devolve (-1, s).
func splitChoiceLetter(s string) (int, string) {
	if len(s) == 0 || s[0] < 'a' || s[0] > 'e' {
		return -1, s
	}
	idx := int(s[0] - 'a')
	if len(s) == 1 {
		return idx, ""
	}
	switch s[1] {
	case ')', '.', '-', ':', ' ':
		return idx, strings.TrimSpace(strings.TrimLeft(s[2:], " )-.:"))
	}
	return -1, s
}

// TrueFalseLabel devolve "Verdadeiro" ou "Falso" para as formas que a IA e o
// gabarito usam (true, v, verdadeiro...). O que o sistema grava e mostra fica
// em português (QA IA-PROFESSOR A-28). Outro valor volta como veio.
func TrueFalseLabel(raw string) string {
	switch normalizeAnswer("true_false", raw) {
	case "verdadeiro":
		return "Verdadeiro"
	case "falso":
		return "Falso"
	}
	return raw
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
