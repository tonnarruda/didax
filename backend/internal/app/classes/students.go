package classes

import (
	"context"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Cadastro único do aluno e matrícula (SPEC-025 AL, MT). O aluno é registro da
// escola; a matrícula o liga a uma turma num ano letivo. Quem cadastra e
// matricula é a gestão: administração, direção e coordenação (esta no
// recorte dela, D6).

// errStudentsOff é a falha de configuração sem os repositórios de aluno.
var errStudentsOff = lessonplan.Internal("cadastro de alunos indisponível", nil)

func (s *Service) studentsReady() error {
	if s.students == nil || s.enrollments == nil {
		return errStudentsOff
	}
	return nil
}

// WithStudentRepos liga os repositórios de aluno e matrícula quando o
// repositório de turmas não os implementa (testes com repositórios separados).
func (s *Service) WithStudentRepos(st ports.StudentRepository, en ports.EnrollmentRepository) *Service {
	s.students, s.enrollments = st, en
	return s
}

// canManageStudents diz se o ator cadastra alunos (AL-04).
func canManageStudents(actor lessonplan.Actor) bool {
	return access.ScopeOf(actor.Role, access.Student, access.Manage) == access.Tenant
}

// StudentInput é o cadastro do aluno pela tela.
type StudentInput struct {
	Name             string
	RegistrationCode string
	Email            string
	// ConfirmDuplicate cria mesmo com homônimo ativo (AL-03).
	ConfirmDuplicate bool
}

// StudentRow é o aluno com a matrícula ativa no ano corrente (AL-04).
type StudentRow struct {
	Student *student.Student
	// Enrollment é a matrícula ativa no ano letivo pedido; nil sem turma.
	Enrollment *student.Enrollment
	ClassName  string
	// Access é a situação da conta (none, pending, active, disabled).
	Access string
}

// DuplicateError é o 409 do homônimo (AL-03): leva os candidatos.
type DuplicateError struct {
	Candidates []StudentRow
}

func (e *DuplicateError) Error() string {
	return "já existe aluno ativo com este nome: confira antes de cadastrar outro"
}

// ErrPossibleDuplicate é a forma tipada para o lessonplan.CodeOf.
var ErrPossibleDuplicate = lessonplan.Conflict("já existe aluno ativo com este nome: confira antes de cadastrar outro")

// CreateStudent cadastra o aluno na escola (AL-01..AL-03).
func (s *Service) CreateStudent(ctx context.Context, actor lessonplan.Actor, in StudentInput) (*student.Student, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canManageStudents(actor) {
		return nil, lessonplan.Forbidden("alunos são cadastrados pela administração, pela direção e pela coordenação da escola")
	}
	if err := s.studentsReady(); err != nil {
		return nil, err
	}
	st, err := student.New(s.ids.NewID("stu"), actor.TenantID, actor.UserID,
		student.Input{Name: in.Name, RegistrationCode: in.RegistrationCode, Email: in.Email}, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.ensureCodeFree(ctx, st); err != nil {
		return nil, err
	}
	if !in.ConfirmDuplicate {
		same, err := s.students.FindStudentsByNameKey(ctx, actor.TenantID, st.NameKey())
		if err != nil {
			return nil, err
		}
		if len(same) > 0 {
			rows, err := s.rows(ctx, actor.TenantID, same, s.CurrentYear())
			if err != nil {
				return nil, err
			}
			return nil, &DuplicateError{Candidates: rows}
		}
	}
	if err := s.students.InsertStudent(ctx, st); err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.StudentCreate, st, nil)
	return st, nil
}

func (s *Service) ensureCodeFree(ctx context.Context, st *student.Student) error {
	if st.CodeKey() == "" {
		return nil
	}
	other, err := s.students.FindStudentByCode(ctx, st.TenantID, st.CodeKey())
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if other.ID == st.ID {
		return nil
	}
	return lessonplan.Conflict("o código de matrícula já é de " + other.Name)
}

func (s *Service) record(ctx context.Context, actor lessonplan.Actor, action string, st *student.Student, changes []audit.Change, classIDs ...string) {
	if s.audit == nil || st == nil {
		return
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: classIDs, Target: "student:" + st.ID, TargetLabel: st.Name, Changes: changes})
}

