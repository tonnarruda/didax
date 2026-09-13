package memrepo

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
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
