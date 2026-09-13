package mongo

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const CollNotificationReads = "notification_reads"

type notificationReadDoc struct {
	ID       string `bson:"_id"`
	TenantID string `bson:"tenant_id"`
	OwnerID  string `bson:"owner_id"`
	NotifID  string `bson:"notif_id"`
}

// NotificationReadIDs devolve os identificadores já marcados como lidos.
func (r *Repo) NotificationReadIDs(ctx context.Context, tenantID, ownerID string) (map[string]bool, error) {
	cur, err := r.notificationReads.Find(ctx, bson.M{"tenant_id": tenantID, "owner_id": ownerID})
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar notificações lidas", err)
	}
	defer cur.Close(ctx)
	out := map[string]bool{}
	for cur.Next(ctx) {
		var d notificationReadDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao ler notificação lida", err)
		}
		out[d.NotifID] = true
	}
	if err := cur.Err(); err != nil {
		return nil, lessonplan.Internal("falha ao listar notificações lidas", err)
	}
	return out, nil
}

// MarkNotificationRead marca uma notificação como lida.
func (r *Repo) MarkNotificationRead(ctx context.Context, tenantID, ownerID, id string) error {
	tenantID, ownerID, id = strings.TrimSpace(tenantID), strings.TrimSpace(ownerID), strings.TrimSpace(id)
	if tenantID == "" || ownerID == "" || id == "" {
		return lessonplan.Invalid("notificação inválida", lessonplan.FieldError{Field: "id", Reason: "required"})
	}
	doc := notificationReadDoc{
		ID:       tenantID + "/" + ownerID + "/" + id,
		TenantID: tenantID, OwnerID: ownerID, NotifID: id,
	}
	_, err := r.notificationReads.ReplaceOne(ctx, bson.M{"_id": doc.ID}, doc, options.Replace().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao marcar notificação como lida", err)
	}
	return nil
}
