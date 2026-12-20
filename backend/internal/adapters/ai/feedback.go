package ai

import (
	"context"
	"strings"
)

// FeedbackInput é o pedido de sugestão de comentário.
type FeedbackInput struct {
	Title   string
	Answers []string
}

// FeedbackEngine sugere comentário; a nota final continua com o professor.
type FeedbackEngine interface {
	SuggestFeedback(ctx context.Context, in FeedbackInput) (string, error)
}

// SuggestFeedback devolve um comentário estável sem rede.
func (Fake) SuggestFeedback(_ context.Context, in FeedbackInput) (string, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "a avaliação"
	}
	return "Revise com o aluno os pontos de " + title + " e peça um exemplo a mais.", nil
}
