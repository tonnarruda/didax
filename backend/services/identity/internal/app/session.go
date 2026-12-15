package app

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/services/identity/internal/domain"
	"github.com/tonnarruda/didax/backend/services/identity/internal/token"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
	"github.com/tonnarruda/didax/backend/shared/sys"
)

// Mensagens fixas (FR-10, FR-12, FR-19). As de 401 são iguais para todo motivo.
const (
	msgBadLogin = "Login ou senha incorretos."
	msgDisabled = "Sua conta está desativada. Procure a escola."
	msgLocked   = "Muitas tentativas. Tente de novo em alguns minutos."
	msgSession  = "Sessão inválida ou expirada."
)

// Auth é o resultado de login, refresh e aceite de convite com senha nova.
type Auth struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	AccessTTL        time.Duration // validade configurada: o expiresIn da resposta (FR-11)
	RefreshToken     string        // vai no cookie, nunca no corpo (BR-33)
	RefreshExpiresAt time.Time
	User             domain.User
	Memberships      []domain.Membership // só ACTIVE
}

// LoginInput é o pedido de login (FR-11).
type LoginInput struct {
	Login     string
	Password  string
	UserAgent string
}

// Login autentica por e-mail ou nome de usuário (FR-11..FR-12, FR-19..FR-20, FR-10).
func (s *Service) Login(ctx context.Context, in LoginInput) (Auth, error) {
	login, kind, ok := domain.ParseLogin(in.Login)
	if !ok || in.Password == "" {
		s.hasher.CompareDummy(in.Password)
		return Auth{}, errs.NewUnauthenticated(msgBadLogin)
	}
	var u domain.User
	var err error
	switch {
	case kind == domain.LoginByEmail:
		u, err = s.repo.UserByEmail(ctx, login)
	case domain.ValidUsername(login):
		u, err = s.repo.UserByUsername(ctx, login)
	default:
		err = errs.NewNotFound("")
	}
	if errs.Is(err, errs.NotFound) {
		// Mesmo tempo de uma conta existente: o tempo não revela se o login existe.
		s.hasher.CompareDummy(in.Password)
		s.logger().InfoContext(ctx, "login recusado", "motivo", "login inexistente")
		return Auth{}, errs.NewUnauthenticated(msgBadLogin)
	}
	if err != nil {
		return Auth{}, err
	}

	now := s.clock.Now()
	if left := domain.LockRemaining(u.LockedUntil, now); left > 0 {
		s.logger().InfoContext(ctx, "login recusado", "motivo", "bloqueado", "user_id", u.ID)
		return Auth{}, errs.NewRateLimited(msgLocked, left)
	}
	if !s.hasher.Matches(u.PasswordHash, in.Password) {
		after, err := s.repo.RecordLoginFailure(ctx, u.ID, now)
		if err != nil {
			return Auth{}, err
		}
		s.logger().InfoContext(ctx, "login recusado", "motivo", "senha", "user_id", u.ID,
			"email", domain.MaskEmail(u.Email), "bloqueou", !after.LockedUntil.IsZero())
		return Auth{}, errs.NewUnauthenticated(msgBadLogin)
	}
	if !u.IsActive {
		// Só depois da senha certa: quem lê já provou ser o dono da conta (FR-10).
		return Auth{}, errs.NewForbidden(msgDisabled)
	}
	if err := s.repo.RecordLoginSuccess(ctx, u.ID, now); err != nil {
		return Auth{}, err
	}
	auth, err := s.openSession(ctx, u, in.UserAgent)
	if err != nil {
		return Auth{}, err
	}
	s.logger().InfoContext(ctx, "login", "user_id", u.ID, "por", map[domain.LoginKind]string{domain.LoginByEmail: "email", domain.LoginByUsername: "usuario"}[kind])
	return auth, nil
}

