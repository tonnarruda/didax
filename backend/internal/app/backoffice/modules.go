package backoffice

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// MigrationOperator identifica, na auditoria, o que a API fez sozinha na subida.
const MigrationOperator = "sistema"

// MigrateSchoolModules liga todos os módulos nas escolas gravadas antes da
// SPEC-022 (MD-04) e registra uma linha de auditoria por escola, para a
// migração aparecer no histórico de cada uma. Roda na subida da API e é
// idempotente: escola que já tem a lista, mesmo vazia, não muda. Devolve os
// IDs migrados.
func MigrateSchoolModules(ctx context.Context, store ports.SchoolModulesBackfill, log ports.AuditLog, clock sys.Clock, ids sys.IDGen) ([]string, error) {
	mods := school.AllModules()
	migrated, err := store.BackfillSchoolModules(ctx, mods)
	if err != nil {
		return migrated, err
	}
	if log == nil {
		return migrated, nil
	}
	detail := "módulos ligados na migração: " + joinModules(mods)
	for _, id := range migrated {
		if err := log.AppendAudit(ctx, operator.AuditEntry{
			ID: ids.NewID("aud"), At: clock.Now(), OperatorID: MigrationOperator, OperatorEmail: MigrationOperator,
			Action: operator.ActionModulesMigrate, SchoolID: id, Target: id, Detail: detail,
		}); err != nil {
			return migrated, fmt.Errorf("módulos migrados, mas a auditoria falhou: %w", err)
		}
	}
	return migrated, nil
}

func joinModules(mods []school.Module) string {
	if len(mods) == 0 {
		return "nenhum (Essencial)"
	}
	parts := make([]string, len(mods))
	for i, m := range mods {
		parts[i] = string(m)
	}
	return strings.Join(parts, ", ")
}
