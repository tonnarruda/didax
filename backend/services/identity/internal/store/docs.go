package store

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Collections do serviço (SPEC-002 §5). Só estas, com o prefixo id_ (AR-05).
const (
	CollUsers       = "id_users"
	CollMemberships = "id_memberships"
	CollSessions    = "id_sessions"
	CollInvites     = "id_invites"
)

// Datas zeradas não são gravadas (omitempty usa IsZero) e voltam zeradas.

type userDoc struct {
	ID                bson.ObjectID `bson:"_id"`
	Name              string        `bson:"name"`
	Email             string        `bson:"email"`
	Username          string        `bson:"username"`
	PasswordHash      string        `bson:"passwordHash"`
	IsPlatformAdmin   bool          `bson:"isPlatformAdmin"`
	IsActive          bool          `bson:"isActive"`
	FailedLogins      int           `bson:"failedLogins"`
	LockedUntil       time.Time     `bson:"lockedUntil,omitempty"`
	PasswordChangedAt time.Time     `bson:"passwordChangedAt,omitempty"`
	LastLoginAt       time.Time     `bson:"lastLoginAt,omitempty"`
	CreatedAt         time.Time     `bson:"createdAt"`
	UpdatedAt         time.Time     `bson:"updatedAt"`
}

func (d userDoc) toDomain() domain.User {
	return domain.User{
		ID: d.ID.Hex(), Name: d.Name, Email: d.Email, Username: d.Username, PasswordHash: d.PasswordHash,
		IsPlatformAdmin: d.IsPlatformAdmin, IsActive: d.IsActive, FailedLogins: d.FailedLogins,
		LockedUntil: d.LockedUntil, PasswordChangedAt: d.PasswordChangedAt, LastLoginAt: d.LastLoginAt,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

type membershipDoc struct {
	ID          bson.ObjectID `bson:"_id"`
	UserID      bson.ObjectID `bson:"userId"`
	SchoolID    bson.ObjectID `bson:"schoolId"`
	Role        string        `bson:"role"`
	Status      string        `bson:"status"`
	InvitedAt   time.Time     `bson:"invitedAt,omitempty"`
	InvitedBy   string        `bson:"invitedBy,omitempty"`
	ActivatedAt time.Time     `bson:"activatedAt,omitempty"`
	SuspendedAt time.Time     `bson:"suspendedAt,omitempty"`
	UpdatedAt   time.Time     `bson:"updatedAt"`
}

func (d membershipDoc) toDomain() domain.Membership {
	return domain.Membership{
		ID: d.ID.Hex(), UserID: d.UserID.Hex(), SchoolID: d.SchoolID.Hex(), Role: reqctx.Role(d.Role),
		Status: domain.Status(d.Status), InvitedAt: d.InvitedAt, InvitedBy: d.InvitedBy,
		ActivatedAt: d.ActivatedAt, SuspendedAt: d.SuspendedAt, UpdatedAt: d.UpdatedAt,
	}
}

type sessionDoc struct {
	ID         bson.ObjectID `bson:"_id"`
	UserID     bson.ObjectID `bson:"userId"`
	TokenHash  string        `bson:"tokenHash"`
	CreatedAt  time.Time     `bson:"createdAt"`
	ExpiresAt  time.Time     `bson:"expiresAt"`
	RotatedAt  time.Time     `bson:"rotatedAt,omitempty"`
	RevokedAt  time.Time     `bson:"revokedAt,omitempty"`
	ReplacedBy string        `bson:"replacedBy,omitempty"`
	UserAgent  string        `bson:"userAgent,omitempty"`
}

func (d sessionDoc) toDomain() domain.Session {
	return domain.Session{
		ID: d.ID.Hex(), UserID: d.UserID.Hex(), TokenHash: d.TokenHash, CreatedAt: d.CreatedAt,
		ExpiresAt: d.ExpiresAt, RotatedAt: d.RotatedAt, RevokedAt: d.RevokedAt, ReplacedBy: d.ReplacedBy, UserAgent: d.UserAgent,
	}
}

type inviteDoc struct {
	ID           bson.ObjectID `bson:"_id"`
	SchoolID     bson.ObjectID `bson:"schoolId"`
	UserID       bson.ObjectID `bson:"userId"`
	MembershipID bson.ObjectID `bson:"membershipId"`
	Role         string        `bson:"role"`
	TokenHash    string        `bson:"tokenHash"`
	CreatedBy    string        `bson:"createdBy"`
	CreatedAt    time.Time     `bson:"createdAt"`
	ExpiresAt    time.Time     `bson:"expiresAt"`
	UsedAt       time.Time     `bson:"usedAt,omitempty"`
	RevokedAt    time.Time     `bson:"revokedAt,omitempty"`
}

func (d inviteDoc) toDomain() domain.Invite {
	return domain.Invite{
		ID: d.ID.Hex(), SchoolID: d.SchoolID.Hex(), UserID: d.UserID.Hex(), MembershipID: d.MembershipID.Hex(),
		Role: reqctx.Role(d.Role), TokenHash: d.TokenHash, CreatedBy: d.CreatedBy, CreatedAt: d.CreatedAt,
		ExpiresAt: d.ExpiresAt, UsedAt: d.UsedAt, RevokedAt: d.RevokedAt,
	}
}

// oid converte um ID hexadecimal; mal formado é erro de campo (422).
func oid(field, hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return bson.ObjectID{}, errs.NewInvalid(field, errs.ReasonInvalid)
	}
	return id, nil
}

// oidOrNew usa o ID informado ou gera um novo quando vazio.
func oidOrNew(field, hex string) (bson.ObjectID, error) {
	if hex == "" {
		return bson.NewObjectID(), nil
	}
	return oid(field, hex)
}
