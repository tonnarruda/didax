package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"context"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AccessTTLDefault é a validade do access token (15 min).
const AccessTTLDefault = 15 * time.Minute

// RefreshTTLDefault é a validade do refresh token (7 dias).
const RefreshTTLDefault = 7 * 24 * time.Hour

// Credentials são o login (e-mail ou usuário) e a senha (SPEC-015 LG-01).
// Email continua aceito por compatibilidade; Login tem precedência.
type Credentials struct {
	Login    string
	Email    string
	Password string
}

func (c Credentials) identifier() string {
	if v := strings.TrimSpace(c.Login); v != "" {
		return v
	}
	return strings.TrimSpace(c.Email)
}

// Session é o par access + refresh emitido pelo IdP.
type Session struct {
	AccessToken  string
	RefreshToken string
	AccessJTI    string
	ExpiresIn    int64
	// User traz o nome cadastrado no backoffice (perfil, perto do "Sair").
	User domainid.User
	// DisplayName é o nome que o usuário escolheu nas configurações, ou o
	// cadastrado se não escolheu. Vai no token: saudação e autoria usam este.
	DisplayName string
}

// unauthorizedError é credencial inválida sem detalhe (não vaza se o e-mail existe).
type unauthorizedError struct{}

func (*unauthorizedError) Error() string { return "credencial inválida" }

// IsUnauthorized indica falha de autenticação (login/refresh/logout).
func IsUnauthorized(err error) bool {
	var u *unauthorizedError
	return errors.As(err, &u)
}

func errUnauthorized() error { return &unauthorizedError{} }

// Motivos de acesso negado com a senha certa (US-04, SC-03).
const (
	ReasonAccountDisabled = "account_disabled"
	ReasonSchoolSuspended = "school_suspended"
	// ReasonGuardianPortalOff: responsável de escola sem o módulo Família
	// (SPEC-022 MD-15).
	ReasonGuardianPortalOff = "guardian_portal_unavailable"
)

// accessDeniedError é o login com senha correta, mas conta ou escola
// desativada. Só aparece depois de a senha conferir: quem a recebe já provou
// ser o dono da conta, então o motivo não revela contas a terceiros.
type accessDeniedError struct{ reason string }

func (e *accessDeniedError) Error() string { return "acesso negado: " + e.reason }

// ErrSchoolSuspended é o acesso negado porque a escola está suspensa. A API
// devolve em toda requisição, não só no login (SPEC-022 MD-16).
func ErrSchoolSuspended() error { return &accessDeniedError{reason: ReasonSchoolSuspended} }

// AccessDeniedReason devolve o motivo do acesso negado, se for esse o erro.
func AccessDeniedReason(err error) (string, bool) {
	var a *accessDeniedError
	if errors.As(err, &a) {
		return a.reason, true
	}
	return "", false
}

// Deps monta o serviço de identidade.
//
// Invites e Schools são opcionais: sem Invites as operações de convite
// falham; sem Schools a suspensão de escola não é verificada.
type Deps struct {
	Users      ports.UserDirectory
	Sessions   ports.SessionStore
	Invites    ports.InviteStore
	Schools    ports.SchoolRepository
	Signer     *Signer
	Hasher     *Hasher
	Clock      sys.Clock
	IDs        sys.IDGen
	RefreshTTL time.Duration
}

// RefreshReuseGrace é a janela em que um refresh recém-rotacionado ainda pode
// ser reapresentado (várias abas renovando juntas). Curta de propósito: fora
// dela, reapresentar um token rotacionado é tratado como roubo.
const RefreshReuseGrace = 10 * time.Second

// Service é o IdP interno: diretório + emissão de sessão + convites.
type Service struct {
	users      ports.UserDirectory
	sessions   ports.SessionStore
	invites    ports.InviteStore
	schools    ports.SchoolRepository
	signer     *Signer
	hasher     *Hasher
	clock      sys.Clock
	ids        sys.IDGen
	refreshTTL time.Duration
	onStudent  func(ctx context.Context, u *domainid.User) error
	display    ports.DisplayNameDirectory
}

// WithDisplayNames faz a sessão levar o nome de exibição que o usuário
// escolheu nas configurações, em vez do nome do cadastro. É esse nome que o
// app mostra para ele e grava como autor do que ele faz.
func (s *Service) WithDisplayNames(d ports.DisplayNameDirectory) *Service {
	s.display = d
	return s
}

