package backoffice

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
)

// OutcomeCreated é o resultado de uma pessoa cadastrada agora.
const OutcomeCreated = "criado"

// UserResult é a pessoa cadastrada e o convite emitido.
type UserResult struct {
	Line  int
	Role  lessonplan.Role
	Name  string
	Login string
	// Username é o usuário de acesso: para quem tem e-mail, Login mostra o
	// e-mail e este campo diz o usuário gerado.
	Username        string
	Outcome         string
	InviteToken     string
	InviteExpiresAt time.Time
}

// AddUserInput é uma pessoa da gestão cadastrada pelo backoffice (BO-16).
type AddUserInput struct {
	Role     string
	Name     string
	Email    string
	Username string
}

// staffRoles são os papéis que o backoffice cadastra (SPEC-025 BO-02): a
// gestão da escola. Professor é convidado pela própria escola; aluno é
// cadastrado pela gestão no app.
var staffRoles = map[lessonplan.Role]bool{
	lessonplan.RoleAdmin: true, lessonplan.RoleDirector: true, lessonplan.RoleCoordinator: true,
}

// AddUser cadastra uma pessoa da gestão na escola e emite o convite.
func (s *Service) AddUser(ctx context.Context, schoolID string, in AddUserInput) (*UserResult, error) {
	role, ok := parseRole(in.Role)
	if !ok || !staffRoles[role] {
		return nil, lessonplan.Invalid("o backoffice cadastra só a gestão da escola: administrador, diretor ou coordenador. Professor é convidado pela escola; aluno é cadastrado pela coordenação.",
			lessonplan.FieldError{Field: "role", Reason: "not_staff"})
	}
	res, err := s.addMember(ctx, schoolID, role, in.Name, in.Email, in.Username)
	if err != nil {
		return nil, err
	}
	if err := s.record(ctx, operator.ActionUserAdd, schoolID, res.Login, ""); err != nil {
		return res, err
	}
	return res, nil
}

// InviteTeacher é o convite de professor pela escola (SPEC-025 PF-01):
// administração e coordenação. O professor nasce pendente, ocupa vaga do
// contrato (PF-02) e entra pelo link do convite.
func (s *Service) InviteTeacher(ctx context.Context, actor lessonplan.Actor, name, email string) (*UserResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleAdmin && actor.Role != lessonplan.RoleCoordinator {
		return nil, lessonplan.Forbidden("professores são convidados pela administração e pela coordenação da escola")
	}
	if strings.TrimSpace(email) == "" {
		return nil, lessonplan.Invalid("informe o e-mail do professor", lessonplan.FieldError{Field: "email", Reason: "required"})
	}
	res, err := s.addMember(ctx, actor.TenantID, lessonplan.RoleProfessor, name, email, "")
	if err != nil {
		return nil, err
	}
	if s.schoolAudit != nil {
		s.schoolAudit.Record(ctx, actor, audit.Entry{Action: audit.TeacherInvite, Target: "user:" + res.Login, TargetLabel: res.Name})
	}
	return res, nil
}

// ReissueTeacherInvite emite um convite novo para professor que ainda não
// entrou (SPEC-025 PF-03). O convite anterior deixa de valer.
func (s *Service) ReissueTeacherInvite(ctx context.Context, actor lessonplan.Actor, userID string) (*UserResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleAdmin && actor.Role != lessonplan.RoleCoordinator {
		return nil, lessonplan.Forbidden("convites de professor são da administração e da coordenação da escola")
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil || u.TenantID != actor.TenantID || u.Role != lessonplan.RoleProfessor {
		return nil, lessonplan.NotFound("professor não encontrado")
	}
	if u.Status.Effective() != domainid.StatusPending {
		return nil, lessonplan.Conflict("este professor já entrou no Didax: o convite não é mais necessário")
	}
	inv, err := s.identity.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		return nil, err
	}
	res := &UserResult{Role: u.Role, Name: u.Name, Login: u.Login(), Username: u.Username, Outcome: OutcomeCreated,
		InviteToken: inv.Token, InviteExpiresAt: inv.ExpiresAt}
	if s.schoolAudit != nil {
		s.schoolAudit.Record(ctx, actor, audit.Entry{Action: audit.TeacherInvite, Target: "user:" + res.Login, TargetLabel: res.Name})
	}
	return res, nil
}

