package question

import (
	"regexp"
	"strings"
)

var choiceLetterPrefix = regexp.MustCompile(`(?i)^[A-Z][\)\.\:\-]\s*`)

// ValidateInput expõe a validação de Input (útil após SanitizeAI).
func ValidateInput(in Input) error {
	return validate(normalize(in))
}

// SanitizeAI corrige formatos comuns devolvidos por modelos de IA para
// compatibilizar com ValidateInput (ex.: "Verdadeiro"→"true", resposta "C"→texto da alternativa).
func SanitizeAI(in Input, defaults Input) Input {
	in = normalize(in)
	if in.Subject == "" {
		in.Subject = strings.TrimSpace(defaults.Subject)
	}
	if in.Grade == "" {
		in.Grade = strings.TrimSpace(defaults.Grade)
	}
	if in.Difficulty != DifficultyEasy && in.Difficulty != DifficultyMedium && in.Difficulty != DifficultyHard {
		if defaults.Difficulty == DifficultyEasy || defaults.Difficulty == DifficultyMedium || defaults.Difficulty == DifficultyHard {
			in.Difficulty = defaults.Difficulty
		} else {
			in.Difficulty = DifficultyMedium
		}
	}
	switch in.Type {
	case TypeTrueFalse:
		in.Choices = nil
		in.Answer = normalizeTrueFalse(in.Answer)
	case TypeMCQ:
		in.Answer = matchMCQAnswer(in.Choices, in.Answer)
	case TypeOpen:
		in.Choices = nil
	}
	return in
}

func normalizeTrueFalse(answer string) string {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "true", "verdadeiro", "verdade", "v", "certo", "sim":
		return "true"
	case "false", "falso", "f", "errado", "não", "nao":
		return "false"
	default:
		return answer
	}
}

func matchMCQAnswer(choices []string, answer string) string {
	answer = strings.TrimSpace(answer)
	if answer == "" || len(choices) == 0 {
		return answer
	}
	for _, choice := range choices {
		if strings.EqualFold(choice, answer) {
			return choice
		}
	}
	if matched := matchByLetter(choices, answer); matched != "" {
		return matched
	}
	stripped := choiceLetterPrefix.ReplaceAllString(answer, "")
	stripped = strings.TrimSpace(stripped)
	if stripped != "" && stripped != answer {
		for _, choice := range choices {
			if strings.EqualFold(choice, stripped) {
				return choice
			}
		}
		if matched := matchByLetter(choices, stripped); matched != "" {
			return matched
		}
	}
	for _, choice := range choices {
		choiceBody := strings.TrimSpace(choiceLetterPrefix.ReplaceAllString(choice, ""))
		if choiceBody != "" && (strings.EqualFold(choiceBody, answer) || strings.EqualFold(choiceBody, stripped)) {
			return choice
		}
	}
	return answer
}

func matchByLetter(choices []string, answer string) string {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return ""
	}
	upper := strings.ToUpper(answer)
	if len([]rune(upper)) == 1 {
		r := []rune(upper)[0]
		if r >= 'A' && r <= 'Z' {
			idx := int(r - 'A')
			if idx >= 0 && idx < len(choices) {
				return choices[idx]
			}
		}
	}
	if m := choiceLetterPrefix.FindString(answer); m != "" {
		letter := strings.ToUpper(strings.TrimSpace(m))[:1]
		idx := int(letter[0] - 'A')
		if idx >= 0 && idx < len(choices) {
			return choices[idx]
		}
	}
	return ""
}
