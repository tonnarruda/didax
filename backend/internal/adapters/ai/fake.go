// Package ai gera e transforma planos. Fake é determinístico; Claude usa a chave da Anthropic.
package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Input é o pedido de geração ou esclarecimento.
type Input struct {
	Subject     string
	Grade       string
	Theme       string
	Duration    int
	Methodology string
	Answers     []string
}

// Output é o plano gerado.
type Output struct {
	Title       string
	Objectives  []string
	Skills      []lessonplan.Skill
	Syllabus    string
	Methodology string
	Stages      []lessonplan.Stage
	Resources   []string
	Assessment  []string
	Activities  []lessonplan.Activity
	Homework    string
}

// Engine gera, esclarece e transforma planos.
type Engine interface {
	Clarify(ctx context.Context, in Input) ([]string, error)
	Generate(ctx context.Context, in Input) (Output, error)
	Transform(ctx context.Context, plan lessonplan.Plan, action string) (lessonplan.Content, error)
}

// Fake gera conteúdo estável sem rede.
type Fake struct{}

// Clarify devolve perguntas de esclarecimento.
func (Fake) Clarify(_ context.Context, in Input) ([]string, error) {
	theme := strings.TrimSpace(in.Theme)
	if theme == "" {
		theme = "o tema da aula"
	}
	return []string{
		"O que a turma já sabe sobre " + theme + "?",
		"Qual evidência mostra que a turma aprendeu?",
	}, nil
}

// Generate monta um plano completo a partir do tema.
func (Fake) Generate(_ context.Context, in Input) (Output, error) {
	theme := strings.TrimSpace(in.Theme)
	if theme == "" {
		theme = "Tema da aula"
	}
	subject := strings.TrimSpace(in.Subject)
	grade := strings.TrimSpace(in.Grade)
	duration := in.Duration
	if duration <= 0 {
		duration = 50
	}
	return Output{
		Title:       theme,
		Objectives:  []string{"Compreender " + theme, "Aplicar " + theme + " em uma situação da turma"},
		Skills:      []lessonplan.Skill{},
		Syllabus:    strings.TrimSpace(subject + " · " + grade + " · " + theme),
		Methodology: first(in.Methodology, "Aula dialogada com prática guiada"),
		Stages: []lessonplan.Stage{
			{Name: "Abertura", DurationMinutes: 10, Description: "Retomar o que a turma já sabe sobre " + theme + "."},
			{Name: "Desenvolvimento", DurationMinutes: duration - 20, Description: "Explorar " + theme + " com exemplo e prática."},
			{Name: "Fechamento", DurationMinutes: 10, Description: "Pedir que a turma explique o que aprendeu."},
		},
		Resources:  []string{"Quadro", "Caderno"},
		Assessment: []string{"Observar a explicação do aluno ao final da aula"},
		Activities: []lessonplan.Activity{{Title: "Prática de " + theme, Description: "Resolver uma situação sobre " + theme + ".", DurationMinutes: 15}},
		Homework:   "Registrar um exemplo de " + theme + " encontrado em casa.",
	}, nil
}

// Transform aplica uma ação simples sobre o conteúdo.
func (Fake) Transform(_ context.Context, plan lessonplan.Plan, action string) (lessonplan.Content, error) {
	content := plan.Content
	note := "Ajuste: " + action
	if content.Notes == "" {
		content.Notes = note
	} else if !strings.Contains(content.Notes, note) {
		content.Notes = content.Notes + "\n" + note
	}
	if action == "simplify" && len(content.Objectives) > 0 {
		content.Objectives[0] = "Entender " + plan.Info.Title
	}
	if action == "complete" {
		if content.Syllabus == "" {
			content.Syllabus = plan.Info.Title
		}
		if len(content.Stages) == 0 {
			content.Stages = []lessonplan.Stage{{Name: "Aula", DurationMinutes: 50, Description: plan.Info.Title}}
		}
	}
	_ = fmt.Sprintf("%s", action)
	return content, nil
}

func first(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
