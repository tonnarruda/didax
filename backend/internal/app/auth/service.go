// Package auth autentica a escola e o admin de suporte, sempre presos ao host.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/host"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

// Kind distingue sessão da escola e sessão do admin de suporte.
type Kind string

const (
	// KindSchool é a sessão no host da escola.
	KindSchool Kind = "school"
	// KindAdmin é a sessão no host do admin de suporte.
	KindAdmin  Kind = "admin"
	sessionTTL      = 12 * time.Hour
)

var (
	// ErrUnauthenticated é login ou sessão inválidos.
	ErrUnauthenticated = errors.New("não autenticado")
	// ErrForbidden é ação fora do host ou sem escola escolhida.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é escola ou host inexistente.
	ErrNotFound = errors.New("não encontrado")
	// ErrSchoolSuspended é login ou sessão de escola suspensa, com a senha certa.
	ErrSchoolSuspended = errors.New("escola suspensa")
	// ErrAccountDisabled é login de conta desativada, com a senha certa.
	ErrAccountDisabled = errors.New("conta desativada")
	// ErrInvalidInvite é convite inválido, expirado, usado ou de outro host.
	ErrInvalidInvite = errors.New("convite inválido ou expirado")
	// ErrValidation é entrada recusada, como senha curta.
	ErrValidation = errors.New("dados inválidos")
)

// Session é a sessão presa ao tipo de host e ao slug, não à porta.
type Session struct {
	Token      string
	Kind       Kind
	HostKey    string
	TenantID   string
	UserID     string
	OperatorID string
	Role       identity.Role
	Name       string
	Email      string
	ExpiresAt  time.Time
}

// Me é o retrato da sessão para a tela.
type Me struct {
	Kind     Kind
	TenantID string
	User     *identity.User
	Operator *identity.Operator
	School   *school.School
}

// IssuedInvite é o convite recém-emitido. O token cru só existe aqui.
type IssuedInvite struct {
	Token     string
	ExpiresAt time.Time
}

// InvitePreview é o que a tela mostra antes de definir a senha.
type InvitePreview struct {
	Name       string
	Login      string
	SchoolName string
	ExpiresAt  time.Time
}

// Store é o repositório usado pela autenticação.
type Store interface {
	FindSchoolBySlug(ctx context.Context, slug string) (school.School, error)
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
	ListSchools(ctx context.Context) ([]school.School, error)
	FindUserByID(ctx context.Context, id string) (identity.User, error)
	FindUserInTenant(ctx context.Context, tenantID, id string) (identity.User, error)
	FindUserByTenantEmail(ctx context.Context, tenantID, email string) (identity.User, error)
	FindUserByTenantLogin(ctx context.Context, tenantID, login string) (identity.User, error)
	UpdateUser(ctx context.Context, value identity.User) error
	FindOperatorByID(ctx context.Context, id string) (identity.Operator, error)
	FindOperatorByEmail(ctx context.Context, email string) (identity.Operator, error)
	InsertSession(ctx context.Context, value Session) error
	FindSession(ctx context.Context, token string) (Session, error)
	UpdateSession(ctx context.Context, value Session) error
	DeleteSession(ctx context.Context, token string) error
	DeleteSessionsByUser(ctx context.Context, userID string) error
	InsertInvite(ctx context.Context, value identity.Invite) error
	FindInviteByHash(ctx context.Context, tokenHash string) (identity.Invite, error)
	UpdateInvite(ctx context.Context, value identity.Invite) error
	RevokeUserInvites(ctx context.Context, userID string, at time.Time) error
}

// Service autentica e resolve a sessão.
type Service struct {
	store Store
	clock sys.Clock
}

// New monta o serviço de autenticação.
func New(store Store, clock sys.Clock) *Service {
	return &Service{store: store, clock: clock}
}

// ResolveHost devolve a escola do host, ou o admin. Host desconhecido falha.
func (s *Service) ResolveHost(ctx context.Context, rawHost string) (host.Result, *school.School, error) {
	parsed := host.Parse(rawHost)
	switch parsed.Kind {
	case host.KindAdmin:
		return parsed, nil, nil
	case host.KindSchool:
		value, err := s.store.FindSchoolBySlug(ctx, parsed.Slug)
		if err != nil {
			return host.Result{Kind: host.KindUnknown}, nil, ErrNotFound
		}
		return parsed, &value, nil
	default:
		return parsed, nil, ErrNotFound
	}
}

