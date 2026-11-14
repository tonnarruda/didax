package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

// UserDirectory persiste o diretório de usuários da escola.
type UserDirectory interface {
	InsertUser(ctx context.Context, u *identity.User) error
	UpdateUser(ctx context.Context, u *identity.User) error
	FindUserByEmail(ctx context.Context, email string) (*identity.User, error)
	FindUserByID(ctx context.Context, id string) (*identity.User, error)
	CountUsers(ctx context.Context) (int64, error)
}

// RefreshSession é um refresh token persistido (só o hash).
type RefreshSession struct {
	TokenHash string
	UserID    string
	FamilyID  string
	ExpiresAt time.Time
	RevokedAt *time.Time
	// Rotated indica que a revogação veio de uma rotação normal (RevokeRefresh),
	// não de logout ou de roubo detectado (RevokeRefreshFamily). Só um token
	// rotacionado há instantes pode ser reapresentado sem matar a família (M9).
	Rotated bool
}

// SessionStore persiste refresh rotativo e a denylist de access tokens.
type SessionStore interface {
	InsertRefresh(ctx context.Context, s RefreshSession) error
	FindRefresh(ctx context.Context, tokenHash string) (*RefreshSession, error)
	// RevokeRefresh revoga um token por rotação (marca Rotated).
	RevokeRefresh(ctx context.Context, tokenHash string, at time.Time) error
	// RevokeRefreshFamily revoga a família inteira (logout, roubo) e desmarca
	// Rotated: depois disso nenhum token da família tem tolerância.
	RevokeRefreshFamily(ctx context.Context, familyID string, at time.Time) error
	RevokeAccess(ctx context.Context, jti string, until time.Time) error
	AccessRevoked(ctx context.Context, jti string) (bool, error)
}