// openSession emite o access token e cria a sessão do refresh token.
func (s *Service) openSession(ctx context.Context, u domain.User, userAgent string) (Auth, error) {
	now := s.clock.Now()
	raw, hash, err := token.NewOpaque()
	if err != nil {
		return Auth{}, err
	}
	sess, err := s.repo.InsertSession(ctx, domain.Session{
		UserID: u.ID, TokenHash: hash, CreatedAt: now, ExpiresAt: now.Add(s.cfg.RefreshTTL), UserAgent: truncate(userAgent, 256),
	})
	if err != nil {
		return Auth{}, err
	}
	return s.completeAuth(ctx, u, raw, sess.ExpiresAt)
}

func (s *Service) completeAuth(ctx context.Context, u domain.User, refreshRaw string, refreshExp time.Time) (Auth, error) {
	access, exp, err := s.tokens.Sign(u.ID, u.IsPlatformAdmin)
	if err != nil {
		return Auth{}, err
	}
	ms, err := s.repo.ActiveMembershipsOf(ctx, u.ID)
	if err != nil {
		return Auth{}, err
	}
	u.PasswordHash = ""
	return Auth{AccessToken: access, AccessExpiresAt: exp, AccessTTL: s.tokens.TTL(), RefreshToken: refreshRaw, RefreshExpiresAt: refreshExp, User: u, Memberships: ms}, nil
}

// Refresh troca o refresh token por um novo par (FR-13, FR-14).
func (s *Service) Refresh(ctx context.Context, refreshRaw, userAgent string) (Auth, error) {
	bad := errs.NewUnauthenticated(msgSession)
	if !token.ValidOpaque(refreshRaw) {
		return Auth{}, bad
	}
	sess, err := s.repo.SessionByHash(ctx, token.HashOpaque(refreshRaw))
	if errs.Is(err, errs.NotFound) {
		return Auth{}, bad
	}
	if err != nil {
		return Auth{}, err
	}
	now := s.clock.Now()
	switch domain.JudgeRefresh(sess, now) {
	case domain.RefreshInvalid, domain.RefreshRace:
		return Auth{}, bad
	case domain.RefreshReuseAttack:
		n, err := s.repo.RevokeUserSessions(ctx, sess.UserID, "", now)
		if err != nil {
			return Auth{}, err
		}
		s.logger().WarnContext(ctx, "refresh reutilizado: sessões revogadas", "user_id", sess.UserID, "revogadas", n)
		return Auth{}, bad
	}

	u, err := s.repo.UserByID(ctx, sess.UserID)
	if err != nil || !u.IsActive {
		if err == nil || errs.Is(err, errs.NotFound) {
			_ = s.repo.RevokeSession(ctx, sess.ID, now)
			return Auth{}, bad
		}
		return Auth{}, err
	}
	raw, hash, err := token.NewOpaque()
	if err != nil {
		return Auth{}, err
	}
	next, err := s.repo.RotateSession(ctx, sess.ID, domain.Session{
		UserID: u.ID, TokenHash: hash, CreatedAt: now, ExpiresAt: now.Add(s.cfg.RefreshTTL), UserAgent: truncate(userAgent, 256),
	}, now)
	if errs.Is(err, errs.Conflict) {
		return Auth{}, bad // outro refresh com o mesmo token venceu (corrida de abas)
	}
	if err != nil {
		return Auth{}, err
	}
	return s.completeAuth(ctx, u, raw, next.ExpiresAt)
}

