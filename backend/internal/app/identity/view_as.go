package identity

import (
	"context"
	"slices"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// viewRoles são os papéis que a equipe Didax abre. O responsável fica fora: o
// portal dele só existe a partir de um aluno.
var viewRoles = []lessonplan.Role{
	lessonplan.RoleDirector, lessonplan.RoleCoordinator, lessonplan.RoleProfessor, lessonplan.RoleStudent,
}

// SessionAs emite a sessão do papel na escola para o operador Didax
// (admin.didaxedu.app): ninguém do cadastro é usado, então vale até para
// escola sem usuários. Não tem refresh: quem renova é o operador, com a
// sessão dele. Escola suspensa não abre.
func (s *Service) SessionAs(ctx context.Context, operatorID, operatorName, schoolID string, role lessonplan.Role) (*Session, error) {
	if operatorID == "" {
		return nil, lessonplan.Forbidden("operador ausente")
	}
	if !slices.Contains(viewRoles, role) {
		return nil, lessonplan.Invalid("papel inválido", lessonplan.FieldError{Field: "role", Reason: "invalid"})
	}
	if s.schools == nil {
		return nil, lessonplan.Internal("cadastro de escolas indisponível", nil)
	}
	sc, err := s.schools.FindSchool(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if !s.schoolActive(ctx, sc.ID) {
		return nil, ErrSchoolSuspended()
	}
	// O nome sai como autor do que for criado: a escola sabe que foi a Didax.
	u := domainid.User{ID: lessonplan.RoleViewID(role, sc.ID), Name: operatorName + " · Didax", Role: role, TenantID: sc.ID}
	token, err := s.signer.IssueAs(operatorID, u.ID, u.Name, string(role), sc.ID, nil)
	if err != nil {
		return nil, err
	}
	return &Session{
		AccessToken: token, ExpiresIn: int64(s.signer.AccessTTL().Seconds()), User: u, DisplayName: u.Name,
	}, nil
}
