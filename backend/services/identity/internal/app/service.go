// Package app contém os casos de uso do identity-service (SPEC-002 §6): sessão
// (login, refresh, logout, me, escola, senha) e convites e membros.
package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/store"
	"github.com/tonnarruda/didax/backend/services/identity/internal/token"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Repository é o que os casos de uso precisam do store.
type Repository interface {
	CreateUser(ctx context.Context, u domain.User) (domain.User, error)
	UserByID(ctx context.Context, id string) (domain.User, error)
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByUsername(ctx context.Context, username string) (domain.User, error)
	UsernameTaken(ctx context.Context, username string) (bool, error)
	UsersByIDs(ctx context.Context, ids []string) (map[string]domain.User, error)
	RecordLoginFailure(ctx context.Context, userID string, now time.Time) (domain.User, error)
	RecordLoginSuccess(ctx context.Context, userID string, now time.Time) error
	SetPassword(ctx context.Context, userID, hash string, now time.Time) error
	SetPasswordIfEmpty(ctx context.Context, userID, hash, name string, now time.Time) error
	SetPlatformAdmin(ctx context.Context, userID string, on bool, now time.Time) error

	InsertMembership(ctx context.Context, m domain.Membership) (domain.Membership, error)
	SaveMembership(ctx context.Context, m domain.Membership, expected domain.Status) error
	Membership(ctx context.Context, userID, schoolID string) (domain.Membership, error)
	MembershipByID(ctx context.Context, id string) (domain.Membership, error)
	ActiveRole(ctx context.Context, userID, schoolID string) (reqctx.Role, error)
	ActiveMembershipsOf(ctx context.Context, userID string) ([]domain.Membership, error)
	MembershipsOfSchool(ctx context.Context, schoolID string, f store.MemberFilter) ([]domain.Membership, error)

	InsertSession(ctx context.Context, s domain.Session) (domain.Session, error)
	SessionByHash(ctx context.Context, hash string) (domain.Session, error)
	RotateSession(ctx context.Context, oldID string, next domain.Session, now time.Time) (domain.Session, error)
	RevokeSession(ctx context.Context, id string, now time.Time) error
	RevokeUserSessions(ctx context.Context, userID, exceptID string, now time.Time) (int, error)

	InsertInvite(ctx context.Context, i domain.Invite) (domain.Invite, error)
	InviteByHash(ctx context.Context, hash string) (domain.Invite, error)
	InviteByID(ctx context.Context, id string) (domain.Invite, error)
	MarkInviteUsed(ctx context.Context, id string, now time.Time) error
	RevokeInvite(ctx context.Context, id string, now time.Time) error
	RevokePendingInvitesOf(ctx context.Context, membershipID string, now time.Time) (int, error)
	PendingInvitesOfSchool(ctx context.Context, schoolID string, now time.Time) ([]domain.Invite, error)

	CountTeacherSeats(ctx context.Context, schoolIDs []string, now time.Time) (map[string]int, error)
	HasPendingInvite(ctx context.Context, membershipID string, now time.Time) (bool, error)
}

// Config são os parâmetros dos casos de uso (SPEC-002 §4.3).
type Config struct {
	RefreshTTL time.Duration
	InviteTTL  time.Duration
	AppBaseURL string // base dos links de convite, sem barra no fim
}

// Service reúne os casos de uso.
type Service struct {
	repo   Repository
	tokens *token.Issuer
	hasher *token.Hasher
	clock  sys.Clock
	cfg    Config

	seats   SeatPolicy      // nil: sem conferência de vagas (AR-09)
	schools SchoolDirectory // nil: sem conferência de escola existente (AR-09)
}

// New cria o serviço.
func New(repo Repository, tokens *token.Issuer, hasher *token.Hasher, clock sys.Clock, cfg Config) *Service {
	return &Service{repo: repo, tokens: tokens, hasher: hasher, clock: clock, cfg: cfg}
}

// logger devolve o logger padrão do momento (os testes trocam o padrão).
func (s *Service) logger() *slog.Logger { return slog.Default() }