// StudentPatch altera o cadastro (campos nil não mudam).
type StudentPatch struct {
	Name             *string
	RegistrationCode *string
	Email            *string
	Status           *student.Status
}

// loadStudent lê o aluno e confere quem pode alterá-lo: a coordenação com
// recorte só altera aluno sem matrícula ativa ou matriculado no recorte (D6).
func (s *Service) loadStudent(ctx context.Context, actor lessonplan.Actor, id string, write bool) (*student.Student, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canManageStudents(actor) {
		return nil, lessonplan.NotFound("aluno não encontrado")
	}
	if err := s.studentsReady(); err != nil {
		return nil, err
	}
	st, err := s.students.FindStudent(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if write && actor.Scope != nil {
		enr, err := s.enrollments.ListEnrollmentsByStudent(ctx, actor.TenantID, id)
		if err != nil {
			return nil, err
		}
		for _, e := range enr {
			if e.IsActive() && !actor.SeesClass(e.ClassID) {
				return nil, lessonplan.Forbidden("este aluno está numa turma de outra coordenação")
			}
		}
	}
	return st, nil
}

// UpdateStudent altera o cadastro; inativar encerra as matrículas ativas com
// "saiu da escola" e suspende a conta (AL-05). Reativar não reabre matrícula.
func (s *Service) UpdateStudent(ctx context.Context, actor lessonplan.Actor, id string, p StudentPatch) (*student.Student, error) {
	st, err := s.loadStudent(ctx, actor, id, true)
	if err != nil {
		return nil, err
	}
	before := *st
	in := student.Input{Name: st.Name, RegistrationCode: st.RegistrationCode, Email: st.Email}
	if p.Name != nil {
		in.Name = *p.Name
	}
	if p.RegistrationCode != nil {
		in.RegistrationCode = *p.RegistrationCode
	}
	if p.Email != nil {
		in.Email = *p.Email
	}
	now := s.clock.Now()
	if err := st.Apply(in, now); err != nil {
		return nil, err
	}
	if err := s.ensureCodeFree(ctx, st); err != nil {
		return nil, err
	}
	statusChanged := p.Status != nil && *p.Status != st.Status
	if p.Status != nil {
		if *p.Status != student.StatusActive && *p.Status != student.StatusInactive {
			return nil, lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "invalid"})
		}
		st.Status = *p.Status
	}
	if err := s.students.UpdateStudent(ctx, st); err != nil {
		return nil, err
	}
	var changes []audit.Change
	if before.Name != st.Name {
		changes = append(changes, audit.Change{Field: "Nome", Before: before.Name, After: st.Name})
	}
	if before.RegistrationCode != st.RegistrationCode {
		changes = append(changes, audit.Change{Field: "Código de matrícula", Before: before.RegistrationCode, After: st.RegistrationCode})
	}
	if before.Email != st.Email {
		changes = append(changes, audit.Change{Field: "E-mail", Before: before.Email, After: st.Email})
	}
	if len(changes) > 0 {
		s.record(ctx, actor, audit.StudentUpdate, st, changes)
	}
	if statusChanged {
		if err := s.applyStudentStatus(ctx, actor, st); err != nil {
			return nil, err
		}
		label := map[student.Status]string{student.StatusActive: "ativo", student.StatusInactive: "inativo"}
		s.record(ctx, actor, audit.StudentStatus, st, []audit.Change{{Field: "Situação", Before: label[before.Status], After: label[st.Status]}})
	}
	return st, nil
}

