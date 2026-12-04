package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
)

// SkillFactFilter recorta os fatos de desempenho por habilidade (F2-01).
// Cada lista vazia não filtra; as preenchidas se combinam com E.
type SkillFactFilter struct {
	AssessmentIDs []string
	ClassIDs      []string
	StudentIDs    []string
	SkillCodes    []string
}

// SkillFactReader lê os fatos de desempenho por habilidade. Os fatos não são
// gravados: saem sempre das correções (correction.SkillFacts), então não há
// cópia para manter em sincronia nem para reconstruir.
//
// As correções de uma avaliação apagada continuam no banco, e os fatos delas
// também aparecem: quem lê filtra pelas avaliações existentes.
type SkillFactReader interface {
	ListSkillFacts(ctx context.Context, tenantID string, filter SkillFactFilter) ([]correction.SkillFact, error)
}
