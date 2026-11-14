package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

const (
	CollUsers           = "users"
	CollRefreshSessions = "refresh_sessions"
	CollAccessDenylist  = "access_denylist"
)

type userDoc struct {
	ID           string    `bson:"_id"`
	Email        string    `bson:"email"`
	PasswordHash string    `bson:"password_hash"`
	Name         string    `bson:"name"`
	Role         string    `bson:"role"`
	TenantID     string    `bson:"tenant_id"`
	ClassIDs     []string  `bson:"class_ids,omitempty"`
	CreatedAt    time.Time `bson:"created_at"`
}

type refreshDoc struct {
	TokenHash string     `bson:"_id"`
	UserID    string     `bson:"user_id"`
	FamilyID  string     `bson:"family_id"`
	ExpiresAt time.Time  `bson:"expires_at"`
	RevokedAt *time.Time `bson:"revoked_at,omitempty"`
	Rotated   bool       `bson:"rotated,omitempty"`
}

type denyDoc struct {
	JTI   string    `bson:"_id"`
	Until time.Time `bson:"until"`
}

func toUserDoc(u *identity.User) userDoc {
	return userDoc{
		ID: u.ID, Email: identity.NormalizeEmail(u.Email), PasswordHash: u.PasswordHash,
		Name: u.Name, Role: string(u.Role), TenantID: u.TenantID, ClassIDs: u.ClassIDs,
		CreatedAt: u.CreatedAt,
	}
}

func (d userDoc) toDomain() *identity.User {
	return &identity.User{
		ID: d.ID, Email: d.Email, PasswordHash: d.PasswordHash, Name: d.Name,
		Role: lessonplan.Role(d.Role), TenantID: d.TenantID, ClassIDs: d.ClassIDs,
		CreatedAt: d.CreatedAt.UTC(),
	}
}

// InsertUser grava um usuário no diretório.
func (r *Repo) InsertUser(ctx context.Context, u *identity.User) error {
	_, err := r.users.InsertOne(ctx, toUserDoc(u))
	if mongo.IsDuplicateKeyError(err) {
		return lessonplan.Conflict("usuário já existe")
	}
	return err
}

// UpdateUser substitui o registro.
func (r *Repo) UpdateUser(ctx context.Context, u *identity.User) error {
	res, err := r.users.ReplaceOne(ctx, bson.M{"_id": u.ID}, toUserDoc(u))
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return lessonplan.NotFound("usuário não encontrado")
	}
	return nil
}

// FindUserByEmail busca pelo e-mail normalizado.
func (r *Repo) FindUserByEmail(ctx context.Context, email string) (*identity.User, error) {
	var d userDoc
	err := r.users.FindOne(ctx, bson.M{"email": identity.NormalizeEmail(email)}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// FindUserByID busca pelo ID.
func (r *Repo) FindUserByID(ctx context.Context, id string) (*identity.User, error) {
	var d userDoc
	err := r.users.FindOne(ctx, bson.M{"_id": id}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("usuário não encontrado")
	}
	if err != nil {
		return nil, err
	}
	return d.toDomain(), nil
}

// CountUsers conta o diretório.
func (r *Repo) CountUsers(ctx context.Context) (int64, error) {
	return r.users.CountDocuments(ctx, bson.M{})
}

// InsertRefresh grava um refresh token (hash).
func (r *Repo) InsertRefresh(ctx context.Context, s ports.RefreshSession) error {
	_, err := r.refresh.InsertOne(ctx, refreshDoc{
		TokenHash: s.TokenHash, UserID: s.UserID, FamilyID: s.FamilyID,
		ExpiresAt: s.ExpiresAt, RevokedAt: s.RevokedAt,
	})
	return err
}

// FindRefresh busca o refresh pelo hash.
func (r *Repo) FindRefresh(ctx context.Context, tokenHash string) (*ports.RefreshSession, error) {
	var d refreshDoc
	err := r.refresh.FindOne(ctx, bson.M{"_id": tokenHash}).Decode(&d)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, lessonplan.NotFound("sessão não encontrada")
	}
	if err != nil {
		return nil, err
	}
	return &ports.RefreshSession{
		TokenHash: d.TokenHash, UserID: d.UserID, FamilyID: d.FamilyID,
		ExpiresAt: d.ExpiresAt.UTC(), RevokedAt: d.RevokedAt, Rotated: d.Rotated,
	}, nil
}

// RevokeRefresh marca um refresh como revogado.
func (r *Repo) RevokeRefresh(ctx context.Context, tokenHash string, at time.Time) error {
	_, err := r.refresh.UpdateOne(ctx, bson.M{"_id": tokenHash}, bson.M{"$set": bson.M{"revoked_at": at, "rotated": true}})
	return err
}

// RevokeRefreshFamily revoga todos os refresh da família.
func (r *Repo) RevokeRefreshFamily(ctx context.Context, familyID string, at time.Time) error {
	_, err := r.refresh.UpdateMany(ctx, bson.M{"family_id": familyID}, bson.M{"$set": bson.M{"revoked_at": at, "rotated": false}})
	return err
}

// RevokeAccess coloca o jti na denylist.
func (r *Repo) RevokeAccess(ctx context.Context, jti string, until time.Time) error {
	_, err := r.accessDeny.UpdateOne(ctx, bson.M{"_id": jti}, bson.M{"$set": bson.M{"until": until}}, options.Update().SetUpsert(true))
	return err
}

// AccessRevoked consulta a denylist.
func (r *Repo) AccessRevoked(ctx context.Context, jti string) (bool, error) {
	err := r.accessDeny.FindOne(ctx, bson.M{"_id": jti}).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
