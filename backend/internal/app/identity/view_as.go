package identity

import (
	"context"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// SessionAs emite a sessão da pessoa para o operador Didax (admin.didaxedu.app).
// Não tem refresh: quem renova é o operador, com a sessão dele, e o último
// acesso da pessoa não muda. Quem ainda não criou a senha também pode ser
// visto; conta desativada e escola suspensa, não.
func (s *Service) SessionAs(ctx context.Context, operatorID, userID string) (*Session, error) {
	if operatorID == "" {
		return nil, lessonplan.Forbidden("operador ausente")
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u.Status.Effective() == domainid.StatusDisabled {
		return nil, lessonplan.Conflict("este usuário está desativado")
	}
	if !s.schoolActive(ctx, u.TenantID) {
		return nil, ErrSchoolSuspended()
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	name := s.shownName(ctx, u)
	token, err := s.signer.IssueAs(operatorID, u.ID, name, string(u.Role), u.TenantID, u.ClassIDs)
	if err != nil {
		return nil, err
	}
	return &Session{
		AccessToken: token, ExpiresIn: int64(s.signer.AccessTTL().Seconds()),
		User: u.Public(), DisplayName: name,
	}, nil
}
