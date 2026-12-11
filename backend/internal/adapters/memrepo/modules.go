package memrepo

import (
	"context"
	"fmt"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SetSchoolModules troca os módulos só se a versão ainda for fromVersion (MD-40).
func (r *Repo) SetSchoolModules(_ context.Context, schoolID string, mods []school.Module, fromVersion int, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.schools[schoolID]
	if !ok {
		return lessonplan.NotFound("escola não encontrada")
	}
	if s.ModulesVersion != fromVersion {
		return &lessonplan.Error{Code: lessonplan.CodeVersionConflict, Message: fmt.Sprintf(
			"os módulos da escola foram alterados por outra pessoa (versão %d, atual %d); recarregue a página", fromVersion, s.ModulesVersion)}
	}
	s.Modules = append([]school.Module{}, mods...)
	s.ModulesVersion = fromVersion + 1
	s.UpdatedAt = at
	return nil
}

// ModuleContentCounts conta o conteúdo de módulo da escola (MD-42).
func (r *Repo) ModuleContentCounts(_ context.Context, tenantID string) (ports.ModuleContentCounts, error) {
	var out ports.ModuleContentCounts
	r.mu.RLock()
	for _, m := range r.materials {
		if m.TenantID == tenantID {
			out.Materials++
		}
	}
	for _, l := range r.guardianLinks {
		if l.TenantID == tenantID && l.Status == guardian.StatusActive {
			out.GuardianLinks++
		}
	}
	r.mu.RUnlock()
	ls := r.lit()
	ls.mu.RLock()
	for _, a := range ls.activities {
		if a.TenantID == tenantID {
			out.LiteracyActivities++
		}
	}
	ls.mu.RUnlock()

	r.quizzes.mu.Lock()
	for _, q := range r.quizzes.quizzes {
		if q.TenantID == tenantID && !q.Trashed() {
			out.Quizzes++
		}
	}
	r.quizzes.mu.Unlock()

	r.live.mu.Lock()
	for _, s := range r.live.sessions {
		if s.TenantID == tenantID && s.Open() {
			out.OpenLiveSessions++
		}
	}
	r.live.mu.Unlock()
	return out, nil
}
