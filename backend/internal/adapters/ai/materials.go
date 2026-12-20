package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

// MaterialInput é o pedido de geração de material.
type MaterialInput struct {
	Title   string
	Type    string
	Subject string
	Grade   string
	Outline []string
	Context string
}

// MaterialEngine gera material didático.
type MaterialEngine interface {
	GenerateMaterials(ctx context.Context, in MaterialInput) (material.Input, error)
}

// GenerateMaterials monta um material estável sem rede.
func (Fake) GenerateMaterials(_ context.Context, in MaterialInput) (material.Input, error) {
	kind := material.Type(strings.TrimSpace(in.Type))
	if kind == "" {
		kind = material.TypeWorksheet
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "Material de " + strings.TrimSpace(in.Subject)
	}
	out := material.Input{
		Title: title, Type: kind, Subject: in.Subject, Grade: in.Grade,
		Outline: append([]string(nil), in.Outline...),
		Body:    fmt.Sprintf("Material gerado sobre %s.", title),
	}
	if contextText := strings.TrimSpace(in.Context); contextText != "" {
		out.Body = out.Body + "\n\n" + contextText
	}
	if kind == material.TypeSlides {
		out.Slides = []material.Slide{{Title: title, Bullets: []string{"O que vamos aprender hoje"}, Notes: "Apresente o tema."}}
		for _, topic := range in.Outline {
			topic = strings.TrimSpace(topic)
			if topic == "" {
				continue
			}
			out.Slides = append(out.Slides, material.Slide{
				Title: topic, Bullets: []string{"Ideia principal de " + topic, "Exemplo do dia a dia"},
				Notes: "Pergunte à turma o que já sabe sobre " + topic + ".",
			})
		}
	}
	return out, nil
}
