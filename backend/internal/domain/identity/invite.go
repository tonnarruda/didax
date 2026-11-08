package identity

import "time"

// InviteTTLDefault é a validade padrão de um convite (IV-02).
const InviteTTLDefault = 14 * 24 * time.Hour

// Invite é um convite de uso único para definir a senha (IV-01..IV-05).
// Só o hash do token é guardado.
type Invite struct {
	TokenHash string
	UserID    string
	TenantID  string
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
}

// Usable indica se o convite ainda pode ser usado em now.
func (i Invite) Usable(now time.Time) bool {
	return i.UsedAt == nil && i.RevokedAt == nil && i.ExpiresAt.After(now)
}