// shownName é o nome da sessão: o de exibição, se houver, senão o do cadastro.
// Falha ao ler as configurações não impede o login: vale o nome do cadastro.
func (s *Service) shownName(ctx context.Context, u *domainid.User) string {
	if s.display == nil {
		return u.Name
	}
	if n, err := s.display.DisplayName(ctx, u.TenantID, u.ID); err == nil && n != "" {
		return n
	}
	return u.Name
}

// OnStudentSession registra uma ação a cada sessão emitida para aluno (login e
// refresh). main.go usa para vincular matrículas antigas à conta (A1). Falha
// da ação não impede o login: a sessão vale, só a matrícula fica para depois.
func (s *Service) OnStudentSession(fn func(ctx context.Context, u *domainid.User) error) *Service {
	s.onStudent = fn
	return s
}

// New monta o serviço.
func New(d Deps) *Service {
	if d.Hasher == nil {
		d.Hasher = NewHasher(0)
	}
	if d.Clock == nil {
		d.Clock = sys.NewClock()
	}
	if d.IDs == nil {
		d.IDs = sys.NewIDGen()
	}
	if d.RefreshTTL <= 0 {
		d.RefreshTTL = RefreshTTLDefault
	}
	return &Service{
		users: d.Users, sessions: d.Sessions, invites: d.Invites, schools: d.Schools, signer: d.Signer,
		hasher: d.Hasher, clock: d.Clock, ids: d.IDs, refreshTTL: d.RefreshTTL,
	}
}

// Issuer devolve o iss dos tokens emitidos.
func (s *Service) Issuer() string { return s.signer.Issuer() }

// Audience devolve o aud dos tokens emitidos.
func (s *Service) Audience() string { return s.signer.Audience() }

// PublicKey devolve a chave pública Ed25519.
func (s *Service) PublicKey() []byte { return s.signer.PublicKey() }

// Login autentica no diretório e emite access (15 min) + refresh rotativo.
// Aceita e-mail ou usuário (LG-02). Usuário não ativo ou de escola suspensa
// recebe a mesma resposta de credencial inválida (US-04, SC-03).
func (s *Service) Login(ctx context.Context, cred Credentials) (*Session, error) {
	login := cred.identifier()
	if login == "" {
		return nil, lessonplan.Invalid("e-mail ou usuário é obrigatório", lessonplan.FieldError{Field: "login", Reason: "required"})
	}
	if strings.TrimSpace(cred.Password) == "" {
		return nil, lessonplan.Invalid("senha é obrigatória", lessonplan.FieldError{Field: "password", Reason: "required"})
	}

	u, err := s.FindByLogin(ctx, login)
	if err != nil {
		return nil, errUnauthorized()
	}
	if u.PasswordHash == "" || !s.hasher.Match(u.PasswordHash, cred.Password) {
		return nil, errUnauthorized()
	}
	// Daqui em diante a senha confere: o motivo pode ser dito (US-04, SC-03).
	switch {
	case u.Status.Effective() == domainid.StatusDisabled:
		return nil, &accessDeniedError{reason: ReasonAccountDisabled}
	case !u.CanLogin():
		return nil, errUnauthorized()
	case !s.schoolActive(ctx, u.TenantID):
		return nil, &accessDeniedError{reason: ReasonSchoolSuspended}
	case !s.guardianPortalOn(ctx, u):
		return nil, &accessDeniedError{reason: ReasonGuardianPortalOff}
	}
	sess, err := s.issue(ctx, u, s.ids.NewID("fam"))
	if err == nil {
		s.touch(ctx, u.ID)
	}
	return sess, err
}

// touch registra o último acesso (BO-15). Falha aqui não derruba o login:
// é indicador de uso, não controle de acesso.
func (s *Service) touch(ctx context.Context, userID string) {
	_ = s.users.TouchLastLogin(ctx, userID, s.clock.Now())
}

// FindByLogin resolve o login: com "@" busca por e-mail, sem "@" por usuário (LG-02).
func (s *Service) FindByLogin(ctx context.Context, login string) (*domainid.User, error) {
	if domainid.IsEmailLogin(login) {
		return s.users.FindUserByEmail(ctx, login)
	}
	return s.users.FindUserByUsername(ctx, login)
}

// mayAccess aplica US-04 e SC-03. Erro ao ler a escola nega o acesso; escola
// sem cadastro (dados anteriores à SPEC-015) é permitida (SC-04).
func (s *Service) mayAccess(ctx context.Context, u *domainid.User) bool {
	if !u.CanLogin() {
		return false
	}
	return s.schoolActive(ctx, u.TenantID) && s.guardianPortalOn(ctx, u)
}