// LoginSchool autentica um usuário no host da escola.
func (s *Service) LoginSchool(ctx context.Context, rawHost, login, password string) (Session, error) {
	parsed, sch, err := s.ResolveHost(ctx, rawHost)
	if err != nil || parsed.Kind != host.KindSchool || sch == nil {
		return Session{}, ErrUnauthenticated
	}
	user, err := s.store.FindUserByTenantLogin(ctx, sch.ID, login)
	if err != nil || user.TenantID != sch.ID || user.PasswordHash == "" || !identity.CheckPassword(user.PasswordHash, password) {
		return Session{}, ErrUnauthenticated
	}
	if user.Status == identity.StatusDisabled {
		return Session{}, ErrAccountDisabled
	}
	if !user.BelongsTo(sch.ID) {
		return Session{}, ErrUnauthenticated
	}
	if !sch.Active() {
		return Session{}, ErrSchoolSuspended
	}
	token, err := newToken()
	if err != nil {
		return Session{}, err
	}
	sess := Session{
		Token:     token,
		Kind:      KindSchool,
		HostKey:   hostKey(parsed),
		TenantID:  sch.ID,
		UserID:    user.ID,
		Role:      user.Role,
		Name:      user.Name,
		Email:     user.Email,
		ExpiresAt: s.clock.Now().Add(sessionTTL),
	}
	if err := s.store.InsertSession(ctx, sess); err != nil {
		return Session{}, err
	}
	return sess, nil
}

// LoginAdmin autentica a equipe Didax no host do admin de suporte.
func (s *Service) LoginAdmin(ctx context.Context, rawHost, email, password string) (Session, error) {
	parsed := host.Parse(rawHost)
	if parsed.Kind != host.KindAdmin {
		return Session{}, ErrUnauthenticated
	}
	op, err := s.store.FindOperatorByEmail(ctx, identity.NormalizeEmail(email))
	if err != nil || !op.Active() || !identity.CheckPassword(op.PasswordHash, password) {
		return Session{}, ErrUnauthenticated
	}
	token, err := newToken()
	if err != nil {
		return Session{}, err
	}
	sess := Session{
		Token:      token,
		Kind:       KindAdmin,
		HostKey:    hostKey(parsed),
		OperatorID: op.ID,
		Name:       op.Name,
		Email:      op.Email,
		ExpiresAt:  s.clock.Now().Add(sessionTTL),
	}
	if err := s.store.InsertSession(ctx, sess); err != nil {
		return Session{}, err
	}
	return sess, nil
}

// Login escolhe o fluxo pelo host.
func (s *Service) Login(ctx context.Context, rawHost, email, password string) (Session, error) {
	switch host.Parse(rawHost).Kind {
	case host.KindAdmin:
		return s.LoginAdmin(ctx, rawHost, email, password)
	case host.KindSchool:
		return s.LoginSchool(ctx, rawHost, email, password)
	default:
		return Session{}, ErrNotFound
	}
}

// Me devolve a sessão se o host for o mesmo do login.
func (s *Service) Me(ctx context.Context, token, rawHost string) (Me, error) {
	sess, err := s.sessionOnHost(ctx, token, rawHost)
	if err != nil {
		return Me{}, err
	}
	out := Me{Kind: sess.Kind, TenantID: sess.TenantID}
	if sess.Kind == KindSchool {
		user, sch, err := s.liveSchoolSession(ctx, sess)
		if err != nil {
			return Me{}, err
		}
		out.User = &user
		out.School = &sch
		return out, nil
	}
	op, err := s.store.FindOperatorByID(ctx, sess.OperatorID)
	if err != nil {
		return Me{}, ErrUnauthenticated
	}
	out.Operator = &op
	if sess.TenantID != "" {
		sch, err := s.store.FindSchoolByID(ctx, sess.TenantID)
		if err != nil {
			return Me{}, err
		}
		out.School = &sch
	}
	return out, nil
}

