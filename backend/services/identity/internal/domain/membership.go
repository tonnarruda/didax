package domain

import (
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Status de um vínculo (RF-ID-02).
type Status string

// Status do vínculo.
const (
	StatusInvited   Status = "INVITED"
	StatusActive    Status = "ACTIVE"
	StatusSuspended Status = "SUSPENDED"
)

// Valid diz se s é um status conhecido.
func (s Status) Valid() bool {
	return s == StatusInvited || s == StatusActive || s == StatusSuspended
}

// IsSchoolRole diz se r é um papel de escola. PLATFORM_ADMIN não é: é uma flag
// do usuário (D-13).
func IsSchoolRole(r reqctx.Role) bool {
	return r == reqctx.RoleSchoolAdmin || r == reqctx.RoleCoordinator || r == reqctx.RoleTeacher
}

// Membership é um vínculo de id_memberships.
type Membership struct {
	ID          string
	UserID      string
	SchoolID    string
	Role        reqctx.Role
	Status      Status
	InvitedAt   time.Time
	InvitedBy   string
	ActivatedAt time.Time
	SuspendedAt time.Time
	UpdatedAt   time.Time
}

// Activate ativa um vínculo convidado (aceite do convite, FR-24).
func (m *Membership) Activate(now time.Time) error {
	if m.Status != StatusInvited {
		return errs.NewConflict("o vínculo não está aguardando convite")
	}
	m.Status, m.ActivatedAt, m.UpdatedAt = StatusActive, now, now
	return nil
}

// SetStatus suspende ou reativa (FR-26, FR-32). Vínculo convidado não é
// suspenso nem reativado por aqui: o caminho é revogar o convite.
func (m *Membership) SetStatus(to Status, now time.Time) error {
	switch {
	case !to.Valid() || to == StatusInvited:
		return errs.NewInvalid("status", errs.ReasonNotAllowed)
	case m.Status == StatusInvited:
		return errs.NewConflict("vínculo aguardando convite: revogue o convite")
	case m.Status == to:
		return nil
	}
	m.Status, m.UpdatedAt = to, now
	if to == StatusSuspended {
		m.SuspendedAt = now
	}
	return nil
}

// Actor é quem pede a operação de membros: o platform admin (backoffice) ou um
// membro da escola com seu papel.
type Actor struct {
	UserID          string
	IsPlatformAdmin bool // true só nas rotas /backoffice (BR-28)
	Role            reqctx.Role
}

// CanInvite aplica a D-16: o backoffice convida SCHOOL_ADMIN, COORDINATOR e
// TEACHER (FR-31); SCHOOL_ADMIN e COORDINATOR convidam só TEACHER (FR-21).
// Papel desconhecido → Invalid (422); papel conhecido sem permissão → Forbidden.
func CanInvite(a Actor, role reqctx.Role) error {
	if !IsSchoolRole(role) {
		return errs.NewInvalid("role", errs.ReasonNotAllowed)
	}
	if a.IsPlatformAdmin {
		return nil
	}
	if (a.Role == reqctx.RoleSchoolAdmin || a.Role == reqctx.RoleCoordinator) && role == reqctx.RoleTeacher {
		return nil
	}
	return errs.NewForbidden("sem permissão para convidar este papel")
}

// InviteVisibleTo diz se o convite de um papel aparece para o ator (FR-25): o
// SCHOOL_ADMIN e o backoffice veem todos; o COORDINATOR, só os de TEACHER.
func InviteVisibleTo(a Actor, inviteRole reqctx.Role) bool {
	switch {
	case a.IsPlatformAdmin, a.Role == reqctx.RoleSchoolAdmin:
		return true
	case a.Role == reqctx.RoleCoordinator:
		return inviteRole == reqctx.RoleTeacher
	}
	return false
}

// CanListMembers: SCHOOL_ADMIN, COORDINATOR e backoffice (FR-25, FR-32).
func CanListMembers(a Actor) bool {
	return a.IsPlatformAdmin || a.Role == reqctx.RoleSchoolAdmin || a.Role == reqctx.RoleCoordinator
}

// MemberChange é o pedido do PATCH de membro. Campos nil não mudam.
type MemberChange struct {
	Role   *reqctx.Role
	Status *Status
}

// CanChangeMember aplica o FR-26 e o FR-32. O SCHOOL_ADMIN não altera o próprio
// vínculo nem vínculos SCHOOL_ADMIN, e só troca entre COORDINATOR e TEACHER; o
// backoffice altera qualquer vínculo entre os três papéis.
func CanChangeMember(a Actor, target Membership, ch MemberChange) error {
	if ch.Role == nil && ch.Status == nil {
		return errs.NewInvalid("body", errs.ReasonRequired)
	}
	if ch.Role != nil && !IsSchoolRole(*ch.Role) {
		return errs.NewInvalid("role", errs.ReasonNotAllowed)
	}
	if a.IsPlatformAdmin {
		return nil
	}
	if a.Role != reqctx.RoleSchoolAdmin {
		return errs.NewForbidden("sem permissão para alterar membros")
	}
	if target.UserID == a.UserID {
		return errs.NewForbidden("não é possível alterar o próprio vínculo")
	}
	if target.Role == reqctx.RoleSchoolAdmin {
		return errs.NewForbidden("vínculo de administrador só é alterado pelo backoffice")
	}
	if ch.Role != nil && *ch.Role == reqctx.RoleSchoolAdmin {
		return errs.NewForbidden("só o backoffice dá o papel de administrador")
	}
	return nil
}

// InvitePlan diz o que fazer com o vínculo existente ao convidar (FR-22).
type InvitePlan int

// Planos de convite.
const (
	InviteNewMembership   InvitePlan = iota // sem vínculo: criar INVITED
	InviteReuseMembership                   // INVITED: revogar o convite anterior e emitir outro
)

// PlanInvite decide o convite a partir do vínculo existente (nil = não há).
// ACTIVE ou SUSPENDED → Conflict (409); reativar é pelo FR-26.
func PlanInvite(existing *Membership) (InvitePlan, error) {
	if existing == nil {
		return InviteNewMembership, nil
	}
	switch existing.Status {
	case StatusInvited:
		return InviteReuseMembership, nil
	case StatusActive:
		return 0, errs.NewConflict("a pessoa já é membro ativo desta escola")
	default:
		return 0, errs.NewConflict("a pessoa está suspensa nesta escola: reative o vínculo")
	}
}
