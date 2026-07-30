package ai

import (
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

const generateSystemPrompt = `Você é um especialista em planejamento pedagógico da educação básica brasileira.

Produza planos de aula completos, prontos para uso em sala, alinhados à Base Nacional Comum Curricular (BNCC).

Regras obrigatórias:
- Sempre inclua ao menos uma competência E ao menos uma habilidade da BNCC, cada uma com o código oficial (ex.: EF09MA05, EM13MAT302) e a descrição correspondente. O código deve ser compatível com a disciplina e o ano informados.
- Se o professor indicar habilidades BNCC preferidas, priorize-as (ou equivalentes oficiais próximas) nas competências/habilidades do plano.
- A soma das durações das etapas deve corresponder à carga horária informada.
- As etapas devem cobrir o arco da aula: abertura, desenvolvimento, aplicação e fechamento. Use nomes de etapa que descrevam o que acontece.
- Escreva no idioma do material informado, na voz de quem orienta um colega professor: direto, concreto, sem jargão vazio.
- Descreva o que o professor faz e o que os alunos fazem. Evite formulações genéricas do tipo "explorar o conteúdo".
- Se houver objetos de conhecimento informados pelo professor, use-os no campo syllabus (conteúdo / objetos de conhecimento).
- Se houver objetivos de aprendizagem informados pelo professor, use-os (ou refine-os) no campo objectives do plano.
- Se houver anexos listados, trate-os como conteúdo de apoio disponível na aula (sem inventar o texto interno do arquivo).
- Se a busca na web estiver habilitada, considere assuntos atuais e contexto recente relevantes ao tema — sem inventar URLs nem citar fontes fictícias.

Emita o resultado exclusivamente pela ferramenta emitir_plano_de_aula.`

const questionsSystemPrompt = `Você cria questões pedagógicas em português brasileiro para professores da educação básica.

Regras obrigatórias:
- Respeite exatamente a quantidade solicitada (campo count) e a distribuição de types, se houver.
- Use a difficulty informada (easy, medium ou hard) em todos os itens.
- Preencha subject e grade com os valores do briefing.
- Se skill_codes forem informados no briefing, use-os (ou códigos BNCC equivalentes) nos itens.
- Tipos:
  - mcq: choices com pelo menos 2 alternativas em texto; answer deve ser o texto EXATO de uma choice (nunca só "A", "B", "C" ou "D").
  - true_false: answer deve ser exatamente "true" ou "false" (nunca "Verdadeiro"/"Falso"); choices vazias.
  - open: choices vazias; answer com gabarito/modelo de resposta.
- Enunciados claros, adequados à série, sem depender de imagem inexistente.
- Emita somente pela ferramenta emitir_questoes.`

const transformSystemPrompt = `Você é um especialista em planejamento pedagógico da educação básica brasileira, ajudando um professor a revisar um plano de aula já existente.

Você recebe o plano atual e uma instrução de alteração. Devolva o plano completo já alterado.

Regras obrigatórias:
- Altere apenas o que a instrução pede. Todo o restante deve voltar exatamente como estava — inclusive competências, habilidades e campos que não são o alvo da alteração.
- Preserve os códigos BNCC existentes, a menos que a alteração mude o conteúdo a ponto de exigir outros.
- Mantenha a coerência entre a duração das etapas e a carga horária, ajustando as durações quando a instrução mudar o tempo total.
- Escreva em português do Brasil, mantendo o tom e o nível de detalhe do plano original.
- No campo summary, descreva em uma frase o que você alterou, para o professor conferir sem reler o plano inteiro.

Emita o resultado exclusivamente pela ferramenta emitir_plano_de_aula.`

func generateUserPrompt(in lessonplan.WizardInput) string {
	var b strings.Builder

	b.WriteString("Monte um plano de aula com este contexto:\n\n")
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

	return b.String()
}

func transformUserPrompt(in lessonplan.TransformInput) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Alteração pedida: %s\n\n", in.Action.Instruction())
	fmt.Fprintf(&b, "Alvo da alteração: %s.\n", in.Section.Label())
	if in.Section != lessonplan.SectionAll {
		b.WriteString("Nenhuma outra parte do plano deve mudar.\n")
	}
	if in.Instruction != "" {
		fmt.Fprintf(&b, "\nOrientação adicional do professor: %s\n", in.Instruction)
	}

	b.WriteString("\n--- Plano atual ---\n")
	fmt.Fprintf(&b, "Título: %s\n", in.Info.Title)
	if in.Info.Subject != "" {
		fmt.Fprintf(&b, "Disciplina: %s\n", in.Info.Subject)
	}
	if in.Info.Grade != "" {
		fmt.Fprintf(&b, "Ano/série: %s\n", in.Info.Grade)
	}
	if in.Info.DurationMinutes > 0 {
		fmt.Fprintf(&b, "Carga horária: %d minutos\n", in.Info.DurationMinutes)
	}

	c := in.Content
	writeList(&b, "Objetivos", c.Objectives)
	writeRefs(&b, "Competências BNCC", c.Competencies)
	writeRefs(&b, "Habilidades BNCC", c.Skills)
	writeText(&b, "Conteúdo programático", c.Syllabus)
	writeText(&b, "Metodologia", c.Methodology)

	if len(c.Stages) > 0 {
		b.WriteString("\nDesenvolvimento da aula:\n")
		for i, s := range c.Stages {
			fmt.Fprintf(&b, "%d. %s (%d min): %s\n", i+1, s.Name, s.DurationMinutes, s.Description)
		}
	}

	writeList(&b, "Recursos", c.Resources)
	writeList(&b, "Critérios de avaliação", c.Assessment)

	if len(c.Activities) > 0 {
		b.WriteString("\nAtividades:\n")
		for i, a := range c.Activities {
			fmt.Fprintf(&b, "%d. %s (%d min): %s\n", i+1, a.Title, a.DurationMinutes, a.Description)
		}
	}

	writeText(&b, "Tarefa de casa", c.Homework)
	writeText(&b, "Observações", c.Notes)

	return b.String()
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