// Refresh reemite o token da sessão no mesmo host.
func (s *Service) Refresh(ctx context.Context, token, rawHost string) (Session, error) {
	sess, err := s.sessionOnHost(ctx, token, rawHost)
	if err != nil {
		return Session{}, err
	}
	if sess.Kind == KindSchool {
		if _, _, err := s.liveSchoolSession(ctx, sess); err != nil {
			return Session{}, err
		}
	}
	next, err := newToken()
	if err != nil {
		return Session{}, err
	}
	if err := s.store.DeleteSession(ctx, sess.Token); err != nil {
		return Session{}, err
	}
	sess.Token = next
	sess.ExpiresAt = s.clock.Now().Add(sessionTTL)
	if err := s.store.InsertSession(ctx, sess); err != nil {
		return Session{}, err
	}
	return sess, nil
}

// Logout encerra a sessão.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.DeleteSession(ctx, token)
}

// SelectSchool prende a sessão do admin a uma escola.
func (s *Service) SelectSchool(ctx context.Context, token, schoolID string) (Session, error) {
	sess, err := s.store.FindSession(ctx, token)
	if err != nil {
		return Session{}, ErrUnauthenticated
	}
	if sess.Kind != KindAdmin {
		return Session{}, ErrForbidden
	}
	if !sess.ExpiresAt.After(s.clock.Now()) {
		return Session{}, ErrUnauthenticated
	}
	sch, err := s.store.FindSchoolByID(ctx, schoolID)
	if err != nil {
		return Session{}, ErrNotFound
	}
	sess.TenantID = sch.ID
	if err := s.store.UpdateSession(ctx, sess); err != nil {
		return Session{}, err
	}
	return sess, nil
}

// ListSchools lista as escolas para o seletor do admin.
func (s *Service) ListSchools(ctx context.Context, token, rawHost string) ([]school.School, error) {
	sess, err := s.sessionOnHost(ctx, token, rawHost)
	if err != nil {
		return nil, err
	}
	if sess.Kind != KindAdmin {
		return nil, ErrForbidden
	}
	return s.store.ListSchools(ctx)
}

// RequireTenant devolve a escola da sessão. Admin sem escolha falha.
func (s *Service) RequireTenant(ctx context.Context, token string) (string, error) {
	sess, err := s.store.FindSession(ctx, token)
	if err != nil {
		return "", ErrUnauthenticated
	}
	if !sess.ExpiresAt.After(s.clock.Now()) {
		return "", ErrUnauthenticated
	}
	if sess.TenantID == "" {
		return "", ErrForbidden
	}
	return sess.TenantID, nil
}

// SessionOnHost devolve a sessão válida para o host.
func (s *Service) SessionOnHost(ctx context.Context, token, rawHost string) (Session, error) {
	return s.sessionOnHost(ctx, token, rawHost)
}

// IssueInvite emite um convite novo e revoga os anteriores da pessoa.
func (s *Service) IssueInvite(ctx context.Context, tenantID, userID string) (IssuedInvite, error) {
	user, err := s.store.FindUserInTenant(ctx, tenantID, userID)
	if err != nil {
		return IssuedInvite{}, ErrNotFound
	}
	if user.Status == identity.StatusDisabled {
		return IssuedInvite{}, ErrAccountDisabled
	}
	now := s.clock.Now()
	if err := s.store.RevokeUserInvites(ctx, user.ID, now); err != nil {
		return IssuedInvite{}, err
	}
	raw, err := randomInviteToken()
	if err != nil {
		return IssuedInvite{}, err
	}
	inv := identity.Invite{
		TokenHash: hashInviteToken(raw),
		UserID:    user.ID,
		TenantID:  user.TenantID,
		CreatedAt: now,
		ExpiresAt: now.Add(identity.InviteTTLDefault),
	}
	if err := s.store.InsertInvite(ctx, inv); err != nil {
		return IssuedInvite{}, err
	}
	return IssuedInvite{Token: raw, ExpiresAt: inv.ExpiresAt}, nil
}

// InspectInvite mostra a quem o convite pertence no host da escola.
func (s *Service) InspectInvite(ctx context.Context, rawHost, token string) (InvitePreview, error) {
	inv, user, sch, err := s.usableInvite(ctx, rawHost, token)
	if err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{
		Name: user.Name, Login: user.Login(), SchoolName: sch.Name, ExpiresAt: inv.ExpiresAt,
	}, nil
}

