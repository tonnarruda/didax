// Package api é a interface pública do identity-service (SPEC-002 §6.7, RF-ID-05).
//
// É o único pacote do serviço que outros serviços podem importar (AR-01, AR-08). Só usa
// a biblioteca padrão (AR-04): os tipos daqui são próprios, nunca os do domínio.
package api

import (
	"context"
	"time"
)

// MaxBatchIDs é o maior lote aceito por GetUsersByIDs.
const MaxBatchIDs = 500

// Papéis de escola aceitos por InviteMember.
const (
	RoleSchoolAdmin = "SCHOOL_ADMIN"
	RoleCoordinator = "COORDINATOR"
	RoleTeacher     = "TEACHER"
)

// Status de vínculo.
const (
	StatusInvited   = "INVITED"
	StatusActive    = "ACTIVE"
	StatusSuspended = "SUSPENDED"
)

// Membership é o vínculo de um usuário com uma escola.
type Membership struct {
	UserID   string
	SchoolID string
	Role     string
	Status   string
}

// User são os dados públicos de um usuário (nunca a senha).
type User struct {
	ID       string
	Name     string
	Email    string
	Username string
	IsActive bool
}

// InviteRequest é o pedido de convite feito pelo backoffice (SPEC-003: cadastro da escola).
type InviteRequest struct {
	SchoolID  string
	Email     string
	Name      string
	Role      string // SCHOOL_ADMIN, COORDINATOR ou TEACHER
	InvitedBy string // platform admin que fez o cadastro
}

// Invite é o convite emitido. Link leva o token de uso único: entregue fora do sistema.
type Invite struct {
	InviteID  string
	Link      string
	ExpiresAt time.Time
	UserID    string
	Username  string
}

// IdentityClient é o que outros serviços podem pedir ao identity.
//
// Erros seguem shared/errs: ID mal formado é errs.Invalid; vínculo inexistente é
// errs.NotFound; e-mail de conta desativada ou pessoa já membro é errs.Conflict.
type IdentityClient interface {
	// VerifyMembership devolve o vínculo, qualquer que seja o status. Sem vínculo → NotFound.
	VerifyMembership(ctx context.Context, userID, schoolID string) (Membership, error)
	// GetUsersByIDs devolve os usuários encontrados. Até MaxBatchIDs IDs distintos.
	GetUsersByIDs(ctx context.Context, userIDs []string) (map[string]User, error)
	// InviteMember convida alguém para a escola com as regras do backoffice (FR-31).
	InviteMember(ctx context.Context, req InviteRequest) (Invite, error)
	// UsedTeacherSeats conta as vagas de professor ocupadas (TEACHER ACTIVE ou
	// INVITED, SPEC-003 FR-51) por escola. Até MaxBatchIDs escolas; escola sem
	// professor vem com zero.
	UsedTeacherSeats(ctx context.Context, schoolIDs []string) (map[string]int, error)
}
