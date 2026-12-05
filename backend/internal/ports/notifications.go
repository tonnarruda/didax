package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/notification"
)

// NotificationRepository persiste o estado de leitura das notificações.
type NotificationRepository interface {
	NotificationReadIDs(ctx context.Context, tenantID, ownerID string) (map[string]bool, error)
	MarkNotificationRead(ctx context.Context, tenantID, ownerID, id string) error
}

// NotificationStore grava as notificações (F4-01). A chave (escola, pessoa,
// Key) é única: AddNotification de um aviso que já existe não faz nada.
type NotificationStore interface {
	// AddNotification grava o aviso se ainda não existe; devolve se gravou.
	AddNotification(ctx context.Context, n *notification.Notification) (bool, error)
	FindNotification(ctx context.Context, tenantID, userID, key string) (*notification.Notification, error)
	UpdateNotification(ctx context.Context, n *notification.Notification) error
	// ListNotifications devolve os avisos da pessoa, do mais novo para o
	// mais antigo, até limit.
	ListNotifications(ctx context.Context, tenantID, userID string, limit int) ([]*notification.Notification, error)
	// ClearNotificationRead tira a marca de lido (o aviso cresceu).
	ClearNotificationRead(ctx context.Context, tenantID, userID, key string) error
}
