package ai

import (
	"sort"

	"github.com/tonnarruda/didax/backend/internal/ports"
)

// feedbackAnswer é uma resposta do aluno como o modelo recebe: com o número
// da questão como a prova mostra (começando em 1), não o índice interno.
// Com o índice base 0, o feedback citava "questão 16" para a Questão 17 da
// tela (QA HAIKU-PROMPTS R1 e R2, Haiku e Sonnet).
type feedbackAnswer struct {
	Questao  int    `json:"questao"`
	Resposta string `json:"resposta"`
}

// feedbackPayload é o que vai ao modelo. O nome do aluno não vai: o serviço
// de correções já o omite por privacidade de menores (commit 9da99d4).
type feedbackPayload struct {
	Respostas []feedbackAnswer `json:"respostas"`
}

func feedbackBriefing(in ports.FeedbackInput) feedbackPayload {
	out := feedbackPayload{Respostas: make([]feedbackAnswer, 0, len(in.Answers))}
	for _, a := range in.Answers {
		out.Respostas = append(out.Respostas, feedbackAnswer{Questao: a.ItemIndex + 1, Resposta: a.Text})
	}
	sort.SliceStable(out.Respostas, func(i, j int) bool { return out.Respostas[i].Questao < out.Respostas[j].Questao })
	return out
}
