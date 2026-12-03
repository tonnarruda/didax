package classes

import (
	"context"
	"time"

	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Conta de acesso do aluno criada pela turma. Professor (na própria turma) e
// coordenação (em qualquer turma da escola) adicionam o aluno e a conta nasce
// junto, no mesmo padrão do backoffice: login é o e-mail ou, sem e-mail, o
// usuário "nome.sobrenome"; a conta fica pendente até o aluno abrir o convite
// e definir a senha.

// StudentInvite é o convite recém-emitido para o aluno. Token é o valor cru:
// só existe nesta resposta (o banco guarda o hash).
type StudentInvite struct {
	StudentID string
	Name      string
	Login     string
	Username  string
	Token     string
	ExpiresAt time.Time
}

// StudentAccounts cria a conta pendente e emite convites. Ligado em main.go ao
// serviço de identidade.
type StudentAccounts interface {
	CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error)
	IssueInvite(ctx context.Context, userID string) (StudentInvite, error)
}

// Situação de acesso do aluno da turma.
const (
	AccessNone    = "none"    // só matrícula, sem conta
	AccessPending = "pending" // conta criada, convite ainda não aceito
	AccessActive  = "active"  // já entrou e definiu a senha
	AccessOff     = "disabled"
)

// WithStudentAccounts liga a criação de conta ao adicionar aluno.
func (s *Service) WithStudentAccounts(a StudentAccounts) *Service {
	s.accounts = a
	return s
}

// canEnroll diz se o ator matricula alunos na turma: o professor dono, a
// coordenação e a administração (matriz em domain/access).
func canEnroll(actor lessonplan.Actor) bool {
	return access.Allows(actor, access.Class, access.Enroll)
}

// createAccount cria a conta pendente do aluno com o ID da matrícula e emite o
// convite. E-mail já usado por outra conta (de outra escola, ou que não é de
// aluno) não vira conta nova: o erro diz o que fazer.
func (s *Service) createAccount(ctx context.Context, tenantID, classID, studentID, name, email string) (*StudentInvite, error) {
	if email != "" && s.users != nil {
		if _, err := s.users.FindUserByEmail(ctx, email); err == nil {
			return nil, lessonplan.Invalid("este e-mail já é de outra conta do Didax: use outro e-mail ou deixe em branco",
				lessonplan.FieldError{Field: "email", Reason: "taken"})
		} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
	}
	u, err := s.accounts.CreatePendingUser(ctx, domainid.User{
		ID: studentID, Name: name, Email: email, Role: lessonplan.RoleStudent,
		TenantID: tenantID, ClassIDs: []string{classID},
	})
	if err != nil {
		return nil, err
	}
	inv, err := s.accounts.IssueInvite(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// StudentAccess dá acesso a um aluno já matriculado: cria a conta de quem só
// tinha matrícula, ou emite um convite novo para quem já tem conta (vale como
// redefinição de senha para quem já entrou). O convite anterior deixa de valer.
func (s *Service) StudentAccess(ctx context.Context, actor lessonplan.Actor, classID, studentID string) (*StudentInvite, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canEnroll(actor) {
		return nil, lessonplan.Forbidden("apenas professores e coordenação dão acesso a alunos")
	}
	if s.accounts == nil || s.users == nil {
		return nil, lessonplan.Internal("contas de aluno indisponíveis", nil)
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	var student *struct{ name, email string }
	for _, st := range c.Students {
		if st.ID == studentID {
			student = &struct{ name, email string }{st.Name, st.Email}
			break
		}
	}
	if student == nil {
		return nil, lessonplan.NotFound("aluno não encontrado nesta turma")
	}
	u, err := s.users.FindUserByID(ctx, studentID)
	switch {
	case err == nil:
		if u.TenantID != actor.TenantID || u.Role != lessonplan.RoleStudent {
			return nil, lessonplan.NotFound("aluno não encontrado nesta turma")
		}
		inv, err := s.accounts.IssueInvite(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		return &inv, nil
	case lessonplan.CodeOf(err) == lessonplan.CodeNotFound:
		return s.createAccount(ctx, actor.TenantID, c.ID, studentID, student.name, domainid.NormalizeEmail(student.email))
	default:
		return nil, err
	}
}

// StudentsAccess devolve a situação de acesso de cada aluno da turma. Sem
// diretório de usuários, todos aparecem sem conta.
func (s *Service) StudentsAccess(ctx context.Context, ids []string) (map[string]string, error) {
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		out[id] = AccessNone
		if s.users == nil {
			continue
		}
		u, err := s.users.FindUserByID(ctx, id)
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				continue
			}
			return nil, err
		}
		switch u.Status.Effective() {
		case domainid.StatusActive:
			out[id] = AccessActive
		case domainid.StatusDisabled:
			out[id] = AccessOff
		default:
			out[id] = AccessPending
		}
	}
	return out, nil
}

// IdentityService é o que a turma usa do serviço de identidade.
type IdentityService interface {
	CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error)
	IssueInvite(ctx context.Context, userID string, ttl time.Duration) (*appidentity.IssuedInvite, error)
}

// IdentityAccounts adapta o serviço de identidade: conta pendente e convite
// com a validade padrão, os mesmos do backoffice.
func IdentityAccounts(id IdentityService) StudentAccounts { return identityAccounts{id} }

type identityAccounts struct{ id IdentityService }

func (a identityAccounts) CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error) {
	return a.id.CreatePendingUser(ctx, u)
}

func (a identityAccounts) IssueInvite(ctx context.Context, userID string) (StudentInvite, error) {
	inv, err := a.id.IssueInvite(ctx, userID, 0)
	if err != nil {
		return StudentInvite{}, err
	}
	return StudentInvite{
		StudentID: inv.User.ID, Name: inv.User.Name, Login: inv.User.Login(), Username: inv.User.Username,
		Token: inv.Token, ExpiresAt: inv.ExpiresAt,
	}, nil
}

// AccessFailure é um aluno que ficou sem conta na criação em lote.
type AccessFailure struct {
	StudentID string
	Name      string
	Err       error
}

// StudentsAccessAll cria a conta de todos os alunos da turma que só têm
// matrícula. Quem já tem conta fica como está: um link novo invalidaria o que
// o professor talvez já tenha mandado. Um aluno que falha (e-mail de outra
// conta) não impede os demais; a falha volta na lista.
func (s *Service) StudentsAccessAll(ctx context.Context, actor lessonplan.Actor, classID string) ([]StudentInvite, []AccessFailure, error) {
	if err := actor.Validate(); err != nil {
		return nil, nil, err
	}
	if !canEnroll(actor) {
		return nil, nil, lessonplan.Forbidden("apenas professores e coordenação dão acesso a alunos")
	}
	if s.accounts == nil || s.users == nil {
		return nil, nil, lessonplan.Internal("contas de aluno indisponíveis", nil)
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, nil, err
	}
	invites := []StudentInvite{}
	failures := []AccessFailure{}
	for _, st := range c.Students {
		if _, err := s.users.FindUserByID(ctx, st.ID); err == nil {
			continue
		} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, nil, err
		}
		inv, err := s.createAccount(ctx, actor.TenantID, c.ID, st.ID, st.Name, domainid.NormalizeEmail(st.Email))
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeValidation || lessonplan.CodeOf(err) == lessonplan.CodeConflict {
				failures = append(failures, AccessFailure{StudentID: st.ID, Name: st.Name, Err: err})
				continue
			}
			return nil, nil, err
		}
		invites = append(invites, *inv)
	}
	return invites, failures, nil
}