// applyStudentStatus leva a situação do aluno para a matrícula e a conta.
func (s *Service) applyStudentStatus(ctx context.Context, actor lessonplan.Actor, st *student.Student) error {
	now := s.clock.Now()
	if !st.IsActive() {
		enr, err := s.enrollments.ListEnrollmentsByStudent(ctx, actor.TenantID, st.ID)
		if err != nil {
			return err
		}
		for _, e := range enr {
			if !e.IsActive() {
				continue
			}
			if err := e.End(student.ReasonLeftSchool, actor.UserID, now); err != nil {
				return err
			}
			if err := s.enrollments.UpdateEnrollment(ctx, e); err != nil {
				return err
			}
		}
	}
	if s.users == nil {
		return nil
	}
	u, err := s.users.FindUserByID(ctx, st.ID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if u.TenantID != st.TenantID || u.Role != lessonplan.RoleStudent {
		return nil
	}
	switch {
	case !st.IsActive() && u.Status.Effective() != domainid.StatusDisabled:
		u.Status = domainid.StatusDisabled
	case st.IsActive() && u.Status.Effective() == domainid.StatusDisabled:
		// Volta como pendente se nunca entrou; como ativo se já tinha senha.
		u.Status = domainid.StatusActive
		if u.PasswordHash == "" {
			u.Status = domainid.StatusPending
		}
	default:
		return nil
	}
	return s.users.UpdateUser(ctx, u)
}

// StudentDetail é o aluno com o histórico de matrículas (AL-04).
type StudentDetail struct {
	StudentRow
	History []EnrollmentRow
}

// EnrollmentRow é uma matrícula com o nome da turma.
type EnrollmentRow struct {
	Enrollment *student.Enrollment
	ClassName  string
}

// GetStudent devolve o aluno e o histórico de matrículas.
func (s *Service) GetStudent(ctx context.Context, actor lessonplan.Actor, id string) (*StudentDetail, error) {
	st, err := s.loadStudent(ctx, actor, id, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.rows(ctx, actor.TenantID, []*student.Student{st}, s.CurrentYear())
	if err != nil {
		return nil, err
	}
	enr, err := s.enrollments.ListEnrollmentsByStudent(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	names, err := s.classNames(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := &StudentDetail{StudentRow: rows[0], History: []EnrollmentRow{}}
	for _, e := range enr {
		out.History = append(out.History, EnrollmentRow{Enrollment: e, ClassName: names[e.ClassID]})
	}
	return out, nil
}

// StudentListFilter filtra a lista de alunos (AL-04).
type StudentListFilter struct {
	Query  string
	Status student.Status
	// ClassID: só os matriculados (ativos) na turma. NoClass: só os sem
	// matrícula ativa no ano.
	ClassID string
	NoClass bool
	Year    int
}

// ListStudents lista os alunos da escola por nome, com a matrícula ativa no ano.
func (s *Service) ListStudents(ctx context.Context, actor lessonplan.Actor, f StudentListFilter) ([]StudentRow, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !canManageStudents(actor) {
		return nil, lessonplan.Forbidden("a lista de alunos é da gestão da escola")
	}
	if err := s.studentsReady(); err != nil {
		return nil, err
	}
	year := f.Year
	if year == 0 {
		year = s.CurrentYear()
	}
	filter := ports.StudentFilter{Query: f.Query, Status: f.Status}
	if f.ClassID != "" {
		enr, err := s.enrollments.ListEnrollmentsByClasses(ctx, actor.TenantID, []string{f.ClassID})
		if err != nil {
			return nil, err
		}
		filter.IDs = []string{}
		for _, e := range enr {
			if e.IsActive() {
				filter.IDs = append(filter.IDs, e.StudentID)
			}
		}
	}
	list, err := s.students.ListStudents(ctx, actor.TenantID, filter)
	if err != nil {
		return nil, err
	}
	rows, err := s.rows(ctx, actor.TenantID, list, year)
	if err != nil {
		return nil, err
	}
	if !f.NoClass {
		return rows, nil
	}
	out := rows[:0:0]
	for _, r := range rows {
		if r.Enrollment == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

// rows junta a matrícula ativa no ano, o nome da turma e a situação do acesso.
func (s *Service) rows(ctx context.Context, tenantID string, list []*student.Student, year int) ([]StudentRow, error) {
	active, err := s.enrollments.ListActiveEnrollments(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	byStudent := map[string]*student.Enrollment{}
	for _, e := range active {
		if e.SchoolYear == year {
			byStudent[e.StudentID] = e
		}
	}
	names, err := s.classNames(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(list))
	for _, st := range list {
		ids = append(ids, st.ID)
	}
	acc, err := s.StudentsAccess(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]StudentRow, 0, len(list))
	for _, st := range list {
		row := StudentRow{Student: st, Access: acc[st.ID]}
		if e := byStudent[st.ID]; e != nil {
			row.Enrollment, row.ClassName = e, names[e.ClassID]
		}
		out = append(out, row)
	}
	return out, nil
}

func (s *Service) classNames(ctx context.Context, tenantID string) (map[string]string, error) {
	all, err := s.repo.ListClasses(ctx, tenantID, "")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(all))
	for _, c := range all {
		out[c.ID] = c.Name
	}
	return out, nil
}

// Motivos de recusa de uma matrícula em lote (MT-03).
const (
	EnrollOK              = "enrolled"
	EnrollAlreadyEnrolled = "already_enrolled"
	EnrollInactive        = "inactive"
	EnrollNotFound        = "not_found"
)

// EnrollResult é um aluno do lote.
type EnrollResult struct {
	StudentID string
	Name      string
	Outcome   string
	// Enrollment é a matrícula criada (Outcome = enrolled) ou a que já existe
	// no ano (already_enrolled), com a turma dela.
	Enrollment *student.Enrollment
	ClassName  string
}

// loadForEnroll lê a turma e confere quem matricula nela.
func (s *Service) loadForEnroll(ctx context.Context, actor lessonplan.Actor, classID string) (*classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if err := s.studentsReady(); err != nil {
		return nil, err
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if !c.CanEnroll(actor) {
		return nil, lessonplan.Forbidden("a matrícula é feita pela administração, pela direção e pela coordenação da escola")
	}
	return c, nil
}

// EnrollStudents matricula alunos na turma, um a um (MT-03): um aluno
// recusado não impede os outros.
func (s *Service) EnrollStudents(ctx context.Context, actor lessonplan.Actor, classID string, studentIDs []string) ([]EnrollResult, error) {
	c, err := s.loadForEnroll(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	if !c.IsActive() {
		return nil, lessonplan.Conflict("a turma está encerrada: reabra a turma para matricular")
	}
	names, err := s.classNames(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := make([]EnrollResult, 0, len(studentIDs))
	seen := map[string]bool{}
	for _, id := range studentIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		res, err := s.enrollOne(ctx, actor, c, id, names)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, nil
}

func (s *Service) enrollOne(ctx context.Context, actor lessonplan.Actor, c *classroom.Class, studentID string, names map[string]string) (EnrollResult, error) {
	res := EnrollResult{StudentID: studentID}
	st, err := s.students.FindStudent(ctx, actor.TenantID, studentID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		res.Outcome = EnrollNotFound
		return res, nil
	}
	if err != nil {
		return res, err
	}
	res.Name = st.Name
	if !st.IsActive() {
		res.Outcome = EnrollInactive
		return res, nil
	}
	if cur, err := s.activeIn(ctx, actor.TenantID, studentID, c.Year()); err != nil {
		return res, err
	} else if cur != nil {
		res.Outcome, res.Enrollment, res.ClassName = EnrollAlreadyEnrolled, cur, names[cur.ClassID]
		return res, nil
	}
	e := &student.Enrollment{ID: s.ids.NewID("enr"), TenantID: actor.TenantID, StudentID: studentID, ClassID: c.ID,
		SchoolYear: c.Year(), Status: student.EnrollmentActive, StartedAt: s.clock.Now(), CreatedBy: actor.UserID}
	if err := s.enrollments.InsertEnrollment(ctx, e); err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeConflict {
			// Outro pedido matriculou o aluno ao mesmo tempo (MT-02).
			cur, _ := s.activeIn(ctx, actor.TenantID, studentID, c.Year())
			res.Outcome, res.Enrollment = EnrollAlreadyEnrolled, cur
			if cur != nil {
				res.ClassName = names[cur.ClassID]
			}
			return res, nil
		}
		return res, err
	}
	res.Outcome, res.Enrollment, res.ClassName = EnrollOK, e, c.Name
	s.record(ctx, actor, audit.EnrollmentCreate, st, []audit.Change{{Field: "Turma", After: c.Name}}, c.ID)
	return res, nil
}

// activeIn devolve a matrícula ativa do aluno no ano, ou nil.
func (s *Service) activeIn(ctx context.Context, tenantID, studentID string, year int) (*student.Enrollment, error) {
	enr, err := s.enrollments.ListEnrollmentsByStudent(ctx, tenantID, studentID)
	if err != nil {
		return nil, err
	}
	for _, e := range enr {
		if e.IsActive() && e.SchoolYear == year {
			return e, nil
		}
	}
	return nil, nil
}

// loadEnrollment lê a matrícula e confere quem mexe na turma dela.
func (s *Service) loadEnrollment(ctx context.Context, actor lessonplan.Actor, id string) (*student.Enrollment, *classroom.Class, error) {
	if err := actor.Validate(); err != nil {
		return nil, nil, err
	}
	if err := s.studentsReady(); err != nil {
		return nil, nil, err
	}
	e, err := s.enrollments.FindEnrollment(ctx, actor.TenantID, id)
	if err != nil {
		return nil, nil, err
	}
	c, err := s.loadForEnroll(ctx, actor, e.ClassID)
	if err != nil {
		return nil, nil, err
	}
	return e, c, nil
}

// Transfer passa o aluno para outra turma do mesmo ano (MT-04): encerra a
// matrícula com "transferido" e abre a nova. Notas e chamada ficam na antiga.
func (s *Service) Transfer(ctx context.Context, actor lessonplan.Actor, enrollmentID, toClassID string) (*student.Enrollment, error) {
	e, from, err := s.loadEnrollment(ctx, actor, enrollmentID)
	if err != nil {
		return nil, err
	}
	if !e.IsActive() {
		return nil, lessonplan.Conflict("a matrícula já está encerrada")
	}
	to, err := s.loadForEnroll(ctx, actor, toClassID)
	if err != nil {
		return nil, err
	}
	if to.ID == from.ID {
		return nil, lessonplan.Conflict("o aluno já está nesta turma")
	}
	if !to.IsActive() {
		return nil, lessonplan.Conflict("a turma de destino está encerrada")
	}
	if to.Year() != e.SchoolYear {
		return nil, lessonplan.Invalid("a transferência é entre turmas do mesmo ano letivo",
			lessonplan.FieldError{Field: "to_class_id", Reason: "other_year"})
	}
	now := s.clock.Now()
	old := *e
	if err := e.End(student.ReasonTransferred, actor.UserID, now); err != nil {
		return nil, err
	}
	if err := s.enrollments.UpdateEnrollment(ctx, e); err != nil {
		return nil, err
	}
	next := &student.Enrollment{ID: s.ids.NewID("enr"), TenantID: actor.TenantID, StudentID: e.StudentID, ClassID: to.ID,
		SchoolYear: to.Year(), Status: student.EnrollmentActive, StartedAt: now, CreatedBy: actor.UserID}
	if err := s.enrollments.InsertEnrollment(ctx, next); err != nil {
		// Volta a matrícula antiga: a transferência é tudo ou nada.
		_ = s.enrollments.UpdateEnrollment(ctx, &old)
		return nil, err
	}
	if st, err := s.students.FindStudent(ctx, actor.TenantID, e.StudentID); err == nil {
		s.record(ctx, actor, audit.EnrollmentMove, st, []audit.Change{{Field: "Turma", Before: from.Name, After: to.Name}}, from.ID, to.ID)
	}
	return next, nil
}

var reasonLabel = map[student.EndReason]string{
	student.ReasonTransferred: "transferido de turma", student.ReasonLeftSchool: "saiu da escola",
	student.ReasonYearClosed: "fim do ano letivo", student.ReasonCorrection: "correção",
}

// EndEnrollment encerra a matrícula com o motivo, sem apagar (MT-05).
func (s *Service) EndEnrollment(ctx context.Context, actor lessonplan.Actor, enrollmentID string, reason student.EndReason) (*student.Enrollment, error) {
	e, c, err := s.loadEnrollment(ctx, actor, enrollmentID)
	if err != nil {
		return nil, err
	}
	if err := e.End(reason, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.enrollments.UpdateEnrollment(ctx, e); err != nil {
		return nil, err
	}
	if st, err := s.students.FindStudent(ctx, actor.TenantID, e.StudentID); err == nil {
		s.record(ctx, actor, audit.EnrollmentEnd, st, []audit.Change{{Field: "Turma", Before: c.Name, After: reasonLabel[reason]}}, c.ID)
	}
	return e, nil
}

// ActiveEnrollmentIn devolve a matrícula ativa do aluno na turma (para a
// rota que encerra a matrícula pela turma e pelo aluno).
func (s *Service) ActiveEnrollmentIn(ctx context.Context, actor lessonplan.Actor, classID, studentID string) (*student.Enrollment, error) {
	if _, err := s.loadForEnroll(ctx, actor, classID); err != nil {
		return nil, err
	}
	enr, err := s.enrollments.ListEnrollmentsByClasses(ctx, actor.TenantID, []string{classID})
	if err != nil {
		return nil, err
	}
	for _, e := range enr {
		if e.StudentID == studentID && e.IsActive() {
			return e, nil
		}
	}
	return nil, lessonplan.NotFound("aluno não matriculado nesta turma")
}

// EnrolledClassIDs devolve as turmas do aluno logado (AA-03): as das
// matrículas ativas e as dos anos fechados (matrícula encerrada com o fim do
// ano letivo), para ele continuar vendo o boletim e as atividades daquele ano.
// Transferido, saída e correção não contam.
func (s *Service) EnrolledClassIDs(ctx context.Context, tenantID, userID string) ([]string, error) {
	if lessonplan.IsRoleViewID(userID) {
		return s.allClassIDs(ctx, tenantID, true)
	}
	if s.enrollments == nil {
		return []string{}, nil
	}
	enr, err := s.enrollments.ListEnrollmentsByStudent(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, e := range enr {
		if e.CountsForClass() {
			ids = append(ids, e.ClassID)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

// AddStudentInput é o atalho que cadastra e matricula numa operação só.
type AddStudentInput struct {
	Name  string
	Email string
}

// AddStudent cadastra o aluno (sem o aviso de homônimo) e o matricula na
// turma. Mesmas permissões de CreateStudent e EnrollStudents.
func (s *Service) AddStudent(ctx context.Context, actor lessonplan.Actor, classID string, in AddStudentInput) (*classroom.Class, error) {
	if _, err := s.loadForEnroll(ctx, actor, classID); err != nil {
		return nil, err
	}
	st, err := s.CreateStudent(ctx, actor, StudentInput{Name: in.Name, Email: in.Email, ConfirmDuplicate: true})
	if err != nil {
		return nil, err
	}
	res, err := s.EnrollStudents(ctx, actor, classID, []string{st.ID})
	if err != nil {
		return nil, err
	}
	if len(res) == 1 && res[0].Outcome != EnrollOK {
		return nil, lessonplan.Conflict("o aluno não pôde ser matriculado nesta turma")
	}
	return s.repo.FindClassByID(ctx, actor.TenantID, classID)
}

// RosterEntry é um aluno da turma com matrícula ativa (MT-06).
type RosterEntry struct {
	EnrollmentID     string
	StudentID        string
	Name             string
	RegistrationCode string
	// Email só para quem matricula (gestão); vazio para o professor.
	Email string
}

// ClassRoster devolve os alunos com matrícula ativa na turma, por nome
// (MT-06). A gestão recebe o e-mail; o professor da turma, só nome e código;
// o aluno recebe 404, como na leitura da turma.
func (s *Service) ClassRoster(ctx context.Context, actor lessonplan.Actor, classID string) ([]RosterEntry, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	if err := s.studentsReady(); err != nil {
		return nil, err
	}
	c, err := s.load(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	enr, err := s.enrollments.ListEnrollmentsByClasses(ctx, actor.TenantID, []string{c.ID})
	if err != nil {
		return nil, err
	}
	ids := []string{}
	byStudent := map[string]*student.Enrollment{}
	for _, e := range enr {
		if e.IsActive() {
			ids = append(ids, e.StudentID)
			byStudent[e.StudentID] = e
		}
	}
	out := []RosterEntry{}
	if len(ids) == 0 {
		return out, nil
	}
	list, err := s.students.FindStudentsByIDs(ctx, actor.TenantID, ids)
	if err != nil {
		return nil, err
	}
	withEmail := c.CanEnroll(actor)
	for _, st := range list {
		row := RosterEntry{EnrollmentID: byStudent[st.ID].ID, StudentID: st.ID, Name: st.Name, RegistrationCode: st.RegistrationCode}
		if withEmail {
			row.Email = st.Email
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := student.Key(out[i].Name), student.Key(out[j].Name)
		if a != b {
			return a < b
		}
		return out[i].StudentID < out[j].StudentID
	})
	return out, nil
}
