package aichat

import (
	"fmt"
	"regexp"
	"strings"
)

// Checagem de BNCC do chat. O modelo erra a descrição de habilidades citadas
// de memória (troca o texto de uma pela de outra), e a conversa não passa por
// nenhum outro filtro antes de chegar ao professor. Toda resposta do Tuco passa
// por aqui antes de ser salva: o texto oficial do catálogo substitui o que o
// modelo escreveu, e código que não existe é retirado.

// SkillCatalog é o catálogo oficial de habilidades (adapters/bncc).
type SkillCatalog interface {
	// SkillDescription devolve o código oficial e a descrição, se existir.
	SkillDescription(code string) (official, description string, ok bool)
}

// SetCatalog liga a checagem de BNCC nas respostas do chat. Sem catálogo, a
// resposta do modelo passa sem checagem.
func (s *Service) SetCatalog(c SkillCatalog) *Service {
	s.catalog = c
	return s
}

// skillCode reconhece os dois formatos de código de habilidade do catálogo:
// EF05MA03 / EI03ET01 (2 letras, 2 dígitos, 2 letras, 2 dígitos) e EM13MAT101
// (2 letras, 2 dígitos, 3 letras, 3 dígitos). Competências (CG02, CE-MAT-3)
// não estão no catálogo e não casam aqui.
var skillCode = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?:[A-Z]{2}\d{2}|[A-Z]{3}\d{3})\b`)

// skillLine é uma linha que cita uma única habilidade seguida da descrição:
// "- EF05MA03: texto", "1. **EF05MA03** – texto", "EF05MA03 - texto".
var skillLine = regexp.MustCompile(`^(\s*(?:[-*•]|\d+[.)])?\s*)(\*{0,2})([A-Z]{2}\d{2}(?:[A-Z]{2}\d{2}|[A-Z]{3}\d{3}))(\*{0,2})\s*(?:[:–—-])\s*\S.*$`)

// groundSkills devolve a resposta com toda habilidade citada conferida no
// catálogo:
//   - linha "CÓDIGO: descrição" de código válido tem a descrição trocada pela oficial;
//   - linha "CÓDIGO: descrição" de código inexistente é removida;
//   - código válido citado no meio do texto ganha o texto oficial num bloco no fim;
//   - código inexistente citado no meio do texto é marcado como inexistente;
//   - os códigos removidos são informados no fim, para o professor saber.
func groundSkills(text string, cat SkillCatalog) string {
	if cat == nil || !skillCode.MatchString(text) {
		return text
	}
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	described := map[string]bool{} // já mostrado com o texto oficial na própria linha
	var inProse []string           // válidos citados fora de linha de habilidade, na ordem
	inProseSeen := map[string]bool{}
	var removed []string
	removedSeen := map[string]bool{}

	for _, line := range lines {
		if m := skillLine.FindStringSubmatch(line); m != nil {
			official, desc, ok := cat.SkillDescription(m[3])
			if !ok {
				if !removedSeen[m[3]] {
					removedSeen[m[3]] = true
					removed = append(removed, m[3])
				}
				continue
			}
			described[official] = true
			out = append(out, fmt.Sprintf("%s%s%s%s: %s", m[1], m[2], official, m[4], desc))
			continue
		}
		line = skillCode.ReplaceAllStringFunc(line, func(code string) string {
			official, _, ok := cat.SkillDescription(code)
			if !ok {
				return code + " (código inexistente na BNCC)"
			}
			if !inProseSeen[official] {
				inProseSeen[official] = true
				inProse = append(inProse, official)
			}
			return official
		})
		out = append(out, line)
	}

	parts := []string{strings.TrimSpace(strings.Join(out, "\n"))}
	var official []string
	for _, code := range inProse {
		if described[code] {
			continue
		}
		_, desc, _ := cat.SkillDescription(code)
		official = append(official, fmt.Sprintf("- %s: %s", code, desc))
	}
	if len(official) > 0 {
		parts = append(parts, "Texto oficial da BNCC:\n"+strings.Join(official, "\n"))
	}
	if len(removed) > 0 {
		parts = append(parts, "Retirei "+plural(len(removed), "código que não existe", "códigos que não existem")+
			" na BNCC: "+strings.Join(removed, ", ")+".")
	}
	nonEmpty := parts[:0]
	for _, p := range parts {
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, "\n\n")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf("%d %s", n, many)
}