// guardianPortalOn: o responsável só entra se a escola tem o módulo Família
// (SPEC-022 MD-15). Os outros papéis não dependem dele. Erro ao ler a escola
// segue a regra de schoolActive.
func (s *Service) guardianPortalOn(ctx context.Context, u *domainid.User) bool {
	if u.Role != lessonplan.RoleGuardian || s.schools == nil {
		return true
	}
	sc, err := s.schools.FindSchool(ctx, u.TenantID)
	if err != nil {
		return lessonplan.CodeOf(err) == lessonplan.CodeNotFound
	}
	return sc.HasModule(school.ModuleFamilia)
}

func (s *Service) schoolActive(ctx context.Context, tenantID string) bool {
	if s.schools == nil {
		return true
	}
	sc, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return lessonplan.CodeOf(err) == lessonplan.CodeNotFound
	}
	return sc.Active()
}

// Refresh rotaciona o refresh token. Reuso de um token já rotacionado revoga a família.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*Session, error) {
	hash := hashToken(refreshToken)
	got, err := s.sessions.FindRefresh(ctx, hash)
	if err != nil {
		return nil, errUnauthorized()
	}
	now := s.clock.Now()
	if !got.ExpiresAt.After(now) {
		return nil, errUnauthorized()
	}
	if got.RevokedAt != nil {
		// Corrida benigna: duas abas renovam com o mesmo cookie quase juntas, e
		// a segunda chega com o token que a primeira acabou de rotacionar. Antes
		// isso contava como roubo, revogava a família e derrubava todas as
		// abas (M9). Dentro da tolerância, e só se foi rotação (não logout), a
		// segunda aba recebe uma sessão nova da mesma família — desde que conta
		// e escola continuem liberadas (US-04, SC-03).
		if got.Rotated && now.Sub(*got.RevokedAt) <= RefreshReuseGrace {
			u, err := s.users.FindUserByID(ctx, got.UserID)
			if err != nil || !s.mayAccess(ctx, u) {
				return nil, errUnauthorized()
			}
			return s.issue(ctx, u, got.FamilyID)
		}
		_ = s.sessions.RevokeRefreshFamily(ctx, got.FamilyID, now)
		return nil, errUnauthorized()
	}
	u, err := s.users.FindUserByID(ctx, got.UserID)
	if err != nil {
		return nil, errUnauthorized()
	}
	if !s.mayAccess(ctx, u) {
		_ = s.sessions.RevokeRefreshFamily(ctx, got.FamilyID, now)
		return nil, errUnauthorized()
	}
	if err := s.sessions.RevokeRefresh(ctx, hash, now); err != nil {
		return nil, err
	}
	sess, err := s.issue(ctx, u, got.FamilyID)
	if err == nil {
		s.touch(ctx, u.ID)
	}
	return sess, err
}

// Logout revoga o refresh e, se informado, o jti do access.
func (s *Service) Logout(ctx context.Context, refreshToken, accessJTI string) error {
	now := s.clock.Now()
	if strings.TrimSpace(refreshToken) != "" {
		hash := hashToken(refreshToken)
		got, err := s.sessions.FindRefresh(ctx, hash)
		if err == nil {
			_ = s.sessions.RevokeRefreshFamily(ctx, got.FamilyID, now)
		}
	}
	if jti := strings.TrimSpace(accessJTI); jti != "" {
		until := now.Add(s.signer.AccessTTL())
		if err := s.sessions.RevokeAccess(ctx, jti, until); err != nil {
			return err
		}
	}
	return nil
}

// IsRevoked consulta a denylist de access tokens.
func (s *Service) IsRevoked(ctx context.Context, jti string) (bool, error) {
	return s.sessions.AccessRevoked(ctx, jti)
}

// IsRevokedFor também recusa access emitido antes do corte do usuário
// (troca/redefinição de senha, desativação).
func (s *Service) IsRevokedFor(ctx context.Context, jti, userID string, issuedAt time.Time) (bool, error) {
	return s.sessions.AccessRevokedFor(ctx, jti, userID, issuedAt)
}

