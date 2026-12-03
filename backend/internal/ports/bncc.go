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
