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
