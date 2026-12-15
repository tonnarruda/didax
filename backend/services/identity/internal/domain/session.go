package domain

import (
	"time"

	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// --- convite (FR-21..FR-24) --------------------------------------------------------

// Invite é um convite de id_invites. O token em si nunca é guardado, só o hash.
type Invite struct {
	ID           string
	SchoolID     string
	UserID       string
	MembershipID string
	Role         reqctx.Role
	TokenHash    string
	CreatedBy    string
	CreatedAt    time.Time
	ExpiresAt    time.Time
	UsedAt       time.Time
	RevokedAt    time.Time
}

// Usable diz se o convite ainda pode ser aceito: não usado, não revogado e não
// expirado. O instante exato do vencimento já não vale.
func (i Invite) Usable(now time.Time) bool {
	return i.UsedAt.IsZero() && i.RevokedAt.IsZero() && now.Before(i.ExpiresAt)
}

// --- sessão (FR-13..FR-15) ----------------------------------------------------------

// RefreshReuseGrace é a janela em que reusar um refresh já rotacionado é tratado
// como corrida de abas do mesmo navegador, e não como roubo (FR-14).
const RefreshReuseGrace = 10 * time.Second

// Session é uma sessão de id_sessions.
type Session struct {
	ID         string
	UserID     string
	TokenHash  string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	RotatedAt  time.Time
	RevokedAt  time.Time
	ReplacedBy string
	UserAgent  string
}

// RefreshVerdict é o resultado de apresentar um refresh token.
type RefreshVerdict int

// Resultados possíveis.
const (
	RefreshOK          RefreshVerdict = iota // válido: rotacionar
	RefreshInvalid                           // expirado ou revogado: 401
	RefreshRace                              // rotacionado há menos de RefreshReuseGrace: 401 sem revogar nada
	RefreshReuseAttack                       // rotacionado há mais tempo: 401 e revogar todas as sessões do usuário
)

// JudgeRefresh decide o que fazer com a sessão encontrada pelo hash do token.
func JudgeRefresh(s Session, now time.Time) RefreshVerdict {
	switch {
	case !s.RotatedAt.IsZero():
		if now.Sub(s.RotatedAt) < RefreshReuseGrace {
			return RefreshRace
		}
		return RefreshReuseAttack
	case !s.RevokedAt.IsZero(), !now.Before(s.ExpiresAt):
		return RefreshInvalid
	}
	return RefreshOK
}

// --- bloqueio por tentativas (FR-19, FR-20) ------------------------------------------

// Política de bloqueio.
const (
	MaxFailedLogins = 10
	LockDuration    = 15 * time.Minute
)

// LockRemaining diz quanto falta para o bloqueio acabar; 0 se não há bloqueio.
func LockRemaining(lockedUntil, now time.Time) time.Duration {
	if lockedUntil.IsZero() || !now.Before(lockedUntil) {
		return 0
	}
	return lockedUntil.Sub(now)
}

// RegisterFailure aplica uma senha errada: soma a falha e, na 10ª seguida,
// bloqueia por 15 minutos e zera o contador (depois do bloqueio, a pessoa tem de
// novo 10 tentativas).
func RegisterFailure(failed int, now time.Time) (newFailed int, lockedUntil time.Time) {
	failed++
	if failed >= MaxFailedLogins {
		return 0, now.Add(LockDuration)
	}
	return failed, time.Time{}
}
