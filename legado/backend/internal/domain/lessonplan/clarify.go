package lessonplan

import "strings"

// Perguntas de clarificação (P2.1): antes de gerar, a IA lê o briefing e
// pergunta o que falta para o plano sair específico. As respostas voltam no
// briefing da geração.

const (
	MaxClarifyQuestions = 3
	maxClarifyOptions   = 5
)

// ClarifyQuestion é uma pergunta de múltipla escolha. O professor sempre
// pode responder com texto livre ("Outro"), então as opções não precisam
// cobrir tudo.
type ClarifyQuestion struct {
	Question string
	Options  []string
}

// ClarifyOutput são as perguntas devolvidas pela IA. Lista vazia é válida:
// o briefing já basta.
type ClarifyOutput struct {
	Questions []ClarifyQuestion
}

// Clean apara textos, descarta perguntas sem texto ou com menos de duas
// opções e limita a quantidade. A IA às vezes exagera; o professor não deve
// receber um questionário.
func (o ClarifyOutput) Clean() ClarifyOutput {
	out := ClarifyOutput{Questions: []ClarifyQuestion{}}
	for _, q := range o.Questions {
		text := strings.TrimSpace(q.Question)
		var opts []string
		seen := map[string]bool{}
		for _, op := range q.Options {
			op = strings.TrimSpace(op)
			if op == "" || seen[strings.ToLower(op)] {
				continue
			}
			seen[strings.ToLower(op)] = true
			opts = append(opts, op)
		}
		if text == "" || len(opts) < 2 {
			continue
		}
		if len(opts) > maxClarifyOptions {
			opts = opts[:maxClarifyOptions]
		}
		out.Questions = append(out.Questions, ClarifyQuestion{Question: text, Options: opts})
		if len(out.Questions) == MaxClarifyQuestions {
			break
		}
	}
	return out
}
