package memrepo

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
)

func notificationReadKey(tenantID, ownerID, id string) string {
	return tenantID + "/" + ownerID + "/" + id
}

func notificationOwnerPrefix(tenantID, ownerID string) string {
	return tenantID + "/" + ownerID + "/"
}

// NotificationReadIDs devolve os identificadores já marcados como lidos.
func (r *Repo) NotificationReadIDs(_ context.Context, tenantID, ownerID string) (map[string]bool, error) {
	prefix := notificationOwnerPrefix(tenantID, ownerID)
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := map[string]bool{}
	for k := range r.notificationReads {
		if strings.HasPrefix(k, prefix) {
			out[strings.TrimPrefix(k, prefix)] = true
		}
	}
	return out, nil
}

// MarkNotificationRead marca uma notificação como lida.
func (r *Repo) MarkNotificationRead(_ context.Context, tenantID, ownerID, id string) error {
	tenantID, ownerID, id = strings.TrimSpace(tenantID), strings.TrimSpace(ownerID), strings.TrimSpace(id)
	if tenantID == "" || ownerID == "" || id == "" {
		return lessonplan.Invalid("notificação inválida", lessonplan.FieldError{Field: "id", Reason: "required"})
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.notificationReads[notificationReadKey(tenantID, ownerID, id)] = true
	return nil
}

// AddNotification grava o aviso se a chave ainda não existe para a pessoa (F4-01).
func (r *Repo) AddNotification(_ context.Context, n *notification.Notification) (bool, error) {
	if !n.Valid() {
		return false, lessonplan.Invalid("notificação inválida")
	}
	k := notificationReadKey(n.TenantID, n.UserID, n.Key)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notifications[k]; ok {
		return false, nil
	}
	cp := *n
	r.notifications[k] = &cp
	return true, nil
}

// FindNotification lê um aviso pela chave.
func (r *Repo) FindNotification(_ context.Context, tenantID, userID, key string) (*notification.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.notifications[notificationReadKey(tenantID, userID, key)]
	if !ok {
		return nil, lessonplan.NotFound("notificação não encontrada")
	}
	cp := *n
	return &cp, nil
}

// UpdateNotification regrava o aviso.
func (r *Repo) UpdateNotification(_ context.Context, n *notification.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *n
	r.notifications[notificationReadKey(n.TenantID, n.UserID, n.Key)] = &cp
	return nil
}

// ListNotifications devolve os avisos da pessoa, do mais novo para o mais antigo.
func (r *Repo) ListNotifications(_ context.Context, tenantID, userID string, limit int) ([]*notification.Notification, error) {
	prefix := notificationOwnerPrefix(tenantID, userID)
	r.mu.RLock()
	out := []*notification.Notification{}
	for k, n := range r.notifications {
		if strings.HasPrefix(k, prefix) {
			cp := *n
			out = append(out, &cp)
		}
	}
	r.mu.RUnlock()
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ClearNotificationRead tira a marca de lido.
func (r *Repo) ClearNotificationRead(_ context.Context, tenantID, userID, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.notificationReads, notificationReadKey(tenantID, userID, key))
	return nil
}
