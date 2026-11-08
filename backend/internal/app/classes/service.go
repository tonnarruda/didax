package classes

import (
	"context"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service orquestra o cadastro de turmas.
//
// Turma é cadastro da escola (SPEC-017): só a coordenação (coordenador ou
// administrador) cria, edita, exclui e matricula. O professor usa as turmas
// em que é responsável (leitura e frequência).
type Service struct {
	repo        ports.ClassRepository
	attendance  ports.AttendanceRepository
	clock       sys.Clock
	ids         sys.IDGen
	log         *slog.Logger
	users       ports.UserDirectory
	provisioner StudentProvisioner
}

// StudentInvite é o convite do aluno novo criado na matrícula (TU-05).
type StudentInvite struct {
	Login     string
	Name      string
	Token     string
	ExpiresAt time.Time
}

// StudentProvisioner cria o aluno com login e convite, já matriculado na turma.
// Implementado pelo serviço do backoffice (mesmas regras da importação).
type StudentProvisioner interface {
	ProvisionStudent(ctx context.Context, actor lessonplan.Actor, classID, name, email, username string) (*StudentInvite, error)
	// ReissueAccess gera um link de acesso novo para alguém da escola do actor
	// (BACKLOG P2-4): aluno sempre; professor só se ainda não criou senha.
	ReissueAccess(ctx context.Context, actor lessonplan.Actor, userID string) (*StudentInvite, error)
	// ProvisionProfessor convida um professor novo para a escola do actor.
	ProvisionProfessor(ctx context.Context, actor lessonplan.Actor, name, email, username string) (*StudentInvite, error)
}

// SetSchoolAdmin liga o diretório de usuários (professor responsável, ClassIDs)
// e o provisionamento de alunos com login (SPEC-017).
func (s *Service) SetSchoolAdmin(users ports.UserDirectory, p StudentProvisioner) *Service {
	s.users = users
	s.provisioner = p
	return s
}

// errOnlyCoordination é a recusa ao professor (TU-01).
func errOnlyCoordination() error {
	return lessonplan.Forbidden("turmas são geridas pela coordenação da escola")
}

// canAdminClasses: coordenador ou administrador da escola (TU-01).
func canAdminClasses(a lessonplan.Actor) bool {
	return a.Role == lessonplan.RoleCoordinator || a.Role == lessonplan.RoleAdmin
}

// New monta o serviço.
func New(repo ports.ClassRepository, clock sys.Clock, ids sys.IDGen, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	attendanceRepo, _ := repo.(ports.AttendanceRepository)
	return &Service{repo: repo, attendance: attendanceRepo, clock: clock, ids: ids, log: log}
}

// CreateInput é o payload de criação.
type CreateInput struct {
	Name    string
	Grade   string
	Subject string
	OwnerID string // professor responsável (TU-02)
}

// Create cria uma turma da escola com o professor responsável (TU-01, TU-02).
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canAdminClasses(actor) {
		return nil, errOnlyCoordination()
	}
	owner, err := s.validOwner(ctx, actor, in.OwnerID)
	if err != nil {
		return nil, err
	}
	c, err := classroom.New(
		s.ids.NewID("cls"),
		actor.TenantID,
		owner,
		in.Name,
		in.Grade,
		in.Subject,
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertClass(ctx, c); err != nil {
		return nil, err
	}
	s.linkUser(ctx, owner, c.ID, true)
	return c, nil
}

// validOwner exige professor (ou administrador) ativo/pendente da mesma escola (TU-02).
func (s *Service) validOwner(ctx context.Context, actor lessonplan.Actor, ownerID string) (string, error) {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" {
		return "", lessonplan.Invalid("escolha o professor responsável", lessonplan.FieldError{Field: "owner_id", Reason: "required"})
	}
	if s.users == nil {
		return "", lessonplan.Internal("diretório de usuários não configurado", nil)
	}
	u, err := s.users.FindUserByID(ctx, ownerID)
	if err != nil || u.TenantID != actor.TenantID {
		return "", lessonplan.Invalid("professor não encontrado nesta escola", lessonplan.FieldError{Field: "owner_id", Reason: "invalid"})
	}
	if u.Role != lessonplan.RoleProfessor && u.Role != lessonplan.RoleAdmin {
		return "", lessonplan.Invalid("o responsável precisa ser professor", lessonplan.FieldError{Field: "owner_id", Reason: "invalid"})
	}
	if u.Status.Effective() == identity.StatusDisabled {
		return "", lessonplan.Invalid("professor desativado", lessonplan.FieldError{Field: "owner_id", Reason: "invalid"})
	}
	return u.ID, nil
}

// linkUser mantém User.ClassIDs em sincronia com a turma (IM-11). Falha aqui
// não desfaz a operação: ClassIDs é derivado e a turma é a fonte.
func (s *Service) linkUser(ctx context.Context, userID, classID string, add bool) {
	if s.users == nil || userID == "" {
		return
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return
	}
	out := make([]string, 0, len(u.ClassIDs)+1)
	found := false
	for _, id := range u.ClassIDs {
		if id == classID {
			found = true
			if !add {
				continue
			}
		}
		out = append(out, id)
	}
	if add && !found {
		out = append(out, classID)
	}
	if add == found && len(out) == len(u.ClassIDs) {
		return
	}
	u.ClassIDs = out
	if err := s.users.UpdateUser(ctx, u); err != nil {
		s.log.WarnContext(ctx, "turmas: ClassIDs não sincronizado", slog.String("error", err.Error()))
	}
}