// endUserSessions encerra tudo o que o usuário tinha aberto: o refresh deixa
// de renovar e o access já emitido deixa de valer na hora.
func (s *Service) endUserSessions(ctx context.Context, userID string) error {
	if s.sessions == nil {
		return nil
	}
	now := s.clock.Now()
	if err := s.sessions.RevokeUserRefresh(ctx, userID, now); err != nil {
		return err
	}
	// A marca precisa durar o tanto que um access emitido pode viver. A CLI
	// monta o serviço sem signer: aí usa um teto folgado (a marca só expira).
	ttl := 24 * time.Hour
	if s.signer != nil {
		ttl = s.signer.AccessTTL()
	}
	return s.sessions.RevokeUserAccess(ctx, userID, now, now.Add(ttl))
}

// CreateUser grava um usuário ativo no diretório com senha hasheada (US-05).
func (s *Service) CreateUser(ctx context.Context, u domainid.User, password string) error {
	normalizeUser(&u)
	if err := s.ensureUsername(ctx, &u); err != nil {
		return err
	}
	if u.Status == "" {
		u.Status = domainid.StatusActive
	}
	if err := u.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(password) == "" {
		return lessonplan.Invalid("senha é obrigatória", lessonplan.FieldError{Field: "password", Reason: "required"})
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return lessonplan.Internal("falha ao derivar senha", err)
	}
	u.PasswordHash = hash
	if u.CreatedAt.IsZero() {
		u.CreatedAt = s.clock.Now()
	}
	return s.users.InsertUser(ctx, &u)
}

// CreatePendingUser grava um usuário sem senha, aguardando o convite (US-05).
func (s *Service) CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error) {
	normalizeUser(&u)
	u.Status = domainid.StatusPending
	u.PasswordHash = ""
	if strings.TrimSpace(u.ID) == "" {
		prefix := "usr"
		if u.Role == lessonplan.RoleStudent {
			prefix = "stu"
		}
		u.ID = s.ids.NewID(prefix)
	}
	if err := s.ensureUsername(ctx, &u); err != nil {
		return nil, err
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = s.clock.Now()
	}
	if err := s.users.InsertUser(ctx, &u); err != nil {
		return nil, err
	}
	pub := u.Public()
	return &pub, nil
}

// SetUserStatus ativa ou desativa um usuário (US-06). Pendente não vira ativo
// por aqui: só o convite define a senha.
func (s *Service) SetUserStatus(ctx context.Context, userID string, status domainid.Status) (*domainid.User, error) {
	if status != domainid.StatusActive && status != domainid.StatusDisabled {
		return nil, lessonplan.Invalid("status inválido", lessonplan.FieldError{Field: "status", Reason: "invalid"})
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if status == domainid.StatusActive && u.PasswordHash == "" {
		u.Status = domainid.StatusPending
	} else {
		u.Status = status
	}
	if err := s.users.UpdateUser(ctx, u); err != nil {
		return nil, err
	}
	if u.Status == domainid.StatusDisabled {
		// Desativado sai na hora, não quando o token vencer.
		if err := s.endUserSessions(ctx, u.ID); err != nil {
			return nil, err
		}
	}
	if u.Status == domainid.StatusDisabled && s.invites != nil {
		if err := s.invites.RevokeUserInvites(ctx, u.ID, s.clock.Now()); err != nil {
			return nil, err
		}
	}
	pub := u.Public()
	return &pub, nil
}

func normalizeUser(u *domainid.User) {
	u.Email = domainid.NormalizeEmail(u.Email)
	u.Username = domainid.NormalizeUsername(u.Username)
}

// ensureUsername preenche o usuário obrigatório "nome.sobrenome" de quem chega
// sem um, escolhendo o primeiro livre no diretório.
func (s *Service) ensureUsername(ctx context.Context, u *domainid.User) error {
	if u.Username != "" {
		return nil
	}
	name, err := domainid.PickUsername(u.Name, s.usernameTaken(ctx))
	if err != nil {
		return err
	}
	u.Username = name
	return nil
}

func (s *Service) usernameTaken(ctx context.Context) func(string) (bool, error) {
	return func(c string) (bool, error) {
		_, err := s.users.FindUserByUsername(ctx, c)
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return false, nil
		}
		return err == nil, err
	}
}

// usernameBackfiller é o diretório que sabe completar o usuário de cadastros
// antigos. Mongo e memrepo implementam; fakes de teste não precisam.
type usernameBackfiller interface {
	ListUsersWithoutUsername(ctx context.Context) ([]*domainid.User, error)
	SetUsernameIfMissing(ctx context.Context, userID, username string) error
}

// BackfillResult resume o backfill de usuários.
type BackfillResult struct {
	Filled  int
	Skipped []string // IDs cujo nome não rende usuário: precisam de ajuste manual
}