// addMember cadastra a pessoa pendente e emite o convite: valida nome e
// login, recusa quem já existe, gera o usuário "nome.sobrenome" e, para
// professor, confere a vaga do contrato.
func (s *Service) addMember(ctx context.Context, schoolID string, role lessonplan.Role, name, email, username string) (*UserResult, error) {
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	name = strings.Join(strings.Fields(name), " ")
	email = domainid.NormalizeEmail(email)
	username = domainid.NormalizeUsername(username)
	switch {
	case name == "":
		return nil, lessonplan.Invalid("informe o nome", lessonplan.FieldError{Field: "name", Reason: "required"})
	case utf8.RuneCountInString(name) > 120:
		return nil, lessonplan.Invalid("nome muito longo (máximo 120 caracteres)", lessonplan.FieldError{Field: "name", Reason: "too_long"})
	case email != "" && (!strings.Contains(email, "@") || strings.ContainsAny(email, " ")):
		return nil, lessonplan.Invalid("e-mail inválido", lessonplan.FieldError{Field: "email", Reason: "invalid"})
	case username != "" && !domainid.ValidUsername(username):
		return nil, lessonplan.Invalid("usuário inválido: use 3 a 64 caracteres entre letras minúsculas, números, ponto, _ ou -",
			lessonplan.FieldError{Field: "username", Reason: "invalid"})
	case email == "" && username == "":
		return nil, lessonplan.Invalid("informe o e-mail ou o usuário", lessonplan.FieldError{Field: "email", Reason: "required"})
	}
	existing, err := s.findExisting(ctx, email, username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if existing.TenantID == schoolID {
			return nil, lessonplan.Conflict("esta pessoa já está cadastrada na escola: gere um convite pela lista")
		}
		return nil, lessonplan.Conflict("este login já pertence a outra escola do Didax")
	}
	if username == "" {
		username, err = domainid.PickUsername(name, func(c string) (bool, error) {
			_, err := s.users.FindUserByUsername(ctx, c)
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				return false, nil
			}
			return err == nil, err
		})
		if err != nil {
			return nil, lessonplan.Invalid("não foi possível gerar um usuário a partir do nome: informe o e-mail")
		}
	}
	if role == lessonplan.RoleProfessor {
		if err := s.ensureTeacherSeats(ctx, schoolID, 1); err != nil {
			return nil, err
		}
	}
	u, err := s.identity.CreatePendingUser(ctx, domainid.User{
		ID: s.ids.NewID("usr"), Email: email, Username: username, Name: name, Role: role, TenantID: schoolID,
	})
	if err != nil {
		return nil, err
	}
	inv, err := s.identity.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		return nil, err
	}
	if role == lessonplan.RoleProfessor {
		s.warnTeacherLimit(ctx, schoolID)
	}
	return &UserResult{Line: 1, Role: role, Name: name, Login: u.Login(), Username: u.Username, Outcome: OutcomeCreated,
		InviteToken: inv.Token, InviteExpiresAt: inv.ExpiresAt}, nil
}

// findExisting busca por e-mail e por usuário; os dois precisam apontar para a
// mesma pessoa.
func (s *Service) findExisting(ctx context.Context, email, username string) (*domainid.User, error) {
	var byEmail, byUsername *domainid.User
	if email != "" {
		u, err := s.users.FindUserByEmail(ctx, email)
		if err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
		byEmail = u
	}
	if username != "" {
		u, err := s.users.FindUserByUsername(ctx, username)
		if err != nil && lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
		byUsername = u
	}
	if byEmail != nil && byUsername != nil && byEmail.ID != byUsername.ID {
		return nil, lessonplan.Conflict(fmt.Sprintf("o e-mail e o usuário pertencem a pessoas diferentes já cadastradas"))
	}
	if byEmail != nil {
		return byEmail, nil
	}
	return byUsername, nil
}
