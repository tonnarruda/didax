package classes

import (
	"context"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/attendance"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service orquestra o cadastro de turmas.
type Service struct {
	// attendanceLock recusa chamada em período fechado (SPEC-017 BL-07).
	attendanceLock AttendanceLock
	repo           ports.ClassRepository
	attendance     ports.AttendanceRepository
	subjectRenamer ports.ClassSubjectRenamer
	audit          ports.AuditRecorder
	clock          sys.Clock
	ids            sys.IDGen
	log            *slog.Logger
	// users é opcional: com ele, matricular por e-mail usa o ID da conta do
	// aluno, e a matrícula passa a valer no login dele (A1). Ligado em main.go.
	users ports.UserDirectory
	// accounts cria a conta e o convite do aluno adicionado (opcional).
	accounts StudentAccounts
	// relinkers recebem a troca de ID da matrícula (A1) para migrar o que
	// outros módulos gravaram com o ID antigo. Ligados em main.go.
	relinkers []StudentRelinker
}

// StudentRelinker migra os registros de um aluno de oldID para newID numa
// turma. Precisa ser idempotente: o vínculo pode rodar de novo após falha.
type StudentRelinker func(ctx context.Context, tenantID, classID, oldID, newID string) error

// OnStudentRelinked registra quem precisa saber que a matrícula trocou de ID.
func (s *Service) OnStudentRelinked(fn StudentRelinker) *Service {
	if fn != nil {
		s.relinkers = append(s.relinkers, fn)
	}
	return s
}

// WithDirectory liga o vínculo entre matrícula e conta do aluno.
func (s *Service) WithDirectory(users ports.UserDirectory) *Service {
	s.users = users
	return s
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
	// TeacherID é o professor da disciplina, quando quem cria é a
	// administração (F1-04). Professor criando: é ele mesmo.
	TeacherID string
	// Year é o ano letivo (F1-18): o atual ou o próximo; 0 vale o atual.
	Year int
}

// Create cria uma turma. O professor que cria vira o professor da disciplina;
// a administração cria e indica o professor (ou deixa sem, para vincular depois).

func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Class, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar turmas")
	}
	teacherID := actor.UserID
	if access.ScopeOf(actor.Role, access.Class, access.Manage) == access.Tenant {
		teacherID = strings.TrimSpace(in.TeacherID)
		if teacherID != "" {
			if err := s.ensureTeacher(ctx, actor.TenantID, teacherID); err != nil {
				return nil, err
			}
		}
	}
	c, err := classroom.New(
		s.ids.NewID("cls"),
		actor.TenantID,
		teacherID,
		in.Name,
		in.Grade,
		in.Subject,
		s.clock.Now(),
	)
	if err != nil {
		return nil, err
	}
	if in.Year != 0 {
		if err := classroom.ValidYear(in.Year, s.CurrentYear()); err != nil {
			return nil, err
		}
		c.SchoolYear = in.Year
	}
	if err := s.repo.InsertClass(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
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
				out = append(out, forViewer(actor, c))
			}
		}
		return out, nil
	}
	list, err := s.repo.ListClasses(ctx, actor.TenantID, access.ListOwner(actor, access.Class))
	if err != nil || actor.Scope == nil {
		return list, err
	}
	// Coordenação com turmas atribuídas vê só as suas (F1-01b).
	out := list[:0:0]
	for _, c := range list {
		if actor.SeesClass(c.ID) {
			out = append(out, c)
		}
	}
	return out, nil
}

// CoordinatorScope é o recorte de visão do coordenador (F1-01b): as turmas
// atribuídas a ele e os professores delas. Sem nenhuma turma atribuída,
// devolve nil: ele continua vendo a escola toda até a administração
// configurar (ninguém perde acesso no dia do deploy).
func (s *Service) CoordinatorScope(ctx context.Context, tenantID, userID string) (*lessonplan.ViewScope, error) {
	all, err := s.repo.ListClasses(ctx, tenantID, "")
	if err != nil {
		return nil, err
	}
	scope := &lessonplan.ViewScope{Classes: map[string]bool{}, Teachers: map[string]bool{}}
	for _, c := range all {
		if !c.HasCoordinator(userID) {
			continue
		}
		scope.Classes[c.ID] = true
		for _, t := range c.TeacherIDs() {
			scope.Teachers[t] = true
		}
	}
	if len(scope.Classes) == 0 {
		return nil, nil
	}
	return scope, nil
}

