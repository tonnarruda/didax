package literacy

import (
	"context"

	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Partes do Letramento na redação (DIDAX-COM-004): produção textual e
// Redação ENEM usam as mesmas rotas; o que separa é a rubrica. A matriz ENEM
// é a Redação ENEM, qualquer outra rubrica (ou nenhuma) é a Produção textual.

// writingPart é a parte de uma rubrica.
func writingPart(r *lit.Rubric) school.Module {
	if r != nil && r.IsENEM() {
		return school.ModuleRedacaoEnem
	}
	return school.ModuleProducaoTextual
}

// partOfRubric é a parte de um ID de rubrica. Rubrica que não se acha vale
// pela ID da matriz ENEM DIDAX; o resto é produção textual.
func (s *Service) partOfRubric(ctx context.Context, tenantID, rubricID string) school.Module {
	if rubricID == "" {
		return school.ModuleProducaoTextual
	}
	if rubricID == EnemRubricID {
		return school.ModuleRedacaoEnem
	}
	if s.rubrics != nil {
		if r, err := s.activeRubric(ctx, tenantID, rubricID); err == nil {
			return writingPart(r)
		}
	}
	return school.ModuleProducaoTextual
}

// requirePart recusa com 403 module_disabled a redação de uma parte que a
// escola não contratou. Contexto sem escola (testes, tarefas) libera.
func (s *Service) requirePart(ctx context.Context, tenantID, rubricID string) error {
	if part := s.partOfRubric(ctx, tenantID, rubricID); !school.ModuleEnabled(ctx, part) {
		return school.ErrModuleDisabled(part)
	}
	return nil
}
