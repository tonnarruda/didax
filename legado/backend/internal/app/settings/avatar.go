package settings

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// WithAvatars liga o armazenamento da foto de perfil.
func (s *Service) WithAvatars(repo ports.AvatarRepository) *Service {
	s.avatars = repo
	return s
}

func (s *Service) avatarActor(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if s.avatars == nil {
		return lessonplan.Internal("foto de perfil indisponível", nil)
	}
	if !domainsettings.CanSetAvatar(actor) {
		return lessonplan.Forbidden("seu perfil não tem foto")
	}
	return nil
}

// Avatar devolve a foto do próprio usuário; NotFound quando não há.
func (s *Service) Avatar(ctx context.Context, actor lessonplan.Actor) (*domainsettings.Avatar, error) {
	if err := s.avatarActor(actor); err != nil {
		return nil, err
	}
	return s.avatars.GetAvatar(ctx, actor.TenantID, actor.UserID)
}

// SetAvatar troca a foto do próprio usuário.
func (s *Service) SetAvatar(ctx context.Context, actor lessonplan.Actor, data []byte) (*domainsettings.Avatar, error) {
	if err := s.avatarActor(actor); err != nil {
		return nil, err
	}
	got, err := domainsettings.NewAvatar(actor.UserID, actor.TenantID, data, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.avatars.UpsertAvatar(ctx, got); err != nil {
		return nil, err
	}
	return got, nil
}

// RemoveAvatar apaga a foto do próprio usuário.
func (s *Service) RemoveAvatar(ctx context.Context, actor lessonplan.Actor) error {
	if err := s.avatarActor(actor); err != nil {
		return err
	}
	return s.avatars.DeleteAvatar(ctx, actor.TenantID, actor.UserID)
}
