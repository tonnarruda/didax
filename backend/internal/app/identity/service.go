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
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// AccessTTLDefault é a validade do access token (15 min).
const AccessTTLDefault = 15 * time.Minute

// RefreshTTLDefault é a validade do refresh token (7 dias).
const RefreshTTLDefault = 7 * 24 * time.Hour

// Credentials são e-mail e senha apresentados no login.
type Credentials struct {
	Email    string
	Password string
}

// Session é o par access + refresh emitido pelo IdP.
type Session struct {
	AccessToken  string
	RefreshToken string
	AccessJTI    string
	ExpiresIn    int64
	User         domainid.User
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

// Deps monta o serviço de identidade.
type Deps struct {
	Users      ports.UserDirectory
	Sessions   ports.SessionStore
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

// Service é o IdP interno: diretório + emissão de sessão.
type Service struct {
	users      ports.UserDirectory
	sessions   ports.SessionStore
	signer     *Signer
	hasher     *Hasher
	clock      sys.Clock
	ids        sys.IDGen
	refreshTTL time.Duration
	onStudent  func(ctx context.Context, u *domainid.User) error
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
		users: d.Users, sessions: d.Sessions, signer: d.Signer,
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
func (s *Service) Login(ctx context.Context, cred Credentials) (*Session, error) {
	email := domainid.NormalizeEmail(cred.Email)
	if email == "" {
		return nil, lessonplan.Invalid("e-mail é obrigatório", lessonplan.FieldError{Field: "email", Reason: "required"})
	}
	if strings.TrimSpace(cred.Password) == "" {
		return nil, lessonplan.Invalid("senha é obrigatória", lessonplan.FieldError{Field: "password", Reason: "required"})
	}

	u, err := s.users.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, errUnauthorized()
	}
	if !s.hasher.Match(u.PasswordHash, cred.Password) {
		return nil, errUnauthorized()
	}
	return s.issue(ctx, u, s.ids.NewID("fam"))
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
		// segunda aba recebe uma sessão nova da mesma família.
		if got.Rotated && now.Sub(*got.RevokedAt) <= RefreshReuseGrace {
			u, err := s.users.FindUserByID(ctx, got.UserID)
			if err != nil {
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
	if err := s.sessions.RevokeRefresh(ctx, hash, now); err != nil {
		return nil, err
	}
	return s.issue(ctx, u, got.FamilyID)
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

// CreateUser grava um usuário no diretório com senha hasheada.
func (s *Service) CreateUser(ctx context.Context, u domainid.User, password string) error {
	u.Email = domainid.NormalizeEmail(u.Email)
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

// UpsertUser atualiza o registro do diretório (papel, turmas, nome).
func (s *Service) UpsertUser(ctx context.Context, u domainid.User) error {
	u.Email = domainid.NormalizeEmail(u.Email)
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
	token, jti, _, err := s.signer.Issue(u.ID, u.Name, string(u.Role), u.TenantID, u.ClassIDs)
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
