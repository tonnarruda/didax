package ports

import (
	"context"

	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

// SettingsRepository persiste preferências de usuário.
type SettingsRepository interface {
	GetSettings(ctx context.Context, tenantID, userID string) (*domainsettings.Settings, error)
	UpsertSettings(ctx context.Context, settings *domainsettings.Settings) error
}

// DisplayNameDirectory lê o nome de exibição que cada usuário escolheu nas
// configurações. Quem não escolheu (vazio) segue o nome cadastrado no
// backoffice, e quem chama usa o do cadastro.
type DisplayNameDirectory interface {
	DisplayName(ctx context.Context, tenantID, userID string) (string, error)
	DisplayNames(ctx context.Context, tenantID string) (map[string]string, error)
}

// AvatarRepository persiste a foto de perfil, uma por usuário.
type AvatarRepository interface {
	GetAvatar(ctx context.Context, tenantID, userID string) (*domainsettings.Avatar, error)
	UpsertAvatar(ctx context.Context, avatar *domainsettings.Avatar) error
	// DeleteAvatar é idempotente: apagar quem não tem foto não é erro.
	DeleteAvatar(ctx context.Context, tenantID, userID string) error
}
