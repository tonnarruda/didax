package backoffice

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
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

// MigrateLegacyModules regrava no formato de recursos (DIDAX-COM-004) as
// escolas que ainda guardam módulos (gestao, fluencia e os nomes de antes) ou
// a lista vazia do Core, e registra uma linha de auditoria por escola. Roda na subida e é idempotente. A
// leitura já traduz os nomes antigos: isto só deixa o banco igual ao que a
// API mostra.
func MigrateLegacyModules(ctx context.Context, store ports.SchoolModulesLegacy, log ports.AuditLog, clock sys.Clock, ids sys.IDGen) ([]string, error) {
	changes, err := store.MigrateLegacySchoolModules(ctx)
	migrated := make([]string, 0, len(changes))
	for _, c := range changes {
		migrated = append(migrated, c.SchoolID)
	}
	if err != nil || log == nil {
		return migrated, err
	}
	for _, c := range changes {
		detail := fmt.Sprintf("módulos convertidos em recursos: %s → %s", strings.Join(c.Before, ", "), joinModules(c.After))
		if err := log.AppendAudit(ctx, operator.AuditEntry{
			ID: ids.NewID("aud"), At: clock.Now(), OperatorID: MigrationOperator, OperatorEmail: MigrationOperator,
			Action: operator.ActionModulesMigrate, SchoolID: c.SchoolID, Target: c.SchoolID, Detail: detail,
		}); err != nil {
			return migrated, fmt.Errorf("módulos convertidos, mas a auditoria falhou: %w", err)
		}
	}
	return migrated, nil
}

func joinModules(mods []school.Module) string {
	if len(mods) == 0 {
		return "nenhum"
	}
	parts := make([]string, len(mods))
	for i, m := range mods {
		parts[i] = m.Label()
	}
	return strings.Join(parts, ", ")
}

// SchoolModules é a aba Módulos de uma escola (MD-41, MD-42).
type SchoolModules struct {
	SchoolID string
	// Modules é a lista explícita: escola anterior à SPEC-022 mostra todos.
	Modules []school.Module
	Version int
	// Hidden é o que fica oculto ao desligar cada módulo; nada é apagado.
	Hidden ports.ModuleContentCounts
	// TeacherLimit (0 = sem limite) e Teachers ficam na mesma aba (LP-01).
	TeacherLimit int
	Teachers     TeacherSeats
}

// SchoolModules lê os módulos e o conteúdo de cada um.
func (s *Service) SchoolModules(ctx context.Context, schoolID string) (*SchoolModules, error) {
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	out := &SchoolModules{SchoolID: sc.ID, Modules: sc.EnabledModules(), Version: sc.ModulesVersion, TeacherLimit: sc.TeacherLimit}
	if out.Teachers, err = s.teacherSeats(ctx, sc.ID); err != nil {
		return nil, err
	}
	if s.modCounts != nil {
		if out.Hidden, err = s.modCounts.ModuleContentCounts(ctx, sc.ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SetSchoolModules troca a lista inteira de módulos (MD-40). version é a que
// o operador leu: se outra pessoa salvou antes, 409. Módulo desconhecido: 422.
// Audita a lista anterior e a nova (MD-43). Quem chama invalida o cache do
// gate da API.
func (s *Service) SetSchoolModules(ctx context.Context, schoolID string, mods []school.Module, version int) (*SchoolModules, error) {
	if s.modules == nil {
		return nil, lessonplan.Internal("troca de módulos indisponível", nil)
	}
	if err := school.ValidateSelection(mods, "modules"); err != nil {
		return nil, err
	}
	norm, _ := school.NormalizeModules(mods)
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	before := sc.EnabledModules()
	if err := s.modules.SetSchoolModules(ctx, schoolID, norm, version, s.clock.Now()); err != nil {
		return nil, err
	}
	if !sameModules(before, norm) {
		detail := fmt.Sprintf("módulos: %s → %s", joinModules(before), joinModules(norm))
		// Quiz ao vivo desligado: as partidas abertas terminam já (MD-14).
		if s.live != nil && slices.Contains(before, school.ModuleQuizAoVivo) && !slices.Contains(norm, school.ModuleQuizAoVivo) {
			ended, err := s.live.EndSchoolSessions(ctx, schoolID)
			if ended > 0 {
				detail += fmt.Sprintf("; %d partida(s) ao vivo encerrada(s)", ended)
			}
			if err != nil {
				_ = s.record(ctx, operator.ActionModulesSet, schoolID, schoolID, detail)
				return nil, fmt.Errorf("módulos salvos, mas encerrar as partidas ao vivo falhou: %w", err)
			}
		}
		if err := s.record(ctx, operator.ActionModulesSet, schoolID, schoolID, detail); err != nil {
			return nil, err
		}
	}
	return s.SchoolModules(ctx, schoolID)
}

func sameModules(a, b []school.Module) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
