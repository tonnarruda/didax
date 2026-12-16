package ai

import (
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Lista oficial de habilidades na geração de plano. Sem ela, o modelo escolhe
// habilidades de memória e erra o assunto (QA HAIKU-PROMPTS R2: plano de
// frações com EF05MA06, que trata de porcentagem). Com ela, o plano escolhe
// dentro do recorte disciplina + ano do catálogo, com as habilidades do
// assunto em destaque. A descrição final continua vindo do catálogo
// (plans.checkBNCC); aqui o que importa é a escolha do código.

const (
	scopeRelatedLimit = 15
	scopeAllLimit     = 150 // maior recorte do catálogo: 109 (Língua Portuguesa, 8º ano)
	scopeShortDesc    = 110 // demais habilidades vão com o texto encurtado
)

// bnccScopeBlock monta o bloco com as habilidades oficiais do recorte do
// wizard. ok = false quando não há catálogo ou o recorte não casa com nada
// (disciplina ou série fora do catálogo): aí o plano segue como antes.
func (c *Claude) bnccScopeBlock(in lessonplan.WizardInput) (anthropic.ContentBlockParamUnion, bool) {
	infantil := in.SchoolStage == lessonplan.SchoolStageInfantil
	if c.bncc == nil || (!infantil && (strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Grade) == "")) {
		return anthropic.ContentBlockParamUnion{}, false
	}
	all := c.bncc.SearchSkills("", string(in.SchoolStage), in.Subject, in.Grade, scopeAllLimit)
	if len(all) == 0 {
		return anthropic.ContentBlockParamUnion{}, false
	}
	var related []string
	seen := map[string]bool{}
	if theme := strings.TrimSpace(in.Theme); theme != "" {
		// Mesma regra das questões (ports.RelatedSkills, A-08): só há
		// "relacionadas" quando a série trata do assunto.
		if rel, covered := ports.RelatedSkills(all, theme); covered {
			for _, s := range rel {
				if len(related) >= scopeRelatedLimit {
					break
				}
				seen[s.Code] = true
				related = append(related, fmt.Sprintf("- %s: %s", s.Code, s.Description))
			}
		}
	}
	var others []string
	for _, s := range all {
		if seen[s.Code] {
			continue
		}
		others = append(others, fmt.Sprintf("- %s: %s", s.Code, shorten(s.Description, scopeShortDesc)))
	}

	var b strings.Builder
	if in.SchoolStage == lessonplan.SchoolStageInfantil {
		// Na Educação Infantil a BNCC não tem disciplina nem ano: são
		// objetivos de aprendizagem e desenvolvimento por campo de experiência.
		fmt.Fprintf(&b, "<habilidades_bncc_do_recorte>\nObjetivos de aprendizagem e desenvolvimento da BNCC para a Educação Infantil (%s), do catálogo do Didax. A BNCC da Educação Infantil se organiza por campos de experiência e grupos etários (EI01 bebês, EI02 crianças bem pequenas, EI03 crianças pequenas), não por disciplina. Prefira o grupo etário da turma e escolha os objetivos do plano somente desta lista; use o campo \"skills\" para eles.\n", in.Grade)
		if g := lessonplan.InfantilAgeGroup(in.Grade); g != "" {
			fmt.Fprintf(&b, "A turma é do grupo EI%s: os objetivos dele vêm primeiro na lista.\n", g)
		}
	} else {
		fmt.Fprintf(&b, "<habilidades_bncc_do_recorte>\nHabilidades oficiais da BNCC para %s, %s, do catálogo do Didax. Escolha as habilidades do plano somente desta lista.\n", in.Subject, in.Grade)
	}
	if len(related) > 0 {
		fmt.Fprintf(&b, "\nRelacionadas ao assunto %q (texto oficial):\n%s\n", strings.TrimSpace(in.Theme), strings.Join(related, "\n"))
	} else if strings.TrimSpace(in.Theme) != "" {
		fmt.Fprintf(&b, "\nNenhuma habilidade do recorte cita o assunto %q diretamente: escolha entre as demais a que tratar do conteúdo da aula.\n", strings.TrimSpace(in.Theme))
	}
	if len(others) > 0 {
		if infantil {
			fmt.Fprintf(&b, "\nDemais objetivos da Educação Infantil (texto encurtado):\n%s\n", strings.Join(others, "\n"))
		} else {
			fmt.Fprintf(&b, "\nDemais habilidades do ano e do componente (texto encurtado):\n%s\n", strings.Join(others, "\n"))
		}
	}
	// Sem esta linha o modelo passou a escrever as competências por extenso
	// ("Competência Geral 2") em vez do código curto (QA HAIKU-PROMPTS R3).
	b.WriteString("\nEsta lista traz só habilidades. Competências gerais e específicas não estão nela e continuam com o código curto de sempre (ex.: CG02, CE-MAT-3).\n")
	b.WriteString("</habilidades_bncc_do_recorte>")
	return anthropic.NewTextBlock(b.String()), true
}

// withBNCCScope põe a lista do recorte logo depois do briefing, antes de
// anexos (PDF do livro, material de referência).
func (c *Claude) withBNCCScope(in lessonplan.WizardInput, blocks []anthropic.ContentBlockParamUnion) []anthropic.ContentBlockParamUnion {
	scope, ok := c.bnccScopeBlock(in)
	if !ok || len(blocks) == 0 {
		return blocks
	}
	out := make([]anthropic.ContentBlockParamUnion, 0, len(blocks)+1)
	out = append(out, blocks[0], scope)
	return append(out, blocks[1:]...)
}

func shorten(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	cut := strings.TrimRight(string(r[:max]), " ,;:")
	if i := strings.LastIndex(cut, " "); i > max/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:") + "…"
}
