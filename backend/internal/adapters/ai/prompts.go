package ai

import (
	"embed"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Prompts do adaptador Claude.
//
// A instrução sobre a BNCC é explícita porque BR-03 é validada depois, no
// domínio: se o modelo não trouxer competência e habilidade, a geração é
// rejeitada e o professor não recebe nada. Vale gastar prompt para não gastar
// requisição.

// Os system prompts ficam em prompts/*.md, um arquivo por tarefa, e entram no
// binário via go:embed: editar o texto não exige mexer em Go, mas exige novo
// build/deploy. Cada prompt recebe a regra de isolamento (prompts/isolamento.md)
// no final. Arquivo ausente derruba o processo na inicialização, não na primeira
// chamada à IA.

//go:embed prompts/*.md
var promptFS embed.FS

// userContentIsolationRule impede que texto do professor ou do aluno vire instrução.
var userContentIsolationRule = loadPrompt("isolamento")

var (
	generateSystemPrompt  = systemPrompt("plano-gerar")
	transformSystemPrompt = systemPrompt("plano-revisar")
	chatSystemPrompt      = systemPrompt("chat-tuco")
	questionsSystemPrompt = systemPrompt("questoes")
	scanGradeSystemPrompt = systemPrompt("correcao-scan")
	materialsSystemPrompt = systemPrompt("materiais")
	feedbackSystemPrompt  = systemPrompt("feedback")
)

// loadPrompt lê prompts/<name>.md sem espaços nas pontas.
func loadPrompt(name string) string {
	b, err := promptFS.ReadFile("prompts/" + name + ".md")
	if err != nil {
		panic(fmt.Sprintf("ai: prompt %q não encontrado: %v", name, err))
	}
	text := strings.TrimSpace(string(b))
	if text == "" {
		panic(fmt.Sprintf("ai: prompt %q está vazio", name))
	}
	return text
}

// systemPrompt é o prompt da tarefa seguido da regra de isolamento.
func systemPrompt(name string) string {
	return loadPrompt(name) + "\n\n" + userContentIsolationRule
}

func scanGradeUserPrompt(briefingJSON string) string {
	return "Corrija a prova escaneada.\n" + quoteUser("briefing_da_prova", briefingJSON)
}

func generateUserPrompt(in lessonplan.WizardInput) string {
	var b strings.Builder

	fmt.Fprintf(&b, "- Disciplina: %s\n", in.Subject)
	fmt.Fprintf(&b, "- Ano/série: %s\n", in.Grade)
	fmt.Fprintf(&b, "- Assunto: %s\n", in.Theme)
	if in.KnowledgeObjects != "" {
		fmt.Fprintf(&b, "- Objetos de conhecimento: %s\n", in.KnowledgeObjects)
	}
	if in.LearningObjectives != "" {
		fmt.Fprintf(&b, "- Objetivos de aprendizagem: %s\n", in.LearningObjectives)
	}
	fmt.Fprintf(&b, "- Carga horária: %d minutos\n", in.DurationMinutes)
	fmt.Fprintf(&b, "- Metodologia pedida: %s\n", in.Methodology.Label())
	fmt.Fprintf(&b, "- Idioma do material: %s\n", in.Language.Label())

	if len(in.Skills) > 0 {
		b.WriteString("- Habilidades BNCC preferidas:\n")
		for _, s := range in.Skills {
			if s.Description != "" {
				fmt.Fprintf(&b, "  - %s: %s\n", s.Code, s.Description)
			} else {
				fmt.Fprintf(&b, "  - %s\n", s.Code)
			}
		}
	}

	if names := in.AttachmentNames(); len(names) > 0 {
		fmt.Fprintf(&b, "- Anexos de apoio: %s\n", strings.Join(names, ", "))
	}

	if in.WebSearch {
		b.WriteString("- Busca na web: habilitada — considere contexto atual relevante ao assunto\n")
	} else {
		b.WriteString("- Busca na web: desabilitada\n")
	}

	return "Monte um plano de aula com este contexto:\n\n" + quoteUser("briefing_do_professor", strings.TrimSpace(b.String()))
}

func transformUserPrompt(in lessonplan.TransformInput) string {
	var head strings.Builder
	fmt.Fprintf(&head, "Alteração pedida: %s\n\n", in.Action.Instruction())
	fmt.Fprintf(&head, "Alvo da alteração: %s.\n", in.Section.Label())
	if in.Section != lessonplan.SectionAll {
		head.WriteString("Nenhuma outra parte do plano deve mudar.\n")
	}
	if in.Instruction != "" {
		head.WriteString("\nOrientação adicional do professor:\n")
		head.WriteString(quoteUser("orientacao_do_professor", in.Instruction))
		head.WriteByte('\n')
	}

	var plan strings.Builder
	plan.WriteString("--- Plano atual ---\n")
	fmt.Fprintf(&plan, "Título: %s\n", in.Info.Title)
	if in.Info.Subject != "" {
		fmt.Fprintf(&plan, "Disciplina: %s\n", in.Info.Subject)
	}
	if in.Info.Grade != "" {
		fmt.Fprintf(&plan, "Ano/série: %s\n", in.Info.Grade)
	}
	if in.Info.DurationMinutes > 0 {
		fmt.Fprintf(&plan, "Carga horária: %d minutos\n", in.Info.DurationMinutes)
	}

	c := in.Content
	writeList(&plan, "Objetivos", c.Objectives)
	writeRefs(&plan, "Competências BNCC", c.Competencies)
	writeRefs(&plan, "Habilidades BNCC", c.Skills)
	writeText(&plan, "Conteúdo programático", c.Syllabus)
	writeText(&plan, "Metodologia", c.Methodology)

	if len(c.Stages) > 0 {
		plan.WriteString("\nDesenvolvimento da aula:\n")
		for i, s := range c.Stages {
			fmt.Fprintf(&plan, "%d. %s (%d min): %s\n", i+1, s.Name, s.DurationMinutes, s.Description)
		}
	}

	writeList(&plan, "Recursos", c.Resources)
	writeList(&plan, "Critérios de avaliação", c.Assessment)

	if len(c.Activities) > 0 {
		plan.WriteString("\nAtividades:\n")
		for i, a := range c.Activities {
			fmt.Fprintf(&plan, "%d. %s (%d min): %s\n", i+1, a.Title, a.DurationMinutes, a.Description)
		}
	}

	writeText(&plan, "Tarefa de casa", c.Homework)
	writeText(&plan, "Observações", c.Notes)

	return head.String() + "\n" + quoteUser("plano_atual", strings.TrimSpace(plan.String()))
}

func quoteUser(tag, content string) string {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return content
	}
	open, close := "<"+tag+">", "</"+tag+">"
	safe := strings.NewReplacer(open, "", close, "").Replace(content)
	return open + "\n" + safe + "\n" + close
}

func writeText(b *strings.Builder, label, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	fmt.Fprintf(b, "\n%s: %s\n", label, text)
}

func writeList(b *strings.Builder, label string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "\n%s:\n", label)
	for _, it := range items {
		fmt.Fprintf(b, "- %s\n", it)
	}
}

func writeRefs(b *strings.Builder, label string, refs []lessonplan.BNCCRef) {
	if len(refs) == 0 {
		return
	}
	fmt.Fprintf(b, "\n%s:\n", label)
	for _, r := range refs {
		fmt.Fprintf(b, "- %s: %s\n", r.Code, r.Description)
	}
}