// AcceptInvite define a senha, consome o convite e ativa a conta.
func (s *Service) AcceptInvite(ctx context.Context, rawHost, token, password string) error {
	if err := identity.ValidatePassword(password); err != nil {
		return errors.Join(ErrValidation, err)
	}
	inv, user, _, err := s.usableInvite(ctx, rawHost, token)
	if err != nil {
		return err
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		return err
	}
	now := s.clock.Now()
	inv.UsedAt = &now
	if err := s.store.UpdateInvite(ctx, inv); err != nil {
		return ErrInvalidInvite
	}
	user.PasswordHash = hash
	user.Status = identity.StatusActive
	if err := s.store.UpdateUser(ctx, user); err != nil {
		return err
	}
	return s.store.DeleteSessionsByUser(ctx, user.ID)
}

func (s *Service) usableInvite(ctx context.Context, rawHost, token string) (identity.Invite, identity.User, school.School, error) {
	parsed, sch, err := s.ResolveHost(ctx, rawHost)
	if err != nil || parsed.Kind != host.KindSchool || sch == nil || !sch.Active() {
		return identity.Invite{}, identity.User{}, school.School{}, ErrInvalidInvite
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return identity.Invite{}, identity.User{}, school.School{}, ErrInvalidInvite
	}
	inv, err := s.store.FindInviteByHash(ctx, hashInviteToken(token))
	if err != nil || !inv.Usable(s.clock.Now()) || inv.TenantID != sch.ID {
		return identity.Invite{}, identity.User{}, school.School{}, ErrInvalidInvite
	}
	user, err := s.store.FindUserInTenant(ctx, sch.ID, inv.UserID)
	if err != nil || user.Status == identity.StatusDisabled {
		return identity.Invite{}, identity.User{}, school.School{}, ErrInvalidInvite
	}
	return inv, user, *sch, nil
}

func (s *Service) liveSchoolSession(ctx context.Context, sess Session) (identity.User, school.School, error) {
	user, err := s.store.FindUserInTenant(ctx, sess.TenantID, sess.UserID)
	if err != nil {
		_ = s.store.DeleteSession(ctx, sess.Token)
		return identity.User{}, school.School{}, ErrUnauthenticated
	}
	if user.Status == identity.StatusDisabled {
		_ = s.store.DeleteSession(ctx, sess.Token)
		return identity.User{}, school.School{}, ErrAccountDisabled
	}
	if !user.BelongsTo(sess.TenantID) {
		_ = s.store.DeleteSession(ctx, sess.Token)
		return identity.User{}, school.School{}, ErrUnauthenticated
	}
	sch, err := s.store.FindSchoolByID(ctx, sess.TenantID)
	if err != nil {
		_ = s.store.DeleteSession(ctx, sess.Token)
		return identity.User{}, school.School{}, ErrUnauthenticated
	}
	if !sch.Active() {
		_ = s.store.DeleteSession(ctx, sess.Token)
		return identity.User{}, school.School{}, ErrSchoolSuspended
	}
	return user, sch, nil
}

func (s *Service) sessionOnHost(ctx context.Context, token, rawHost string) (Session, error) {
	if token == "" {
		return Session{}, ErrUnauthenticated
	}
	sess, err := s.store.FindSession(ctx, token)
	if err != nil {
		return Session{}, ErrUnauthenticated
	}
	if !sess.ExpiresAt.After(s.clock.Now()) {
		_ = s.store.DeleteSession(ctx, token)
		return Session{}, ErrUnauthenticated
	}
	parsed := host.Parse(rawHost)
	if sess.HostKey != hostKey(parsed) {
		return Session{}, ErrUnauthenticated
	}
	return sess, nil
}

func hostKey(parsed host.Result) string {
	switch parsed.Kind {
	case host.KindAdmin:
		return "admin"
	case host.KindSchool:
		return "school:" + parsed.Slug
	default:
		return ""
	}
}

func newToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

func randomInviteToken() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf[:]), nil
}

func hashInviteToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