// BackfillUsernames dá o usuário "nome.sobrenome" a quem foi cadastrado antes
// dele ser obrigatório. Idempotente: quem já tem usuário não muda, então o
// login de ninguém troca. Quem não rende usuário pelo nome é pulado (e segue
// entrando pelo e-mail).
func (s *Service) BackfillUsernames(ctx context.Context) (BackfillResult, error) {
	var res BackfillResult
	repo, ok := s.users.(usernameBackfiller)
	if !ok {
		return res, nil
	}
	users, err := repo.ListUsersWithoutUsername(ctx)
	if err != nil {
		return res, err
	}
	for _, u := range users {
		filled := false
		// Outra gravação pode tomar o candidato entre a escolha e o $set:
		// tenta de novo algumas vezes antes de desistir.
		for attempt := 0; attempt < 3 && !filled; attempt++ {
			name, err := domainid.PickUsername(u.Name, s.usernameTaken(ctx))
			if lessonplan.CodeOf(err) == lessonplan.CodeValidation {
				break
			}
			if err != nil {
				return res, err
			}
			err = repo.SetUsernameIfMissing(ctx, u.ID, name)
			if lessonplan.CodeOf(err) == lessonplan.CodeConflict {
				continue
			}
			if err != nil {
				return res, err
			}
			filled = true
		}
		if filled {
			res.Filled++
		} else {
			res.Skipped = append(res.Skipped, u.ID)
		}
	}
	return res, nil
}

// UpsertUser atualiza o registro do diretório (papel, turmas, nome).
// Status e senha vazios preservam os valores gravados.
func (s *Service) UpsertUser(ctx context.Context, u domainid.User) error {
	normalizeUser(&u)
	if err := u.Validate(); err != nil {
		return err
	}
	existing, err := s.users.FindUserByID(ctx, u.ID)
	if err != nil {
		return err
	}
	if u.PasswordHash == "" {
		u.PasswordHash = existing.PasswordHash
	}
	if u.Status == "" {
		u.Status = existing.Status
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = existing.CreatedAt
	}
	return s.users.UpdateUser(ctx, &u)
}

// SeedDemoUsers grava os três atores de piloto se o diretório estiver vazio.
func (s *Service) SeedDemoUsers(ctx context.Context, password string) (int, error) {
	n, err := s.users.CountUsers(ctx)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, nil
	}
	if strings.TrimSpace(password) == "" {
		password = "Didax!demo"
	}
	now := s.clock.Now()
	users := []domainid.User{
		{
			ID: "usr_ana", Email: "ana@escola.didax", Name: "Prof. Ana Silva",
			Role: lessonplan.RoleProfessor, TenantID: "sch_a", ClassIDs: []string{"cls_9a"},
			CreatedAt: now,
		},
		{
			ID: "usr_coord", Email: "celia@escola.didax", Name: "Coord. Célia",
			Role: lessonplan.RoleCoordinator, TenantID: "sch_a",
			CreatedAt: now,
		},
		{
			ID: "stu_e582edf5eced3b15", Email: "ana.beatriz@aluno.didax", Name: "Ana Beatriz",
			Role: lessonplan.RoleStudent, TenantID: "sch_a", ClassIDs: []string{"cls_51b630a6ad43a2df"},
			CreatedAt: now,
		},
	}
	created := 0
	for _, u := range users {
		if err := s.CreateUser(ctx, u, password); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}

func (s *Service) issue(ctx context.Context, u *domainid.User, familyID string) (*Session, error) {
	if err := u.Validate(); err != nil {
		return nil, err
	}
	if s.onStudent != nil && u.Role == lessonplan.RoleStudent {
		_ = s.onStudent(ctx, u)
	}
	name := s.shownName(ctx, u)
	token, jti, _, err := s.signer.Issue(u.ID, name, string(u.Role), u.TenantID, u.ClassIDs)
	if err != nil {
		return nil, err
	}
	raw, err := randomToken()
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if err := s.sessions.InsertRefresh(ctx, ports.RefreshSession{
		TokenHash: hashToken(raw),
		UserID:    u.ID,
		FamilyID:  familyID,
		ExpiresAt: now.Add(s.refreshTTL),
	}); err != nil {
		return nil, err
	}
	return &Session{
		AccessToken:  token,
		RefreshToken: raw,
		AccessJTI:    jti,
		ExpiresIn:    int64(s.signer.AccessTTL().Seconds()),
		User:         u.Public(),
		DisplayName:  name,
	}, nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
