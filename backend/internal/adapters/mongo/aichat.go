package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const CollAIChatThreads = "ai_chat_threads"

type aiChatMessageDoc struct {
	Role      string    `bson:"role"`
	Content   string    `bson:"content"`
	CreatedAt time.Time `bson:"created_at"`
}

type aiChatThreadDoc struct {
	ID        string             `bson:"_id"`
	TenantID  string             `bson:"tenant_id"`
	OwnerID   string             `bson:"owner_id"`
	Title     string             `bson:"title"`
	Messages  []aiChatMessageDoc `bson:"messages"`
	UpdatedAt time.Time          `bson:"updated_at"`
}

func toAIChatThreadDoc(thread *aichat.Thread) aiChatThreadDoc {
	msgs := make([]aiChatMessageDoc, 0, len(thread.Messages))
	for _, m := range thread.Messages {
		msgs = append(msgs, aiChatMessageDoc{Role: string(m.Role), Content: m.Content, CreatedAt: m.CreatedAt})
	}
	return aiChatThreadDoc{
		ID: thread.ID, TenantID: thread.TenantID, OwnerID: thread.OwnerID,
		Title: thread.Title, Messages: msgs, UpdatedAt: thread.UpdatedAt,
	}
}

func fromAIChatThreadDoc(d aiChatThreadDoc) *aichat.Thread {
	msgs := make([]aichat.Message, 0, len(d.Messages))
	for _, m := range d.Messages {
		msgs = append(msgs, aichat.Message{Role: aichat.Role(m.Role), Content: m.Content, CreatedAt: m.CreatedAt})
	}
	return &aichat.Thread{
		ID: d.ID, TenantID: d.TenantID, OwnerID: d.OwnerID,
		Title: d.Title, Messages: msgs, UpdatedAt: d.UpdatedAt,
	}
}

// FindAIChatThread busca a conversa atual do usuário.
func (r *Repo) FindAIChatThread(ctx context.Context, tenantID, ownerID string) (*aichat.Thread, error) {
	var d aiChatThreadDoc
	err := r.aiThreads.FindOne(ctx, bson.M{"tenant_id": tenantID, "owner_id": ownerID}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("conversa não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar conversa", err)
	}
	return fromAIChatThreadDoc(d), nil
}

// UpsertAIChatThread grava a conversa atual.
func (r *Repo) UpsertAIChatThread(ctx context.Context, thread *aichat.Thread) error {
	if thread == nil {
		return lessonplan.Invalid("conversa inválida", lessonplan.FieldError{Field: "thread", Reason: "required"})
	}
	_, err := r.aiThreads.ReplaceOne(
		ctx,
		bson.M{"tenant_id": thread.TenantID, "owner_id": thread.OwnerID},
		toAIChatThreadDoc(thread),
		options.Replace().SetUpsert(true),
	)
	if err != nil {
		return lessonplan.Internal("falha ao gravar conversa", err)
	}
	return nil
}
