package ports

import "context"

// NotificationRepository persiste o estado de leitura das notificações.
type NotificationRepository interface {
	NotificationReadIDs(ctx context.Context, tenantID, ownerID string) (map[string]bool, error)
	MarkNotificationRead(ctx context.Context, tenantID, ownerID, id string) error
}