// Logout revoga a sessão do refresh token (FR-15). Token ausente ou inválido não é erro.
func (s *Service) Logout(ctx context.Context, refreshRaw string) error {
	if !token.ValidOpaque(refreshRaw) {
		return nil
	}
	sess, err := s.repo.SessionByHash(ctx, token.HashOpaque(refreshRaw))
	if errs.Is(err, errs.NotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.repo.RevokeSession(ctx, sess.ID, s.clock.Now())
}

// Me devolve o usuário e os vínculos ativos (FR-17).
func (s *Service) Me(ctx context.Context, userID string) (domain.User, []domain.Membership, error) {
	u, err := s.repo.UserByID(ctx, userID)
	if errs.Is(err, errs.NotFound) {
		return domain.User{}, nil, errs.NewUnauthenticated(msgSession)
	}
	if err != nil {
		return domain.User{}, nil, err
	}
	ms, err := s.repo.ActiveMembershipsOf(ctx, userID)
	if err != nil {
		return domain.User{}, nil, err
	}
	u.PasswordHash = ""
	return u, ms, nil
}

// SelectSchool confere o vínculo ativo com a escola e devolve o papel (FR-16, D-10).
func (s *Service) SelectSchool(ctx context.Context, userID, schoolID string) (reqctx.Role, error) {
	if err := checkID("schoolId", schoolID); err != nil {
		return "", err
	}
	return s.repo.ActiveRole(ctx, userID, schoolID)
}

// ChangePasswordInput é o pedido de troca de senha (FR-18).
type ChangePasswordInput struct {
	UserID          string
	CurrentPassword string
	NewPassword     string
	RefreshToken    string // sessão atual, que é mantida; as outras são revogadas
}

// ChangePassword troca a senha. Senha atual errada conta para o bloqueio (FR-19).
func (s *Service) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	u, err := s.repo.UserByID(ctx, in.UserID)
	if errs.Is(err, errs.NotFound) {
		return errs.NewUnauthenticated(msgSession)
	}
	if err != nil {
		return err
	}
	now := s.clock.Now()
	if left := domain.LockRemaining(u.LockedUntil, now); left > 0 {
		return errs.NewRateLimited(msgLocked, left)
	}
	if !s.hasher.Matches(u.PasswordHash, in.CurrentPassword) {
		if _, err := s.repo.RecordLoginFailure(ctx, u.ID, now); err != nil {
			return err
		}
		return errs.NewInvalid("currentPassword", "incorrect")
	}
	if err := domain.ValidatePassword("newPassword", in.NewPassword, u.Email, u.Username); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(in.NewPassword)
	if err != nil {
		return err
	}
	if err := s.repo.SetPassword(ctx, u.ID, hash, now); err != nil {
		return err
	}
	keep := ""
	if token.ValidOpaque(in.RefreshToken) {
		if sess, err := s.repo.SessionByHash(ctx, token.HashOpaque(in.RefreshToken)); err == nil && sess.UserID == u.ID {
			keep = sess.ID
		}
	}
	n, err := s.repo.RevokeUserSessions(ctx, u.ID, keep, now)
	if err != nil {
		return err
	}
	s.logger().InfoContext(ctx, "senha trocada", "user_id", u.ID, "sessoes_revogadas", n)
	return nil
}

// --- autenticação por token (BR-24, BR-35, FR-10) ---------------------------------------

// Authenticate confere o access token e relê o usuário: desativar o usuário ou tirar a
// flag de platform admin vale no request seguinte, sem esperar o token expirar.
func (s *Service) Authenticate(ctx context.Context, accessToken string) (reqctx.RequestContext, error) {
	claims, err := s.tokens.Verify(accessToken)
	if err != nil {
		return reqctx.RequestContext{}, err
	}
	u, err := s.repo.UserByID(ctx, claims.Subject)
	if errs.Is(err, errs.NotFound) || errs.Is(err, errs.Invalid) || (err == nil && !u.IsActive) {
		return reqctx.RequestContext{}, errs.NewUnauthenticated(msgSession)
	}
	if err != nil {
		return reqctx.RequestContext{}, err
	}
	return reqctx.RequestContext{UserID: u.ID, IsPlatformAdmin: u.IsPlatformAdmin}, nil
}

// --- utilitários ---------------------------------------------------------------------

func checkID(field, id string) error {
	switch {
	case id == "":
		return errs.NewInvalid(field, errs.ReasonRequired)
	case !sys.IsObjectIDHex(id):
		return errs.NewInvalid(field, errs.ReasonInvalid)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