// List devolve as turmas visíveis ao ator (próprias, tenant ou matriculadas).
func (s *Service) List(ctx context.Context, actor lessonplan.Actor) ([]*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		all, err := s.repo.ListClasses(ctx, actor.TenantID, "")
		if err != nil {
			return nil, err
		}
		out := make([]*classroom.Class, 0)
		for _, c := range all {
			if c.HasStudent(actor.UserID) {
				out = append(out, c)
			}
		}
		return out, nil
	}
	return s.repo.ListClasses(ctx, actor.TenantID, lessonplan.ReadOwnerFilter(actor))
}

// Get devolve uma turma se o ator puder gerenciá-la.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*classroom.Class, error) {
	c, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// UpdateInput atualiza metadados e, opcionalmente, o professor responsável.
type UpdateInput struct {
	Name    *string
	Grade   *string
	Subject *string
	OwnerID *string
}

// Update altera nome/série/disciplina e o responsável (TU-03).
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in UpdateInput) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canAdminClasses(actor) {
		return nil, errOnlyCoordination()
	}
	c, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	name, grade, subject := c.Name, c.Grade, c.Subject
	if in.Name != nil {
		name = *in.Name
	}
	if in.Grade != nil {
		grade = *in.Grade
	}
	if in.Subject != nil {
		subject = *in.Subject
	}
	if err := c.Rename(name, grade, subject, s.clock.Now()); err != nil {
		return nil, err
	}
	previous := c.OwnerID
	if in.OwnerID != nil && *in.OwnerID != c.OwnerID {
		owner, err := s.validOwner(ctx, actor, *in.OwnerID)
		if err != nil {
			return nil, err
		}
		c.OwnerID = owner
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, err
	}
	if c.OwnerID != previous {
		s.linkUser(ctx, previous, c.ID, false)
		s.linkUser(ctx, c.OwnerID, c.ID, true)
	}
	return c, nil
}

// Delete remove a turma vazia (TU-04).
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !canAdminClasses(actor) {
		return errOnlyCoordination()
	}
	c, err := s.load(ctx, actor, id)
	if err != nil {
		return err
	}
	if len(c.Students) > 0 {
		return lessonplan.Conflict("a turma tem alunos: remova-os antes de excluir")
	}
	if err := s.repo.DeleteClass(ctx, actor.TenantID, id); err != nil {
		return err
	}
	s.linkUser(ctx, c.OwnerID, c.ID, false)
	return nil
}

// AddStudentInput matricula um aluno já cadastrado (UserID) ou cria um novo
// com login e convite (Name + Email/Username) (TU-05).
type AddStudentInput struct {
	UserID   string
	Name     string
	Email    string
	Username string
}

