// Package settings orquestra as preferências do usuário.
package settings

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia preferências pessoais.
type Service struct {
	repo    ports.SettingsRepository
	avatars ports.AvatarRepository
	clock   sys.Clock
}

// New monta o serviço de preferências.
func New(repo ports.SettingsRepository, clock sys.Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

// Get devolve as preferências ou cria os valores padrão.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor) (*domainsettings.Settings, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	got, err := s.repo.GetSettings(ctx, actor.TenantID, actor.UserID)
	if err == nil {
		return got, nil
	}
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	got = domainsettings.New(actor.UserID, actor.TenantID, actor.Name, s.clock.Now())
	if err := s.repo.UpsertSettings(ctx, got); err != nil {
		return nil, err
	}
	return got, nil
}

// Update valida e atualiza as preferências.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, in domainsettings.Patch) (*domainsettings.Settings, error) {
	got, err := s.Get(ctx, actor)
	if err != nil {
		return nil, err
	}
	if err := got.Apply(in, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertSettings(ctx, got); err != nil {
		return nil, err
	}
	return got, nil
}
