package identity

import (
	"context"
	"strings"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// IssuedInvite é o convite recém-emitido. Token é o valor cru: só existe aqui,
// o banco guarda o hash (IV-01).
type IssuedInvite struct {
	Token     string
	ExpiresAt time.Time
	User      domainid.User
}

// InvitePreview é o que a tela de convite mostra antes de definir a senha (IV-06).
type InvitePreview struct {
	Name       string
	Login      string
	SchoolName string
	ExpiresAt  time.Time
}

// errInvalidInvite é a resposta única para token inválido, expirado, usado ou
// revogado — a tela não distingue os casos (IV-06, IV-12).
func errInvalidInvite() error {
	return lessonplan.NotFound("convite inválido ou expirado")
}

// IssueInvite emite um convite novo para o usuário e revoga os anteriores
// (IV-04). Para usuário ativo, funciona como redefinição de senha (IV-05).
func (s *Service) IssueInvite(ctx context.Context, userID string, ttl time.Duration) (*IssuedInvite, error) {
	if s.invites == nil {
		return nil, lessonplan.Internal("convites não configurados", nil)
	}
	if ttl <= 0 {
		ttl = domainid.InviteTTLDefault
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u.Status.Effective() == domainid.StatusDisabled {
		return nil, lessonplan.Invalid("usuário desativado não recebe convite",
			lessonplan.FieldError{Field: "status", Reason: "disabled"})
	}
	now := s.clock.Now()
	if err := s.invites.RevokeUserInvites(ctx, u.ID, now); err != nil {
		return nil, err
	}
	raw, err := randomToken()
	if err != nil {
		return nil, lessonplan.Internal("falha ao gerar convite", err)
	}
	inv := domainid.Invite{
		TokenHash: hashToken(raw),
		UserID:    u.ID,
		TenantID:  u.TenantID,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}
	if err := s.invites.InsertInvite(ctx, inv); err != nil {
		return nil, err
	}
	return &IssuedInvite{Token: raw, ExpiresAt: inv.ExpiresAt, User: u.Public()}, nil
}

// InspectInvite devolve nome, login e escola do convite ainda utilizável (IV-06).
func (s *Service) InspectInvite(ctx context.Context, token string) (*InvitePreview, error) {
	inv, u, err := s.usableInvite(ctx, token)
	if err != nil {
		return nil, err
	}
	preview := &InvitePreview{Name: u.Name, Login: u.Login(), ExpiresAt: inv.ExpiresAt}
	if s.schools != nil {
		if sc, err := s.schools.FindSchool(ctx, u.TenantID); err == nil {
			preview.SchoolName = sc.Name
		}
	}
	return preview, nil
}

// AcceptInvite define a senha, consome o convite e ativa o usuário (IV-07).
// A senha é validada antes de tocar no convite: senha fraca não queima o link.
func (s *Service) AcceptInvite(ctx context.Context, token, password string) error {
	if err := domainid.ValidatePassword(password); err != nil {
		return err
	}
	inv, u, err := s.usableInvite(ctx, token)
	if err != nil {
		return err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return lessonplan.Internal("falha ao derivar senha", err)
	}
	if err := s.invites.ConsumeInvite(ctx, inv.TokenHash, s.clock.Now()); err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return errInvalidInvite()
		}
		return err
	}
	// Escrita condicional: não sobrescreve ClassIDs gravados no meio do caminho
	// nem reativa quem foi desativado entre a leitura e aqui.
	if err := s.users.ActivateWithPassword(ctx, u.ID, hash); err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return errInvalidInvite()
		}
		return err
	}
	// Link reemitido funciona como redefinição (IV-05): sessões abertas com a
	// senha antiga deixam de renovar.
	return s.endUserSessions(ctx, u.ID)
}

// usableInvite carrega convite e usuário e aplica IV-06 e IV-08.
func (s *Service) usableInvite(ctx context.Context, token string) (*domainid.Invite, *domainid.User, error) {
	if s.invites == nil {
		return nil, nil, lessonplan.Internal("convites não configurados", nil)
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil, errInvalidInvite()
	}
	inv, err := s.invites.FindInvite(ctx, hashToken(token))
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil, nil, errInvalidInvite()
		}
		return nil, nil, err
	}
	if !inv.Usable(s.clock.Now()) {
		return nil, nil, errInvalidInvite()
	}
	u, err := s.users.FindUserByID(ctx, inv.UserID)
	if err != nil {
		return nil, nil, errInvalidInvite()
	}
	if u.Status.Effective() == domainid.StatusDisabled || !s.schoolActive(ctx, u.TenantID) {
		return nil, nil, errInvalidInvite()
	}
	return inv, u, nil
}