// SetCoordinatorClasses define, de uma vez, as turmas de um coordenador
// (F1-01b): as listadas passam a ser dele e as outras deixam de ser. Só a
// administração. Atribuição em lote: a tela marca, por exemplo, todas as
// turmas do 6º ano.
func (s *Service) SetCoordinatorClasses(ctx context.Context, actor lessonplan.Actor, coordinatorID string, classIDs []string) ([]*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canAssignCoordinators(actor) {
		return nil, lessonplan.Forbidden("as turmas de cada coordenador são definidas pela administração ou pela direção da escola")
	}
	if err := s.ensureRole(ctx, actor.TenantID, coordinatorID, lessonplan.RoleCoordinator, "coordenador"); err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, id := range classIDs {
		want[strings.TrimSpace(id)] = true
	}
	all, err := s.repo.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	var before, after []string
	now := s.clock.Now()
	for _, c := range all {
		known[c.ID] = true
		had, should := c.HasCoordinator(coordinatorID), want[c.ID]
		if had {
			before = append(before, c.Name)
		}
		if should {
			after = append(after, c.Name)
		}
		if had == should {
			continue
		}
		if should {
			c.Coordinators = append(c.Coordinators, coordinatorID)
		} else {
			c.Coordinators = slices.DeleteFunc(c.Coordinators, func(id string) bool { return id == coordinatorID })
		}
		c.UpdatedAt = now
		if err := s.repo.UpdateClass(ctx, c); err != nil {
			return nil, err
		}
	}
	for id := range want {
		if !known[id] {
			return nil, lessonplan.NotFound("turma não encontrada: " + id)
		}
	}
	if s.audit != nil {
		sort.Strings(before)
		sort.Strings(after)
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.CoordinatorClasses, Target: "coordinator:" + coordinatorID,
			TargetLabel: s.userName(ctx, coordinatorID), Changes: audit.Diff([]string{"Turmas"},
				map[string]string{"Turmas": strings.Join(before, ", ")}, map[string]string{"Turmas": strings.Join(after, ", ")})})
	}
	return all, nil
}

// canAssignCoordinators: quem define as turmas de cada coordenador
// (F1-01b). A administração, que gerencia as turmas, e a direção, que só lê
// as turmas mas responde pela equipe pedagógica (decisão de 10/12/2026: em
// escola pequena, quem configura é o diretor). A direção continua sem criar,
// editar ou excluir turma.
func canAssignCoordinators(actor lessonplan.Actor) bool {
	return access.ScopeOf(actor.Role, access.Class, access.Manage) == access.Tenant ||
		actor.Role == lessonplan.RoleDirector
}

