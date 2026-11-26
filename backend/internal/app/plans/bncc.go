package plans

import "github.com/tonnarruda/didax/backend/internal/domain/lessonplan"

// Checagem de BNCC (P2.5): a IA às vezes cita código que não existe. Toda
// saída de IA que vai virar plano passa por aqui antes de ser salva.

// SkillCatalog é o catálogo oficial de habilidades (adapters/bncc).
type SkillCatalog interface {
	// SkillDescription devolve o código oficial e a descrição, se existir.
	SkillDescription(code string) (official, description string, ok bool)
}

// SetCatalog liga a checagem de BNCC. Sem catálogo, nada é filtrado.
func (s *Service) SetCatalog(c SkillCatalog) { s.catalog = c }

// checkBNCC remove as habilidades que não existem no catálogo e troca a
// descrição pela oficial. Vale para as habilidades do plano, das etapas e
// das unidades do plano anual. Competências gerais e específicas não estão
// no catálogo e passam sem checagem. Devolve os códigos removidos, sem
// repetição, na ordem em que apareceram.
func (s *Service) checkBNCC(c *lessonplan.Content) []string {
	if s.catalog == nil || c == nil {
		return nil
	}
	var removed []string
	seen := map[string]bool{}
	drop := func(code string) {
		if !seen[code] {
			seen[code] = true
			removed = append(removed, code)
		}
	}
	filter := func(in []lessonplan.BNCCRef) []lessonplan.BNCCRef {
		if in == nil {
			return nil
		}
		out := make([]lessonplan.BNCCRef, 0, len(in))
		for _, r := range in {
			code, desc, ok := s.catalog.SkillDescription(r.Code)
			if !ok {
				drop(r.Code)
				continue
			}
			out = append(out, lessonplan.BNCCRef{Code: code, Description: desc})
		}
		return out
	}
	c.Skills = filter(c.Skills)
	for i := range c.Stages {
		codes := c.Stages[i].Skills[:0:0]
		for _, code := range c.Stages[i].Skills {
			if official, _, ok := s.catalog.SkillDescription(code); ok {
				codes = append(codes, official)
			} else {
				drop(code)
			}
		}
		if c.Stages[i].Skills != nil {
			c.Stages[i].Skills = codes
		}
	}
	if c.Annual != nil {
		for pi := range c.Annual.Periods {
			for ui := range c.Annual.Periods[pi].Units {
				u := &c.Annual.Periods[pi].Units[ui]
				u.Skills = filter(u.Skills)
			}
		}
	}
	return removed
}
