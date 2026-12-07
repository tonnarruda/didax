package quizzes

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/quiz"
	"github.com/tonnarruda/didax/backend/internal/pkg/pdfdoc"
)

// Export é o arquivo gerado para download.
type Export struct {
	Filename    string
	ContentType string
	Body        []byte
}

// ExportPDF gera o PDF do quiz para baixar direto, no padrão dos PDFs do
// Didax (QZ-09): perguntas com as alternativas A), B)… e, em página nova, o
// gabarito. Mesmo gerador (pdfdoc) da prova.
func (s *Service) ExportPDF(ctx context.Context, actor lessonplan.Actor, id string) (*Export, error) {
	q, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	body, err := buildQuizPDF(q).Bytes()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar o PDF do quiz", err)
	}
	return &Export{Filename: assessments.FileSlug(q.Title) + ".pdf", ContentType: "application/pdf", Body: body}, nil
}

func buildQuizPDF(q *quiz.Quiz) *pdfdoc.Doc {
	d := pdfdoc.New(pdfdoc.Options{Title: q.Title})
	muted := pdfdoc.Ptr(pdfdoc.Hex("#64748b"))
	head := []pdfdoc.Item{pdfdoc.Para{Text: q.Title, Size: 16, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)}}
	if meta := strings.Join(nonEmpty(q.Subject, q.Grade), " · "); meta != "" {
		head = append(head, pdfdoc.Para{Text: meta, Size: 9.5, Color: muted, Before: 1})
	}
	head = append(head, pdfdoc.Para{Text: "Nome: ______________________________________   Data: ____/____/______", Size: 10, Before: 4})
	d.Add(pdfdoc.Block{Items: head, Keep: true, After: 6})

	for i, item := range q.Questions {
		items := []pdfdoc.Item{pdfdoc.Para{Text: item.Prompt, Size: 10.5, Hang: fmt.Sprintf("%d.", i+1), HangW: 7, HangColor: pdfdoc.Ptr(pdfdoc.Navy)}}
		if item.Type == quiz.TypePoll {
			items = append(items, pdfdoc.Para{Text: "(enquete: não há resposta certa)", Size: 8.5, Color: muted, Indent: 7})
		}
		for j, choice := range item.Choices {
			items = append(items, pdfdoc.Para{Text: choice, Size: 10, Indent: 9, Hang: string(rune('A'+j)) + ")", HangW: 6, Before: 1})
		}
		d.Add(pdfdoc.Block{Items: items, Keep: true, After: 5})
	}

	d.NewPage()
	d.Add(pdfdoc.Block{Items: []pdfdoc.Item{
		pdfdoc.Para{Text: "Gabarito", Size: 13, Style: pdfdoc.Bold, Color: pdfdoc.Ptr(pdfdoc.Navy)},
		pdfdoc.Rule{Color: pdfdoc.Navy, Thickness: 0.6, Before: 1.5, After: 3},
	}})
	for i, item := range q.Questions {
		answer := "Enquete (sem resposta certa)"
		if item.Correct >= 0 && item.Correct < len(item.Choices) {
			answer = fmt.Sprintf("%c) %s", 'A'+item.Correct, item.Choices[item.Correct])
		}
		d.Add(pdfdoc.Block{Keep: true, After: 1.5, Items: []pdfdoc.Item{
			pdfdoc.Para{Text: answer, Size: 10.5, Hang: fmt.Sprintf("%d.", i+1), HangW: 8},
		}})
	}
	return d
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