// SchoolCoordinators lista os coordenadores ativos da escola e as turmas de
// cada um (tela da administração).
func (s *Service) SchoolCoordinators(ctx context.Context, actor lessonplan.Actor) ([]CoordinatorRef, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canAssignCoordinators(actor) {
		return nil, lessonplan.Forbidden("as turmas de cada coordenador são definidas pela administração ou pela direção da escola")
	}
	out := []CoordinatorRef{}
	if s.users == nil {
		return out, nil
	}
	users, err := s.users.ListUsersByTenant(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	classes, err := s.repo.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.Role != lessonplan.RoleCoordinator || u.Status.Effective() == domainid.StatusDisabled {
			continue
		}
		ref := CoordinatorRef{ID: u.ID, Name: u.Name, ClassIDs: []string{}}
		for _, c := range classes {
			if c.HasCoordinator(u.ID) {
				ref.ClassIDs = append(ref.ClassIDs, c.ID)
			}
		}
		out = append(out, ref)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// CoordinatorRef é um coordenador e as turmas dele.
type CoordinatorRef struct {
	ID       string
	Name     string
	ClassIDs []string
}

func (s *Service) userName(ctx context.Context, id string) string {
	if s.users != nil {
		if u, err := s.users.FindUserByID(ctx, id); err == nil {
			return u.Name
		}
	}
	return id
}

// Get devolve uma turma se o ator puder gerenciá-la.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*classroom.Class, error) {
	c, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return forViewer(actor, c), nil
}

// forViewer esconde dos alunos os colegas de turma: o aluno é menor de
// idade e não precisa ver nome nem e-mail de ninguém (LGPD art. 14). A
// turma volta só com ele mesmo na lista.
func forViewer(actor lessonplan.Actor, c *classroom.Class) *classroom.Class {
	if !lessonplan.IsStudent(actor) || c == nil {
		return c
	}
	cp := *c
	cp.Students = nil
	for _, st := range c.Students {
		if st.ID == actor.UserID {
			cp.Students = append(cp.Students, st)
		}
	}
	return &cp
}

// UpdateInput atualiza metadados.
type UpdateInput struct {
	Name    *string
	Grade   *string
	Subject *string
	// Grade de aulas: os dois juntos ou nenhum. Weekdays vazio limpa a grade.
	Weekdays  *[]int
	StartTime *string
}

// Update altera nome/série/disciplina.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in UpdateInput) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Class, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar turmas")
	}
	c, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := c.EnsureActive(); err != nil {
		return nil, err
	}
	if !c.CanEdit(actor) {
		return nil, errShared
	}
	name, grade := c.Name, c.Grade
	if in.Name != nil {
		name = *in.Name
	}
	if in.Grade != nil {
		grade = *in.Grade
	}
	if err := c.Rename(name, grade, s.clock.Now()); err != nil {
		return nil, err
	}
	var renamedFrom, renamedTo string
	if in.Subject != nil {
		from, err := renameOwnSubject(c, actor, *in.Subject, s.clock.Now())
		if err != nil {
			return nil, err
		}
		if from != nil {
			renamedFrom, renamedTo = *from, strings.TrimSpace(*in.Subject)
		}
	}
	if in.Weekdays != nil || in.StartTime != nil {
		days, start := c.Weekdays, c.StartTime
		if in.Weekdays != nil {
			days = *in.Weekdays
		}
		if in.StartTime != nil {
			start = *in.StartTime
		}
		if err := c.SetSchedule(days, start, s.clock.Now()); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, err
	}
	// A chamada, o fechamento e a foto do boletim seguem a disciplina (F1-02).
	if renamedFrom != "" && s.subjectRenamer != nil {
		if err := s.subjectRenamer.RenameClassSubject(ctx, c.TenantID, c.ID, renamedFrom, renamedTo); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// errShared é a recusa de editar turma compartilhada (F1-02).
var errShared = lessonplan.Forbidden("a turma tem mais de um professor: nome, alunos e professores dela são com a administração da escola")

// AssignInput é um vínculo professor × disciplina.
type AssignInput struct {
	TeacherID string
	Subject   string
	// NewSubject renomeia a disciplina (ReplaceTeacher), levando junto a
	// chamada, o fechamento e as notas dela.
	NewSubject string
}

// AssignTeacher vincula um professor a uma disciplina da turma (F1-02).
// Só a administração.
func (s *Service) AssignTeacher(ctx context.Context, actor lessonplan.Actor, classID string, in AssignInput) (*classroom.Class, error) {
	return s.changeTeachers(ctx, actor, classID, func(c *classroom.Class) error {
		if err := s.ensureTeacher(ctx, actor.TenantID, in.TeacherID); err != nil {
			return err
		}
		return c.Assign(in.TeacherID, in.Subject, s.clock.Now())
	})
}

// ReplaceTeacher troca o professor de uma disciplina, mantendo a chamada, o
// fechamento e as notas dela (F1-02). Só a administração.
func (s *Service) ReplaceTeacher(ctx context.Context, actor lessonplan.Actor, classID string, in AssignInput) (*classroom.Class, error) {
	var from, to string
	c, err := s.changeTeachers(ctx, actor, classID, func(c *classroom.Class) error {
		if !hasSubject(c, in.Subject) {
			return lessonplan.NotFound("disciplina não encontrada nesta turma")
		}
		if err := s.ensureTeacher(ctx, actor.TenantID, in.TeacherID); err != nil {
			return err
		}
		if err := c.SetTeacher(in.TeacherID, in.Subject, s.clock.Now()); err != nil {
			return err
		}
		newSubject := strings.TrimSpace(in.NewSubject)
		if newSubject == "" {
			return nil
		}
		for _, a := range c.Teachers {
			if strings.EqualFold(strings.TrimSpace(a.Subject), strings.TrimSpace(in.Subject)) {
				from = a.Subject
			}
		}
		if from == newSubject {
			from = ""
			return nil
		}
		to = newSubject
		return c.RenameSubject(from, newSubject, s.clock.Now())
	})
	if err != nil {
		return nil, err
	}
	if to != "" && s.subjectRenamer != nil {
		if err := s.subjectRenamer.RenameClassSubject(ctx, c.TenantID, c.ID, from, to); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// UnassignSubject tira a disciplina da turma. A chamada e o fechamento dela
// ficam guardados; voltam se a disciplina for vinculada de novo com o mesmo
// nome. Só a administração.
func (s *Service) UnassignSubject(ctx context.Context, actor lessonplan.Actor, classID, subject string) (*classroom.Class, error) {
	return s.changeTeachers(ctx, actor, classID, func(c *classroom.Class) error {
		return c.Unassign(subject, s.clock.Now())
	})
}

func (s *Service) changeTeachers(ctx context.Context, actor lessonplan.Actor, classID string, change func(*classroom.Class) error) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if access.ScopeOf(actor.Role, access.Class, access.Manage) != access.Tenant {
		return nil, lessonplan.Forbidden("os professores da turma são definidos pela administração da escola")
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if err := c.EnsureActive(); err != nil {
		return nil, err
	}
	if err := change(c); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func hasSubject(c *classroom.Class, subject string) bool {
	for _, a := range c.Teachers {
		if strings.EqualFold(strings.TrimSpace(a.Subject), strings.TrimSpace(subject)) {
			return true
		}
	}
	return false
}

// ensureTeacher confere que o usuário é professor ativo da escola.
func (s *Service) ensureTeacher(ctx context.Context, tenantID, userID string) error {
	return s.ensureRole(ctx, tenantID, userID, lessonplan.RoleProfessor, "professor")
}

// ensureRole confere que o usuário existe, é da escola, tem o papel e está ativo.
func (s *Service) ensureRole(ctx context.Context, tenantID, userID string, role lessonplan.Role, label string) error {
	userID = strings.TrimSpace(userID)
	field := map[lessonplan.Role]string{lessonplan.RoleProfessor: "teacher_id", lessonplan.RoleCoordinator: "coordinator_id"}[role]
	if userID == "" {
		return lessonplan.Invalid("informe o "+label, lessonplan.FieldError{Field: field, Reason: "required"})
	}
	if s.users == nil {
		return nil
	}
	u, err := s.users.FindUserByID(ctx, userID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound || (err == nil && (u.TenantID != tenantID || u.Role != role)) {
		return lessonplan.Invalid(label+" não encontrado nesta escola", lessonplan.FieldError{Field: field, Reason: "not_a_" + string(role)})
	}
	if err != nil {
		return err
	}
	if u.Status.Effective() == domainid.StatusDisabled {
		return lessonplan.Invalid(label+" desativado", lessonplan.FieldError{Field: field, Reason: "disabled"})
	}
	return nil
}

// TeacherRef é um professor para a tela de vínculos.
type TeacherRef struct {
	ID   string
	Name string
}

// SchoolTeachers lista os professores ativos da escola, para a administração
// vincular. Coordenação também lê (vê quem dá cada disciplina).
func (s *Service) SchoolTeachers(ctx context.Context, actor lessonplan.Actor) ([]TeacherRef, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if access.ScopeOf(actor.Role, access.Class, access.View) != access.Tenant {
		return nil, lessonplan.Forbidden("a lista de professores é da coordenação e da administração")
	}
	out := []TeacherRef{}
	if s.users == nil {
		return out, nil
	}
	users, err := s.users.ListUsersByTenant(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		if u.Role == lessonplan.RoleProfessor && u.Status.Effective() != domainid.StatusDisabled {
			out = append(out, TeacherRef{ID: u.ID, Name: u.Name})
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

// TeacherNames dá o nome de cada professor dos vínculos (tela da turma).
func (s *Service) TeacherNames(ctx context.Context, classes ...*classroom.Class) map[string]string {
	out := map[string]string{}
	if s.users == nil {
		return out
	}
	if batch, ok := s.users.(usersByIDs); ok {
		return teacherNamesBatch(ctx, batch, classes)
	}
	for _, c := range classes {
		for _, id := range c.TeacherIDs() {
			if _, seen := out[id]; seen {
				continue
			}
			out[id] = ""
			if u, err := s.users.FindUserByID(ctx, id); err == nil && u.TenantID == c.TenantID {
				out[id] = u.Name
			}
		}
	}
	return out
}

// usersByIDs é a busca em lote que o repositório Mongo oferece. Fica fora de
// ports.UserDirectory para os diretórios em memória dos testes seguirem
// valendo pelo laço de FindUserByID.
type usersByIDs interface {
	FindUsersByIDs(ctx context.Context, tenantID string, ids []string) ([]*domainid.User, error)
}

// teacherNamesBatch faz o mesmo que o laço de TeacherNames com uma consulta
// por escola, em vez de uma por professor. Quem não for achado na escola da
// turma fica com nome vazio, como antes.
func teacherNamesBatch(ctx context.Context, batch usersByIDs, classes []*classroom.Class) map[string]string {
	out := map[string]string{}
	byTenant := map[string][]string{}
	for _, c := range classes {
		for _, id := range c.TeacherIDs() {
			if _, seen := out[id]; seen {
				continue
			}
			out[id] = ""
			byTenant[c.TenantID] = append(byTenant[c.TenantID], id)
		}
	}
	for tenantID, ids := range byTenant {
		users, err := batch.FindUsersByIDs(ctx, tenantID, ids)
		if err != nil {
			continue
		}
		for _, u := range users {
			out[u.ID] = u.Name
		}
	}
	return out
}

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

var statusLabel = map[classroom.Status]string{
	classroom.StatusActive:   "ativa",
	classroom.StatusEnded:    "encerrada",
	classroom.StatusArchived: "arquivada",
}

// SetStatus encerra, arquiva ou reabre a turma (F1-03). Quem muda é quem
// edita a turma: a administração, ou o professor da turma que é só dele.
func (s *Service) SetStatus(ctx context.Context, actor lessonplan.Actor, classID string, status classroom.Status) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if !c.CanEdit(actor) {
		return nil, errShared
	}
	before := c.Status.Effective()
	if err := c.SetStatus(status, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, err
	}
	if s.audit != nil {
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.ClassStatus, ClassIDs: []string{c.ID}, Target: "class:" + c.ID,
			TargetLabel: c.Name, Changes: []audit.Change{{Field: "Situação", Before: statusLabel[before], After: statusLabel[status]}}})
	}
	return c, nil
}

// WithSubjectRenamer liga a renomeação do histórico da disciplina (F1-02).
func (s *Service) WithSubjectRenamer(r ports.ClassSubjectRenamer) *Service {
	s.subjectRenamer = r
	return s
}

// Delete remove a turma.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Class, access.Manage) {
		return lessonplan.Forbidden("apenas professores podem remover turmas")
	}
	c, err := s.load(ctx, actor, id)
	if err != nil {
		return err
	}
	// Turma com outro professor: só a administração exclui. Um professor não
	// apaga a chamada e as notas da disciplina do colega (F1-02).
	if !c.CanEdit(actor) {
		return errShared
	}
	return s.repo.DeleteClass(ctx, actor.TenantID, id)
}

// AddStudentInput é o aluno manual.
type AddStudentInput struct {
	Name  string
	Email string
}

// AddStudent inclui um aluno na turma. Com contas de aluno ligadas, cria a
// conta e o convite (ver Enroll); aqui o convite é descartado.
func (s *Service) AddStudent(ctx context.Context, actor lessonplan.Actor, classID string, in AddStudentInput) (*classroom.Class, error) {
	c, _, err := s.Enroll(ctx, actor, classID, in)
	return c, err
}

// IssuesInvites diz se matricular cria conta de aluno com convite: aí a API
// precisa montar o link antes de gravar.
func (s *Service) IssuesInvites() bool { return s.accounts != nil && s.users != nil }

// Enroll inclui um aluno na turma e, com contas de aluno ligadas, cria a
// conta de acesso dele (pendente) e o convite para definir a senha. E-mail de
// uma conta de aluno da escola reaproveita a conta: sem convite novo.
func (s *Service) Enroll(ctx context.Context, actor lessonplan.Actor, classID string, in AddStudentInput) (*classroom.Class, *StudentInvite, error) {
	if err := actor.Validate(); err != nil {
		return nil, nil, err
	}
	if !canEnroll(actor) {
		return nil, nil, lessonplan.Forbidden("apenas professores e coordenação podem adicionar alunos")
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, nil, err
	}
	if err := c.EnsureActive(); err != nil {
		return nil, nil, err
	}
	if !c.CanEnroll(actor) {
		return nil, nil, errShared
	}
	id, existing, err := s.resolveStudent(ctx, actor.TenantID, in.Email)
	if err != nil {
		return nil, nil, err
	}
	if c.HasStudent(id) {
		return nil, nil, lessonplan.Conflict("este aluno já está nesta turma")
	}
	// Valida nome e e-mail antes de criar a conta: dado inválido não deixa
	// conta órfã para trás.
	if _, err := c.AddStudent(id, in.Name, in.Email, s.clock.Now()); err != nil {
		return nil, nil, err
	}
	var inv *StudentInvite
	if !existing && s.accounts != nil && s.users != nil {
		st := c.Students[len(c.Students)-1]
		if inv, err = s.createAccount(ctx, actor.TenantID, c.ID, id, st.Name, domainid.NormalizeEmail(st.Email)); err != nil {
			return nil, nil, err
		}
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, nil, err
	}
	return c, inv, nil
}

// resolveStudent decide o ID da matrícula. Se o e-mail é de uma conta de
// aluno da mesma escola, usa o ID da conta (existing = true): é por ele que o
// resto do sistema reconhece a matrícula (Class.HasStudent). Antes, todo aluno
// recebia um ID aleatório e a aluna que entrava com a própria conta não via
// turma nenhuma (A1). Sem conta, o ID novo vira o ID da conta criada.
func (s *Service) resolveStudent(ctx context.Context, tenantID, email string) (string, bool, error) {
	email = domainid.NormalizeEmail(email)
	if s.users == nil || email == "" {
		return s.ids.NewID("stu"), false, nil
	}
	u, err := s.users.FindUserByEmail(ctx, email)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return s.ids.NewID("stu"), false, nil
		}
		return "", false, err
	}
	if u.TenantID != tenantID || u.Role != lessonplan.RoleStudent {
		return s.ids.NewID("stu"), false, nil
	}
	return u.ID, true, nil
}

// LinkStudentAccount repara matrículas feitas antes do vínculo por e-mail: a
// entrada da turma com o e-mail do aluno e ID aleatório passa a usar o ID da
// conta. É idempotente e roda no login do aluno, então não exige migração.
func (s *Service) LinkStudentAccount(ctx context.Context, tenantID, userID, email string) error {
	email = domainid.NormalizeEmail(email)
	if email == "" || userID == "" {
		return nil
	}
	all, err := s.repo.ListClasses(ctx, tenantID, "")
	if err != nil {
		return err
	}
	for _, c := range all {
		if c.HasStudent(userID) {
			continue
		}
		oldID := ""
		for i := range c.Students {
			if domainid.NormalizeEmail(c.Students[i].Email) == email {
				oldID = c.Students[i].ID
				c.Students[i].ID = userID
				break
			}
		}
		if oldID == "" {
			continue
		}
		// Tudo o que foi gravado com o ID antigo (frequência e, via
		// relinkers, submissões) é migrado ANTES da turma. Se a turma falhar
		// ao gravar, o próximo login refaz o vínculo e as migrações, que são
		// idempotentes. Na ordem inversa, uma falha aqui deixaria os registros
		// presos a um ID que não está mais na turma, sem como reencontrá-los
		// (REG-01).
		//
		// Janela que sobra (sem transação): entre a migração e a gravação da
		// turma, a turma ainda tem oldID e as marcações já têm userID. Se o
		// professor salvar a chamada nesse intervalo, a tela não acha a
		// marcação, envia presença e a falta se perde. Exige UpdateClass
		// falhar logo depois de a migração passar.
		if err := s.relinkStudent(ctx, tenantID, c.ID, oldID, userID); err != nil {
			return err
		}
		if err := s.repo.UpdateClass(ctx, c); err != nil {
			return err
		}
		s.log.Info("matrícula vinculada à conta do aluno", "class_id", c.ID, "user_id", userID)
	}
	return nil
}

// relinkStudent migra de oldID para newID a frequência da turma e o que os
// relinkers registrados guardam (submissões).
func (s *Service) relinkStudent(ctx context.Context, tenantID, classID, oldID, newID string) error {
	if oldID == newID {
		return nil
	}
	if s.attendance != nil {
		if err := s.attendance.RelinkAttendanceStudent(ctx, tenantID, classID, oldID, newID, s.clock.Now()); err != nil {
			return err
		}
	}
	for _, relink := range s.relinkers {
		if err := relink(ctx, tenantID, classID, oldID, newID); err != nil {
			return err
		}
	}
	return nil
}

// EnrolledClassIDs devolve as turmas em que o aluno está matriculado. É a
// fonte de verdade das turmas do aluno; as do token podem estar defasadas.
func (s *Service) EnrolledClassIDs(ctx context.Context, tenantID, userID string) ([]string, error) {
	all, err := s.repo.ListClasses(ctx, tenantID, "")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, c := range all {
		if c.HasStudent(userID) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

// RemoveStudent remove um aluno.
func (s *Service) RemoveStudent(ctx context.Context, actor lessonplan.Actor, classID, studentID string) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Class, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem remover alunos")
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if err := c.EnsureActive(); err != nil {
		return nil, err
	}
	if !c.CanEdit(actor) {
		return nil, errShared
	}
	if err := c.RemoveStudent(studentID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateClass(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// AttendanceInput contém a frequência de uma turma em uma data.
type AttendanceInput struct {
	Date  string
	Marks []attendance.Mark
	// Subject é a disciplina da chamada; vazio vale a única do professor
	// na turma, ou a única da turma (F1-02).
	Subject string
}

// UpsertAttendance cria ou substitui a frequência da turma na data.
func (s *Service) UpsertAttendance(ctx context.Context, actor lessonplan.Actor, classID string, in AttendanceInput) (*attendance.AttendanceSession, error) {
	if !access.Allows(actor, access.Class, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem registrar frequência")
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if err := c.EnsureActive(); err != nil {
		return nil, err
	}
	if s.attendance == nil {
		return nil, lessonplan.Internal("repositório de frequência indisponível", nil)
	}
	subject, err := c.ResolveSubject(actor, in.Subject)
	if err != nil {
		return nil, err
	}
	// Cada professor faz a chamada da própria disciplina; a administração,
	// de qualquer uma (F1-02).
	if !access.AllowsFor(actor, access.Class, access.Manage, c.Teaches(actor.UserID, subject)) {
		return nil, lessonplan.Forbidden("a chamada desta disciplina é do professor dela")
	}
	if s.attendanceLock != nil {
		if err := s.attendanceLock.CheckAttendance(ctx, actor.TenantID, c.ID, subject, strings.TrimSpace(in.Date)); err != nil {
			return nil, err
		}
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
		s.ids.NewID("att"), actor.TenantID, classID, subject, actor.UserID,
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
		if current.Date == session.Date && strings.EqualFold(current.Subject, session.Subject) {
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
	// Aluno vê só a própria presença, nunca a dos colegas.
	own := make([]*attendance.AttendanceSession, 0, len(sessions))
	for _, sess := range sessions {
		cp := *sess
		cp.Marks = nil
		for _, m := range sess.Marks {
			if m.StudentID == actor.UserID {
				cp.Marks = append(cp.Marks, m)
			}
		}
		if len(cp.Marks) > 0 {
			own = append(own, &cp)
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

// AttendanceLock recusa chamada em período fechado (SPEC-017 BL-07).
type AttendanceLock interface {
	CheckAttendance(ctx context.Context, tenantID, classID, subject, date string) error
}

// ClassByID lê a turma sem checar o ator: uso interno (travas do boletim,
// que precisam das disciplinas da turma de uma correção ou avaliação).
func (s *Service) ClassByID(ctx context.Context, tenantID, id string) (*classroom.Class, error) {
	return s.repo.FindClassByID(ctx, tenantID, id)
}

// WithAttendanceLock liga a trava do fechamento de período.
func (s *Service) WithAttendanceLock(l AttendanceLock) *Service {
	s.attendanceLock = l
	return s
}

// renameOwnSubject mantém o "editar disciplina" da tela antiga (uma
// disciplina por turma): troca a disciplina do professor que edita, ou a única
// da turma quando quem edita é a administração. Com mais de uma possível, a
// troca é pelos vínculos (F1-02).
func renameOwnSubject(c *classroom.Class, actor lessonplan.Actor, subject string, now time.Time) (*string, error) {
	candidates := c.SubjectsOf(actor.UserID)
	if len(candidates) == 0 {
		candidates = []string{}
		for _, a := range c.Teachers {
			candidates = append(candidates, a.Subject)
		}
	}
	switch len(candidates) {
	case 0:
		return nil, lessonplan.Conflict("a turma não tem professor: vincule um professor à disciplina")
	case 1:
		from := candidates[0]
		if from == strings.TrimSpace(subject) {
			return nil, nil
		}
		return &from, c.RenameSubject(from, subject, now)
	}
	return nil, lessonplan.Conflict("a turma tem mais de uma disciplina: altere pelos vínculos de professores")
}
