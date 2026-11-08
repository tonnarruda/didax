package backoffice

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// ProvisionStudent cria o aluno com login e convite, já matriculado na turma,
// a pedido da coordenação da escola (SPEC-017 TU-05). Mesmas regras do
// "Adicionar usuário" do backoffice; a auditoria registra quem da escola fez.
func (s *Service) ProvisionStudent(ctx context.Context, actor lessonplan.Actor, classID, name, email, username string) (*classes.StudentInvite, error) {
	ctx = WithOperator(ctx, OperatorRef{ID: actor.UserID, Email: "escola: " + actor.Name, Name: actor.Name})
	u, err := s.AddUser(ctx, actor.TenantID, AddUserInput{
		Role: string(lessonplan.RoleStudent), Name: name, Email: email, Username: username, Classes: []string{classID},
	})
	if err != nil {
		return nil, err
	}
	return &classes.StudentInvite{Login: u.Login, Name: u.Name, Token: u.InviteToken, ExpiresAt: u.InviteExpiresAt}, nil
}

var _ classes.StudentProvisioner = (*Service)(nil)
