package ports

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// UserDirectory persiste o diretório de usuários da escola.
type UserDirectory interface {
	InsertUser(ctx context.Context, u *identity.User) error
	UpdateUser(ctx context.Context, u *identity.User) error
	FindUserByEmail(ctx context.Context, email string) (*identity.User, error)
	FindUserByID(ctx context.Context, id string) (*identity.User, error)
	// FindUserByUsername busca pelo usuário normalizado (SPEC-015 LG-02).
	FindUserByUsername(ctx context.Context, username string) (*identity.User, error)
	// ListUsersByTenant devolve todos os usuários de uma escola.
	ListUsersByTenant(ctx context.Context, tenantID string) ([]*identity.User, error)
	CountUsers(ctx context.Context) (int64, error)
	// TouchLastLogin grava o horário do último acesso, sem tocar no resto (BO-15).
	TouchLastLogin(ctx context.Context, userID string, at time.Time) error
	// ActivateWithPassword grava a senha e ativa o usuário numa única escrita,
	// recusando quem está desativado (IV-07). Não toca nos outros campos.
	ActivateWithPassword(ctx context.Context, userID, passwordHash string) error
}

// InviteStore persiste convites de uso único (SPEC-015 §4.4). Só o hash do token.
type InviteStore interface {
	InsertInvite(ctx context.Context, inv identity.Invite) error
	FindInvite(ctx context.Context, tokenHash string) (*identity.Invite, error)
	// ConsumeInvite marca o convite como usado se ainda for utilizável em at.
	// Atômico: devolve NotFound quando outro consumo venceu a corrida (IV-03).
	ConsumeInvite(ctx context.Context, tokenHash string, at time.Time) error
	// RevokeUserInvites revoga os convites ainda não usados do usuário (IV-04).
	RevokeUserInvites(ctx context.Context, userID string, at time.Time) error
	// HasUsableInvite indica se o usuário tem convite utilizável em at (IM-12).
	HasUsableInvite(ctx context.Context, userID string, at time.Time) (bool, error)
}

// SchoolRepository persiste as escolas (SPEC-015 §4.1).
type SchoolRepository interface {
	InsertSchool(ctx context.Context, s *school.School) error
	UpdateSchool(ctx context.Context, s *school.School) error
	FindSchool(ctx context.Context, id string) (*school.School, error)
	// FindSchoolByCNPJ busca pelo CNPJ (só dígitos). CNPJ é único (BO-11).
	FindSchoolByCNPJ(ctx context.Context, cnpj string) (*school.School, error)
	ListSchools(ctx context.Context) ([]*school.School, error)
}

// SchoolModulesBackfill grava os módulos nas escolas anteriores à SPEC-022
// (MD-04). Só toca escola sem lista; devolve os IDs que mudaram, de modo que
// a segunda execução não muda nada.
type SchoolModulesBackfill interface {
	BackfillSchoolModules(ctx context.Context, mods []school.Module) ([]string, error)
}

// SchoolModulesLegacy regrava as escolas que ainda guardam os módulos da
// divisão antiga (engajamento, familia, vida_escolar) com o Gestão. Devolve
// a lista gravada antes e depois de cada escola alterada.
type SchoolModulesLegacy interface {
	MigrateLegacySchoolModules(ctx context.Context) ([]LegacyModulesChange, error)
}

// LegacyModulesChange é uma escola regravada por SchoolModulesLegacy.
type LegacyModulesChange struct {
	SchoolID string
	Before   []string
	After    []school.Module
}

// SchoolModulesWriter troca os módulos só se a versão ainda for fromVersion
// (MD-40). Versão diferente: lessonplan.VersionConflict; escola que não
// existe: NotFound. A versão gravada é fromVersion+1.
type SchoolModulesWriter interface {
	SetSchoolModules(ctx context.Context, schoolID string, mods []school.Module, fromVersion int, at time.Time) error
}

// ModuleContentCounts é o que fica oculto ao desligar cada módulo (MD-42).
// Nada é apagado: religar o módulo devolve tudo.
type ModuleContentCounts struct {
	Materials          int // engajamento
	Quizzes            int // engajamento, fora da lixeira
	OpenLiveSessions   int // engajamento, partidas ainda não encerradas
	GuardianLinks      int // família, vínculos ativos
	LiteracyActivities int // Letramento (atividades de produção textual)
}

// ModuleContentCounter conta o conteúdo de módulo de uma escola.
type ModuleContentCounter interface {
	ModuleContentCounts(ctx context.Context, tenantID string) (ModuleContentCounts, error)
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
	// RevokeUserRefresh revoga todos os refresh do usuário (troca/redefinição de senha).
	RevokeUserRefresh(ctx context.Context, userID string, at time.Time) error
	RevokeAccess(ctx context.Context, jti string, until time.Time) error
	AccessRevoked(ctx context.Context, jti string) (bool, error)
	// RevokeUserAccess invalida todo access token do usuário emitido antes de
	// cutoff (troca de senha, desativação). A marca expira em until.
	RevokeUserAccess(ctx context.Context, userID string, cutoff, until time.Time) error
	// AccessRevokedFor consulta jti e corte do usuário numa só leitura.
	AccessRevokedFor(ctx context.Context, jti, userID string, issuedAt time.Time) (bool, error)
}

// UserSearchFilter filtra a busca de usuários de todas as escolas, usada pelo
// backoffice (DIDAX-BACKOFFICE-001 §3.3). Query casa nome, e-mail ou usuário.
type UserSearchFilter struct {
	Query    string
	TenantID string
	Role     string
	Status   string
	Offset   int
	Limit    int
}

// UserSearcher busca usuários de todas as escolas, paginado. Opcional: o
// diretório que não implementa deixa a busca global indisponível.
type UserSearcher interface {
	SearchUsers(ctx context.Context, f UserSearchFilter) ([]*identity.User, int64, error)
}
