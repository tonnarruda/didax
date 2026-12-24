// Package settings orquestra as preferências do usuário.
package settings

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia preferências pessoais.
type Service struct {
	repo    ports.SettingsRepository
	avatars ports.AvatarRepository
	users   ports.UserDirectory
	clock   sys.Clock
}

// WithUsers liga o cadastro, de onde vem o nome de exibição padrão.
func (s *Service) WithUsers(users ports.UserDirectory) *Service {
	s.users = users
	return s
}

// registeredName é o nome cadastrado no backoffice. Sem o cadastro ligado
// (testes), vale o nome da sessão.
func (s *Service) registeredName(ctx context.Context, actor lessonplan.Actor) (string, error) {
	if s.users == nil || actor.RoleView() {
		return actor.Name, nil
	}
	u, err := s.users.FindUserByID(ctx, actor.UserID)
	if err != nil {
		return "", err
	}
	return u.Name, nil
}

// shown devolve uma cópia com o nome efetivo: o escolhido ou o do cadastro.
func shown(got *domainsettings.Settings, registered string) *domainsettings.Settings {
	out := *got
	if out.DisplayName == "" {
		out.DisplayName = registered
	}
	return &out
}

// New monta o serviço de preferências.
func New(repo ports.SettingsRepository, clock sys.Clock) *Service {
	return &Service{repo: repo, clock: clock}
}

// Get devolve as preferências, com o nome cadastrado no backoffice quando o
// usuário não escolheu outro.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor) (*domainsettings.Settings, error) {
	got, err := s.stored(ctx, actor)
	if err != nil {
		return nil, err
	}
	registered, err := s.registeredName(ctx, actor)
	if err != nil {
		return nil, err
	}
	return shown(got, registered), nil
}

// stored devolve as preferências gravadas ou cria os valores padrão.
func (s *Service) stored(ctx context.Context, actor lessonplan.Actor) (*domainsettings.Settings, error) {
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
	got = domainsettings.New(actor.UserID, actor.TenantID, "", s.clock.Now())
	if err := s.repo.UpsertSettings(ctx, got); err != nil {
		return nil, err
	}
	return got, nil
}

// Update valida e atualiza as preferências. O nome de exibição nunca fica em
// branco; igual ao cadastrado, volta a seguir o backoffice.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, in domainsettings.Patch) (*domainsettings.Settings, error) {
	got, err := s.stored(ctx, actor)
	if err != nil {
		return nil, err
	}
	registered, err := s.registeredName(ctx, actor)
	if err != nil {
		return nil, err
	}
	if err := got.Apply(in, s.clock.Now()); err != nil {
		return nil, err
	}
	if got.DisplayName == strings.TrimSpace(registered) {
		got.DisplayName = ""
	}
	if err := s.repo.UpsertSettings(ctx, got); err != nil {
		return nil, err
	}
	return shown(got, registered), nil
}