// AddStudent matricula na turma. Aluno novo nasce com login e convite; nunca
// mais existe aluno sem conta (TU-05).
func (s *Service) AddStudent(ctx context.Context, actor lessonplan.Actor, classID string, in AddStudentInput) (*classroom.Class, *StudentInvite, error) {
	if err := actor.Validate(); err != nil {
		return nil, nil, err
	}
	if !canAdminClasses(actor) {
		return nil, nil, errOnlyCoordination()
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(in.UserID) == "" {
		if s.provisioner == nil {
			return nil, nil, lessonplan.Internal("cadastro de alunos com login não configurado", nil)
		}
		inv, err := s.provisioner.ProvisionStudent(ctx, actor, c.ID, in.Name, in.Email, in.Username)
		if err != nil {
			return nil, nil, err
		}
		fresh, err := s.repo.FindClassByID(ctx, actor.TenantID, c.ID)
		if err != nil {
			return nil, nil, err
		}
		return fresh, inv, nil
	}
	if s.users == nil {
		return nil, nil, lessonplan.Internal("diretório de usuários não configurado", nil)
	}
	u, err := s.users.FindUserByID(ctx, in.UserID)
	if err != nil || u.TenantID != actor.TenantID || u.Role != lessonplan.RoleStudent {
		return nil, nil, lessonplan.Invalid("aluno não encontrado nesta escola", lessonplan.FieldError{Field: "user_id", Reason: "invalid"})
	}
	if c.HasStudent(u.ID) {
		return nil, nil, lessonplan.Conflict("o aluno já está nesta turma")
	}
	if _, err := c.AddStudent(u.ID, u.Name, u.Email, s.clock.Now()); err != nil {
		return nil, nil, err
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, nil, err
	}
	s.linkUser(ctx, u.ID, c.ID, true)
	return c, nil, nil
}

// RemoveStudent tira o aluno da turma, nos dois lados (TU-06). A conta continua.
func (s *Service) RemoveStudent(ctx context.Context, actor lessonplan.Actor, classID, studentID string) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canAdminClasses(actor) {
		return nil, errOnlyCoordination()
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if err := c.RemoveStudent(studentID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, err
	}
	s.linkUser(ctx, studentID, c.ID, false)
	return c, nil
}

// Person é alguém da escola, para os seletores da coordenação (TU-07).
type Person struct {
	ID     string
	Name   string
	Login  string
	Role   lessonplan.Role
	Status identity.Status
}

// People lista professores (e administradores) ou alunos da escola (TU-07).
func (s *Service) People(ctx context.Context, actor lessonplan.Actor, role lessonplan.Role) ([]Person, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canAdminClasses(actor) {
		return nil, errOnlyCoordination()
	}
	if s.users == nil {
		return nil, lessonplan.Internal("diretório de usuários não configurado", nil)
	}
	users, err := s.users.ListUsersByTenant(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := make([]Person, 0)
	for _, u := range users {
		match := u.Role == role || (role == lessonplan.RoleProfessor && u.Role == lessonplan.RoleAdmin)
		if !match || u.Status.Effective() == identity.StatusDisabled {
			continue
		}
		out = append(out, Person{ID: u.ID, Name: u.Name, Login: u.Login(), Role: u.Role, Status: u.Status.Effective()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ReissueAccess gera um novo link de acesso (P2-4). Aluno sempre; professor
// só enquanto não criou senha. Redefinir a senha de professor ativo deixaria
// a coordenação entrar na conta dele: isso continua com a Didax.
func (s *Service) ReissueAccess(ctx context.Context, actor lessonplan.Actor, userID string) (*StudentInvite, error) {
	if err := s.canProvision(actor); err != nil {
		return nil, err
	}
	return s.provisioner.ReissueAccess(ctx, actor, userID)
}

// InviteProfessor cadastra um professor novo na escola e devolve o convite (P2-4).
func (s *Service) InviteProfessor(ctx context.Context, actor lessonplan.Actor, name, email, username string) (*StudentInvite, error) {
	if err := s.canProvision(actor); err != nil {
		return nil, err
	}
	return s.provisioner.ProvisionProfessor(ctx, actor, name, email, username)
}

func (s *Service) canProvision(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !canAdminClasses(actor) {
		return errOnlyCoordination()
	}
	if s.provisioner == nil {
		return lessonplan.Internal("emissão de acesso indisponível", nil)
	}
	return nil
}

// AttendanceInput contém a frequência de uma turma em uma data.
type AttendanceInput struct {
	Date  string
	Marks []attendance.Mark
}

// UpsertAttendance cria ou substitui a frequência da turma na data.
func (s *Service) UpsertAttendance(ctx context.Context, actor lessonplan.Actor, classID string, in AttendanceInput) (*attendance.AttendanceSession, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem registrar frequência")
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if s.attendance == nil {
		return nil, lessonplan.Internal("repositório de frequência indisponível", nil)
	}
	allowed := make(map[string]bool, len(c.Students))
	for _, st := range c.Students {
		allowed[st.ID] = true
	}
	for _, mark := range in.Marks {
		if !allowed[strings.TrimSpace(mark.StudentID)] {
			return nil, lessonplan.Invalid("aluno não pertence à turma",
				lessonplan.FieldError{Field: "student_id", Reason: "not_in_class"})
		}
	}
	session, err := attendance.New(
		s.ids.NewID("att"), actor.TenantID, classID, actor.UserID,
		in.Date, in.Marks, s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	existing, err := s.attendance.ListAttendance(ctx, actor.TenantID, classID)
	if err != nil {
		return nil, err
	}
	for _, current := range existing {
		if current.Date == session.Date {
			session.ID = current.ID
			session.CreatedAt = current.CreatedAt
			break
		}
	}
	if err := s.attendance.UpsertAttendance(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

// ListAttendance lista as frequências de uma turma.
func (s *Service) ListAttendance(ctx context.Context, actor lessonplan.Actor, classID string) ([]*attendance.AttendanceSession, error) {
	if _, err := s.load(ctx, actor, classID); err != nil {
		return nil, err
	}
	if s.attendance == nil {
		return nil, lessonplan.Internal("repositório de frequência indisponível", nil)
	}
	sessions, err := s.attendance.ListAttendance(ctx, actor.TenantID, classID)
	if err != nil || !lessonplan.IsStudent(actor) {
		return sessions, err
	}
	// Aluno vê só a própria presença: frequência dos colegas é dado de
	// menor que não lhe pertence (BACKLOG P0-1).
	own := make([]*attendance.AttendanceSession, 0, len(sessions))
	for _, session := range sessions {
		for _, mark := range session.Marks {
			if mark.StudentID == actor.UserID {
				cp := *session
				cp.Marks = []attendance.Mark{mark}
				own = append(own, &cp)
				break
			}
		}
	}
	return own, nil
}

func (s *Service) load(ctx context.Context, actor lessonplan.Actor, id string) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	c, err := s.repo.FindClassByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if !c.CanView(actor) {
		// PM-06 — não vazar existência entre tenants/donos.
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	return c, nil
}
