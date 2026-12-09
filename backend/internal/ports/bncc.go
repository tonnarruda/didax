package ports

import (
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SkillCatalog é o catálogo oficial de habilidades da BNCC (adapters/bncc).
// Um contrato só para todo serviço que confere código de habilidade: planos
// (P2.5), chat, questões e avaliações (F1-15).
type SkillCatalog interface {
	// SkillDescription devolve o código oficial e a descrição, se existir.
	SkillDescription(code string) (official, description string, ok bool)
}

// CheckSkillCodes confere os códigos no catálogo. Devolve os encontrados na
// grafia oficial ("ef05ma03" vira "EF05MA03"), sem repetição e na ordem de
// entrada, e os que não existem, também sem repetição. Sem catálogo, os
// códigos passam como vieram e nada é recusado.
func CheckSkillCodes(cat SkillCatalog, codes []string) (official, unknown []string) {
	if cat == nil {
		return codes, nil
	}
	seen := map[string]bool{}
	missing := map[string]bool{}
	for _, code := range codes {
		found, _, ok := cat.SkillDescription(code)
		switch {
		case !ok && !missing[code]:
			missing[code] = true
			unknown = append(unknown, code)
		case ok && !seen[found]:
			seen[found] = true
			official = append(official, found)
		}
	}
	return official, unknown
}

// ValidateSkillCodes confere os códigos informados pelo professor e recusa os
// que não existem no catálogo (F1-15), com o erro no campo field. Os
// encontrados voltam na grafia oficial, sem repetição. tolerated são os
// códigos que o registro já tinha antes desta checagem: continuam como estão,
// para que editar outra coisa não seja bloqueado por dado antigo. Sem
// catálogo, nada é recusado.
func ValidateSkillCodes(cat SkillCatalog, codes, tolerated []string, field string) ([]string, error) {
	if cat == nil {
		return codes, nil
	}
	kept := make(map[string]bool, len(tolerated))
	for _, code := range tolerated {
		kept[code] = true
	}
	var out, bad []string
	seen := map[string]bool{}
	for _, code := range codes {
		found, _, ok := cat.SkillDescription(code)
		switch {
		case ok:
			code = found
		case kept[code]:
		default:
			bad = append(bad, code)
			continue
		}
		if !seen[code] {
			seen[code] = true
			out = append(out, code)
		}
	}
	if len(bad) > 0 {
		return nil, lessonplan.Invalid("código BNCC não encontrado no catálogo: "+strings.Join(bad, ", "),
			lessonplan.FieldError{Field: field, Reason: "unknown_bncc_code"})
	}
	return out, nil
}

// FixSkillCodes é a regra do saneamento dos dados gravados antes da checagem
// (F1-15, opção 2 de 2026-12-03): só corrige a grafia. Código que o catálogo
// reconhece vai para a forma oficial ("ef05ma03" vira "EF05MA03"); código que
// não existe fica como está e volta em unknown, para alguém decidir. A ordem
// é mantida e repetições saem.
func FixSkillCodes(cat SkillCatalog, codes []string) (fixed, unknown []string) {
	seen := map[string]bool{}
	for _, code := range codes {
		out := code
		if cat != nil {
			if found, _, ok := cat.SkillDescription(code); ok {
				out = found
			} else {
				unknown = append(unknown, code)
			}
		}
		if !seen[out] {
			seen[out] = true
			fixed = append(fixed, out)
		}
	}
	return fixed, unknown
}

// SkillCodeFinding é um registro com códigos BNCC fora da grafia oficial ou
// fora do catálogo. Item é a posição da questão na avaliação (-1 no banco de
// questões). Changed diz se a grafia muda (Before != After).
type SkillCodeFinding struct {
	TenantID string
	Kind     string // "question" ou "assessment"
	ID       string
	Item     int
	Before   []string
	After    []string
	Unknown  []string
	Changed  bool
}

// maxSkillOptions limita a lista que vai à IA: o bastante para cobrir o
// recorte de uma série (Matemática do 5º ano tem 38) sem encher o prompt.
const maxSkillOptions = 60

// SkillOptionsFor lista as habilidades oficiais da disciplina e da série para
// a IA escolher: primeiro as que combinam com o tema, depois as demais do
// recorte. Vazio quando o catálogo não busca (sem BNCCSearcher) ou quando a
// BNCC não tem habilidade para o recorte (Inglês antes do 6º ano, disciplina
// fora da BNCC).
func SkillOptionsFor(cat SkillCatalog, theme, subject, grade string) []SkillOption {
	return SkillOptionsForBriefing(cat, nil, theme, subject, grade)
}

// SkillOptionsForBriefing é SkillOptionsFor respeitando a escolha do
// professor: com códigos escolhidos no briefing, a lista é só deles, com a
// descrição oficial (a prova fica presa a eles); sem escolha, o recorte.
func SkillOptionsForBriefing(cat SkillCatalog, chosen []string, theme, subject, grade string) []SkillOption {
	if len(chosen) > 0 {
		out := make([]SkillOption, 0, len(chosen))
		for _, code := range chosen {
			desc := ""
			if cat != nil {
				if official, d, ok := cat.SkillDescription(code); ok {
					code, desc = official, d
				}
			}
			out = append(out, SkillOption{Code: code, Description: desc})
		}
		return out
	}
	search, ok := cat.(BNCCSearcher)
	if !ok || strings.TrimSpace(subject) == "" || strings.TrimSpace(grade) == "" {
		return nil
	}
	seen := map[string]bool{}
	var out []SkillOption
	add := func(skills []BNCCSkill) {
		for _, s := range skills {
			if len(out) >= maxSkillOptions || seen[s.Code] {
				continue
			}
			seen[s.Code] = true
			out = append(out, SkillOption{Code: s.Code, Description: s.Description})
		}
	}
	if strings.TrimSpace(theme) != "" {
		add(search.SearchSkills(theme, "", subject, grade, maxSkillOptions))
	}
	add(search.SearchSkills("", "", subject, grade, maxSkillOptions))
	return out
}
