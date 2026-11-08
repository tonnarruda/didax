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

// ReissueAccess emite um link novo para alguém da escola do actor (P2-4).
// Aluno: sempre (é a redefinição de senha pela escola). Professor: só pendente,
// sem senha — não há conta para tomar. Professor ativo, coordenação e admin:
// recusado; continua com a Didax. Usuário de outra escola responde 404.
// Fica na auditoria como "escola: <nome>".
func (s *Service) ReissueAccess(ctx context.Context, actor lessonplan.Actor, userID string) (*classes.StudentInvite, error) {
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil || u.TenantID != actor.TenantID {
		return nil, lessonplan.NotFound("pessoa não encontrada")
	}
	switch {
	case u.Role == lessonplan.RoleStudent:
	case u.Role == lessonplan.RoleProfessor && u.PasswordHash == "":
	case u.Role == lessonplan.RoleProfessor:
		return nil, lessonplan.Forbidden("este professor já criou senha; para redefinir, fale com a Didax")
	default:
		return nil, lessonplan.Forbidden("a escola gera link de acesso só para alunos e professores que ainda não entraram")
	}
	ctx = WithOperator(ctx, OperatorRef{ID: actor.UserID, Email: "escola: " + actor.Name, Name: actor.Name})
	inv, err := s.IssueInviteByID(ctx, u.ID, 0)
	if err != nil {
		return nil, err
	}
	return &classes.StudentInvite{Login: inv.User.Login(), Name: inv.User.Name, Token: inv.Token, ExpiresAt: inv.ExpiresAt}, nil
}

// ProvisionProfessor convida um professor novo pela escola (P2-4), com as
// mesmas regras do cadastro pelo backoffice (login único, e-mail ou usuário).
func (s *Service) ProvisionProfessor(ctx context.Context, actor lessonplan.Actor, name, email, username string) (*classes.StudentInvite, error) {
	ctx = WithOperator(ctx, OperatorRef{ID: actor.UserID, Email: "escola: " + actor.Name, Name: actor.Name})
	u, err := s.AddUser(ctx, actor.TenantID, AddUserInput{
		Role: string(lessonplan.RoleProfessor), Name: name, Email: email, Username: username,
	})
	if err != nil {
		return nil, err
	}
	return &classes.StudentInvite{Login: u.Login, Name: u.Name, Token: u.InviteToken, ExpiresAt: u.InviteExpiresAt}, nil
}

var _ classes.StudentProvisioner = (*Service)(nil)
