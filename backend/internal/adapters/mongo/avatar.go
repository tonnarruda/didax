package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	domainsettings "github.com/tonnarruda/didax/backend/internal/domain/settings"
)

// CollAvatars é a coleção das fotos de perfil.
const CollAvatars = "avatars"

type avatarDoc struct {
	UserID      string    `bson:"user_id"`
	TenantID    string    `bson:"tenant_id"`
	ContentType string    `bson:"content_type"`
	Data        []byte    `bson:"data"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

// GetAvatar busca a foto de perfil.
func (r *Repo) GetAvatar(ctx context.Context, tenantID, userID string) (*domainsettings.Avatar, error) {
	var doc avatarDoc
	err := r.avatars.FindOne(ctx, bson.M{"tenant_id": tenantID, "user_id": userID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("foto não encontrada")
	}
	if err != nil {
		return nil, lessonplan.Internal("falha ao buscar foto", err)
	}
	return &domainsettings.Avatar{
		UserID: doc.UserID, TenantID: doc.TenantID, ContentType: doc.ContentType,
		Data: doc.Data, UpdatedAt: doc.UpdatedAt,
	}, nil
}

// UpsertAvatar cria ou troca a foto de perfil.
func (r *Repo) UpsertAvatar(ctx context.Context, a *domainsettings.Avatar) error {
	doc := avatarDoc{
		UserID: a.UserID, TenantID: a.TenantID, ContentType: a.ContentType,
		Data: a.Data, UpdatedAt: a.UpdatedAt,
	}
	_, err := r.avatars.ReplaceOne(ctx,
		bson.M{"tenant_id": a.TenantID, "user_id": a.UserID},
		doc, options.Replace().SetUpsert(true))
	if err != nil {
		return lessonplan.Internal("falha ao gravar foto", err)
	}
	return nil
}

// DeleteAvatar remove a foto de perfil, se houver.
func (r *Repo) DeleteAvatar(ctx context.Context, tenantID, userID string) error {
	if _, err := r.avatars.DeleteOne(ctx, bson.M{"tenant_id": tenantID, "user_id": userID}); err != nil {
		return lessonplan.Internal("falha ao remover foto", err)
	}
	return nil
}
