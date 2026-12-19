package mongo

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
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

// CollNotifications guarda as notificações gravadas (F4-01).
const CollNotifications = "notifications"

type notificationDoc struct {
	ID        string    `bson:"_id"` // escola/pessoa/chave: a chave não se repete
	TenantID  string    `bson:"tenant_id"`
	UserID    string    `bson:"user_id"`
	Key       string    `bson:"key"`
	Kind      string    `bson:"kind"`
	Title     string    `bson:"title"`
	Body      string    `bson:"body"`
	Reason    string    `bson:"reason,omitempty"`
	Link      string    `bson:"link,omitempty"`
	Count     int       `bson:"count,omitempty"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

func notificationID(tenantID, userID, key string) string { return tenantID + "/" + userID + "/" + key }

func toNotificationDoc(n *notification.Notification) notificationDoc {
	return notificationDoc{ID: notificationID(n.TenantID, n.UserID, n.Key), TenantID: n.TenantID, UserID: n.UserID, Key: n.Key,
		Kind: string(n.Kind), Title: n.Title, Body: n.Body, Reason: n.Reason, Link: n.Link, Count: n.Count,
		CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt}
}

func fromNotificationDoc(d notificationDoc) *notification.Notification {
	return &notification.Notification{TenantID: d.TenantID, UserID: d.UserID, Key: d.Key, Kind: notification.Kind(d.Kind),
		Title: d.Title, Body: d.Body, Reason: d.Reason, Link: d.Link, Count: d.Count, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

// AddNotification grava o aviso se a chave ainda não existe para a pessoa.
func (r *Repo) AddNotification(ctx context.Context, n *notification.Notification) (bool, error) {
	if !n.Valid() {
		return false, lessonplan.Invalid("notificação inválida")
	}
	_, err := r.notifications.InsertOne(ctx, toNotificationDoc(n))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	if err != nil {
		return false, lessonplan.Internal("falha ao gravar notificação", err)
	}
	return true, nil
}

// FindNotification lê um aviso pela chave; NotFound se não existe.
func (r *Repo) FindNotification(ctx context.Context, tenantID, userID, key string) (*notification.Notification, error) {
	var d notificationDoc
	err := r.notifications.FindOne(ctx, bson.M{"_id": notificationID(tenantID, userID, key), "tenant_id": tenantID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("notificação não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao ler notificação", err)
	}
	return fromNotificationDoc(d), nil
}

// UpdateNotification regrava o aviso (mesma chave).
func (r *Repo) UpdateNotification(ctx context.Context, n *notification.Notification) error {
	d := toNotificationDoc(n)
	_, err := r.notifications.ReplaceOne(ctx, bson.M{"_id": d.ID, "tenant_id": n.TenantID}, d)
	if err != nil {
		return lessonplan.Internal("falha ao atualizar notificação", err)
	}
	return nil
}

// ListNotifications devolve os avisos da pessoa, do mais novo para o mais antigo.
func (r *Repo) ListNotifications(ctx context.Context, tenantID, userID string, limit int) ([]*notification.Notification, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := r.notifications.Find(ctx, bson.M{"tenant_id": tenantID, "user_id": userID}, opts)
	if err != nil {
		return nil, lessonplan.Internal("falha ao listar notificações", err)
	}
	defer cur.Close(ctx)
	out := []*notification.Notification{}
	for cur.Next(ctx) {
		var d notificationDoc
		if err := cur.Decode(&d); err != nil {
			return nil, lessonplan.Internal("falha ao ler notificação", err)
		}
		out = append(out, fromNotificationDoc(d))
	}
	return out, cur.Err()
}

// ClearNotificationRead tira a marca de lido de um aviso.
func (r *Repo) ClearNotificationRead(ctx context.Context, tenantID, userID, key string) error {
	_, err := r.notificationReads.DeleteOne(ctx, bson.M{"_id": tenantID + "/" + userID + "/" + key, "tenant_id": tenantID})
	if err != nil {
		return lessonplan.Internal("falha ao desmarcar notificação", err)
	}
	return nil
}
