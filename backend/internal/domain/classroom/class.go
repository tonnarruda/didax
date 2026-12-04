package classroom

import (
	"github.com/tonnarruda/didax/backend/internal/domain/privacy"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

const (
	maxNameLen  = 120
	maxEmailLen = 254
)

// Student é um aluno cadastrado manualmente pelo professor na turma.
type Student struct {
	ID        string
	Name      string
	Email     string
	CreatedAt time.Time
}

// Anonymized diz se o aluno foi anonimizado (F4-03): o nome virou o código
// "Aluno removido XXXX". Ele continua na turma, no registro escolar (notas,
// médias, histórico), mas sai das listas de ação: alunos em atenção,
// destinatários de atividade, intervenção e comparação (decisão de
// 2026-12-04).
func (s Student) Anonymized() bool { return privacy.IsAlias(s.Name) }

// IsAnonymized diz se o aluno da turma foi anonimizado.
func (c *Class) IsAnonymized(studentID string) bool {
	for _, s := range c.Students {
		if s.ID == studentID {
			return s.Anonymized()
		}
	}
	return false
}

// Assignment é o vínculo de um professor com uma disciplina da turma
// (F1-02). Uma disciplina tem um professor só; um professor pode dar mais de
// uma disciplina na mesma turma. Disciplina vazia: turma que ainda não
// informou a disciplina (dado anterior à F1-02).
type Assignment struct {
	TeacherID string
	Subject   string
}

// Status é a situação da turma (F1-03).
type Status string

const (
	// StatusActive é a turma em andamento.
	StatusActive Status = "active"
	// StatusEnded é a turma encerrada: só leitura em chamada, alunos,
	// professores e dados; nota e fechamento de período continuam (correção
	// atrasada, último bimestre). Fora dos indicadores.
	StatusEnded Status = "ended"
	// StatusArchived é a encerrada que some das listas por padrão.
	StatusArchived Status = "archived"
)

// Effective trata a situação vazia (turma anterior à F1-03) como ativa.
func (s Status) Effective() Status {
	if s == "" {
		return StatusActive
	}
	return s
}

// Class é uma turma da escola, com os professores de cada disciplina.
type Class struct {
	ID       string
	TenantID string
	Name     string
	Grade    string
	// Status é a situação (F1-03); vazio vale ativa.
	Status Status
	// Teachers são os vínculos professor × disciplina, sem disciplina repetida.
	Teachers []Assignment
	// Coordinators são os coordenadores responsáveis pela turma (F1-01b, D3).
	Coordinators []string
	Students     []Student
	// Weekdays são os dias da semana com aula (0=domingo … 6=sábado), em
	// ordem. Vazio: a turma ainda não informou a grade.
	Weekdays []int
	// StartTime é o horário de início da aula ("HH:MM"). Vazio: usa
	// DefaultStartTime.
	StartTime string
	// SchoolYear é o ano letivo (F1-18); 0 em turma gravada antes: vale o
	// ano de criação (Year).
	SchoolYear int
	// PromotedFrom e PromotedTo ligam a turma à do ano anterior e à do ano
	// seguinte, depois da virada.
	PromotedFrom string
	PromotedTo   string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// DefaultStartTime é o horário usado quando a turma não informou o dela.
const DefaultStartTime = "07:30"

var hhmm = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// SetSchedule define a grade da turma: dias da semana e horário de início.
// Repetições são removidas e os dias ficam em ordem.
func (c *Class) SetSchedule(weekdays []int, startTime string, now time.Time) error {
	seen := map[int]bool{}
	days := make([]int, 0, len(weekdays))
	for _, d := range weekdays {
		if d < 0 || d > 6 {
			return lessonplan.Invalid("dia da semana inválido",
				lessonplan.FieldError{Field: "weekdays", Reason: "invalid"})
		}
		if !seen[d] {
			seen[d] = true
			days = append(days, d)
		}
	}
	sort.Ints(days)
	startTime = strings.TrimSpace(startTime)
	if startTime != "" && !hhmm.MatchString(startTime) {
		return lessonplan.Invalid("horário inválido: use HH:MM",
			lessonplan.FieldError{Field: "start_time", Reason: "invalid"})
	}
	c.Weekdays = days
	c.StartTime = startTime
	c.UpdatedAt = now
	return nil
}

// LessonStart devolve o horário de início efetivo ("HH:MM").
func (c *Class) LessonStart() string {
	if c.StartTime == "" {
		return DefaultStartTime
	}
	return c.StartTime
}

// New cria uma turma validando o nome. Com teacherID, a turma nasce com o
// vínculo desse professor na disciplina subject.
func New(id, tenantID, teacherID, name, grade, subject string, now time.Time) (*Class, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, lessonplan.Invalid("nome da turma é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return nil, lessonplan.Invalid("nome da turma muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	c := &Class{
		ID:       id,
		TenantID: tenantID,
		Name:     name,
		Grade:    strings.TrimSpace(grade),
		Status:   StatusActive,
		Teachers: []Assignment{},
		Students: []Student{},
		// Turma nova nasce com o ano letivo gravado; quem cria para o ano
		// seguinte troca depois (F1-18).
		SchoolYear: YearOf(now),
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if strings.TrimSpace(teacherID) != "" {
		if err := c.Assign(teacherID, subject, now); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// HasTeacher diz se o usuário dá alguma disciplina na turma.
func (c *Class) HasTeacher(userID string) bool {
	if c == nil || userID == "" {
		return false
	}
	for _, a := range c.Teachers {
		if a.TeacherID == userID {
			return true
		}
	}
	return false
}

// HasCoordinator diz se o usuário coordena a turma.
func (c *Class) HasCoordinator(userID string) bool {
	return c != nil && slices.Contains(c.Coordinators, userID)
}

// TeacherIDs são os professores da turma, sem repetição, na ordem dos vínculos.
func (c *Class) TeacherIDs() []string {
	out := []string{}
	for _, a := range c.Teachers {
		if !slices.Contains(out, a.TeacherID) {
			out = append(out, a.TeacherID)
		}
	}
	return out
}

// Subjects são as disciplinas da turma, na ordem dos vínculos (vazias fora).
func (c *Class) Subjects() []string {
	out := []string{}
	for _, a := range c.Teachers {
		if a.Subject != "" {
			out = append(out, a.Subject)
		}
	}
	return out
}

// SubjectsOf são as disciplinas que o professor dá na turma.
func (c *Class) SubjectsOf(userID string) []string {
	out := []string{}
	for _, a := range c.Teachers {
		if a.TeacherID == userID {
			out = append(out, a.Subject)
		}
	}
	return out
}

// SubjectLabel junta as disciplinas para exibição ("Ciências, Geografia").
func (c *Class) SubjectLabel() string {
	return strings.Join(c.Subjects(), ", ")
}

// TeacherOf devolve o professor da disciplina ("" se ninguém dá).
func (c *Class) TeacherOf(subject string) string {
	for _, a := range c.Teachers {
		if sameSubject(a.Subject, subject) {
			return a.TeacherID
		}
	}
	return ""
}

func sameSubject(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// Assign vincula o professor à disciplina. A disciplina já ter professor é
// conflito (um professor por disciplina, decisão de 2026-12-03): para trocar,
// use SetTeacher.
func (c *Class) Assign(teacherID, subject string, now time.Time) error {
	teacherID, subject = strings.TrimSpace(teacherID), strings.TrimSpace(subject)
	if teacherID == "" {
		return lessonplan.Invalid("informe o professor", lessonplan.FieldError{Field: "teacher_id", Reason: "required"})
	}
	if utf8.RuneCountInString(subject) > maxNameLen {
		return lessonplan.Invalid("disciplina muito longa", lessonplan.FieldError{Field: "subject", Reason: "too_long"})
	}
	for _, a := range c.Teachers {
		if sameSubject(a.Subject, subject) {
			if a.TeacherID == teacherID {
				return lessonplan.Conflict("este professor já dá esta disciplina nesta turma")
			}
			return lessonplan.Conflict("esta disciplina já tem professor nesta turma")
		}
	}
	c.Teachers = append(c.Teachers, Assignment{TeacherID: teacherID, Subject: subject})
	c.UpdatedAt = now
	return nil
}

// SetTeacher põe o professor na disciplina: cria o vínculo ou troca o
// professor de uma disciplina que já existe. Usado pela importação, em que
// cada linha diz quem dá cada disciplina.
func (c *Class) SetTeacher(teacherID, subject string, now time.Time) error {
	for i, a := range c.Teachers {
		if sameSubject(a.Subject, subject) {
			if strings.TrimSpace(teacherID) == "" {
				return lessonplan.Invalid("informe o professor", lessonplan.FieldError{Field: "teacher_id", Reason: "required"})
			}
			c.Teachers[i].TeacherID = strings.TrimSpace(teacherID)
			c.UpdatedAt = now
			return nil
		}
	}
	return c.Assign(teacherID, subject, now)
}

// RenameSubject troca o nome de uma disciplina, mantendo o professor.
func (c *Class) RenameSubject(from, to string, now time.Time) error {
	to = strings.TrimSpace(to)
	if utf8.RuneCountInString(to) > maxNameLen {
		return lessonplan.Invalid("disciplina muito longa", lessonplan.FieldError{Field: "subject", Reason: "too_long"})
	}
	idx := -1
	for i, a := range c.Teachers {
		if sameSubject(a.Subject, from) {
			idx = i
		} else if sameSubject(a.Subject, to) {
			return lessonplan.Conflict("esta disciplina já existe nesta turma")
		}
	}
	if idx < 0 {
		return lessonplan.NotFound("disciplina não encontrada nesta turma")
	}
	c.Teachers[idx].Subject = to
	c.UpdatedAt = now
	return nil
}

// Unassign tira a disciplina da turma.
func (c *Class) Unassign(subject string, now time.Time) error {
	for i, a := range c.Teachers {
		if sameSubject(a.Subject, subject) {
			c.Teachers = append(c.Teachers[:i], c.Teachers[i+1:]...)
			c.UpdatedAt = now
			return nil
		}
	}
	return lessonplan.NotFound("disciplina não encontrada nesta turma")
}

// ResolveSubject acha a disciplina da turma a que o ator se refere (F1-02).
// Com subject vazio, vale a única disciplina do professor na turma, ou a única
// da turma; havendo mais de uma, é preciso informar. Devolve o nome como está
// no vínculo (a grafia da turma, não a do pedido).
func (c *Class) ResolveSubject(actor lessonplan.Actor, subject string) (string, error) {
	subject = strings.TrimSpace(subject)
	if subject != "" {
		for _, a := range c.Teachers {
			if sameSubject(a.Subject, subject) {
				return a.Subject, nil
			}
		}
		return "", lessonplan.Invalid("disciplina não encontrada nesta turma", lessonplan.FieldError{Field: "subject", Reason: "not_in_class"})
	}
	if own := c.SubjectsOf(actor.UserID); len(own) == 1 {
		return own[0], nil
	}
	if len(c.Teachers) == 1 {
		return c.Teachers[0].Subject, nil
	}
	if len(c.Teachers) == 0 {
		return "", lessonplan.Conflict("a turma não tem disciplina com professor")
	}
	return "", lessonplan.Invalid("informe a disciplina", lessonplan.FieldError{Field: "subject", Reason: "required"})
}

// Teaches diz se o usuário dá a disciplina na turma.
func (c *Class) Teaches(userID, subject string) bool {
	for _, a := range c.Teachers {
		if a.TeacherID == userID && sameSubject(a.Subject, subject) {
			return true
		}
	}
	return false
}

// CanManage indica se o ator pode alterar a turma: um professor da turma ou a
// administração da escola (matriz em domain/access), no mesmo tenant.
func (c *Class) CanManage(actor lessonplan.Actor) bool {
	return c != nil && c.TenantID == actor.TenantID && access.AllowsFor(actor, access.Class, access.Manage, c.HasTeacher(actor.UserID))
}

// IsActive diz se a turma está em andamento.
func (c *Class) IsActive() bool { return c != nil && c.Status.Effective() == StatusActive }

// SetStatus muda a situação. Ativa ↔ encerrada ↔ arquivada; arquivar uma
// turma ativa passa por encerrar (a mesma regra de leitura), então é aceito.
func (c *Class) SetStatus(next Status, now time.Time) error {
	switch next {
	case StatusActive, StatusEnded, StatusArchived:
	default:
		return lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "use_active_ended_or_archived"})
	}
	if c.Status.Effective() == next {
		return lessonplan.Conflict("a turma já está nessa situação")
	}
	c.Status = next
	c.UpdatedAt = now
	return nil
}

// EnsureActive recusa mudar uma turma encerrada ou arquivada.
func (c *Class) EnsureActive() error {
	if c.IsActive() {
		return nil
	}
	return lessonplan.Conflict("a turma está encerrada: reabra a turma para alterar chamada, alunos ou professores")
}

// CanEdit diz se o ator altera a turma em si: nome, série, horário e alunos
// (F1-02, decisão de 2026-12-03). A administração sempre; o professor só se
// for o único professor da turma. Turma compartilhada não muda pela mão de
// um professor só: o nome e os alunos são dos colegas também.
func (c *Class) CanEdit(actor lessonplan.Actor) bool {
	if c == nil || c.TenantID != actor.TenantID {
		return false
	}
	switch access.ScopeOf(actor.Role, access.Class, access.Manage) {
	case access.Tenant:
		return true
	case access.Own:
		ids := c.TeacherIDs()
		return len(ids) == 1 && ids[0] == actor.UserID
	}
	return false
}

// CanEnroll diz se o ator matricula alunos: a coordenação (que matricula em
// qualquer turma) ou quem edita a turma.
func (c *Class) CanEnroll(actor lessonplan.Actor) bool {
	if c == nil || c.TenantID != actor.TenantID {
		return false
	}
	return (access.ScopeOf(actor.Role, access.Class, access.Enroll) == access.Tenant && actor.SeesClass(c.ID)) || c.CanEdit(actor)
}

// CanView indica se o ator pode ver a turma (professor dela, coordenador/admin ou aluno matriculado).
func (c *Class) CanView(actor lessonplan.Actor) bool {
	if c == nil || c.TenantID != actor.TenantID {
		return false
	}
	// Coordenação com turmas atribuídas só vê as suas (F1-01b): as outras
	// dão 404, como turma de outra escola.
	if access.AllowsFor(actor, access.Class, access.View, c.HasTeacher(actor.UserID)) && actor.SeesClass(c.ID) {
		return true
	}
	if lessonplan.IsStudent(actor) && c.HasStudent(actor.UserID) {
		return true
	}
	return false
}

// HasStudent informa se o aluno está matriculado na turma.
func (c *Class) HasStudent(userID string) bool {
	if c == nil {
		return false
	}
	for _, s := range c.Students {
		if s.ID == userID {
			return true
		}
	}
	return false
}

// Rename altera o nome e a série da turma. As disciplinas são os vínculos
// (Assign, SetTeacher, Unassign).
func (c *Class) Rename(name, grade string, now time.Time) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return lessonplan.Invalid("nome da turma é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return lessonplan.Invalid("nome da turma muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	c.Name = name
	c.Grade = strings.TrimSpace(grade)
	c.UpdatedAt = now
	return nil
}

// AddStudent inclui um aluno manualmente.
func (c *Class) AddStudent(id, name, email string, now time.Time) (Student, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(strings.ToLower(email))
	if name == "" {
		return Student{}, lessonplan.Invalid("nome do aluno é obrigatório",
			lessonplan.FieldError{Field: "name", Reason: "required"})
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		return Student{}, lessonplan.Invalid("nome do aluno muito longo",
			lessonplan.FieldError{Field: "name", Reason: "too_long"})
	}
	if utf8.RuneCountInString(email) > maxEmailLen {
		return Student{}, lessonplan.Invalid("e-mail muito longo",
			lessonplan.FieldError{Field: "email", Reason: "too_long"})
	}
	if email != "" && !strings.Contains(email, "@") {
		return Student{}, lessonplan.Invalid("e-mail inválido",
			lessonplan.FieldError{Field: "email", Reason: "invalid"})
	}
	for _, s := range c.Students {
		if email != "" && s.Email != "" && s.Email == email {
			return Student{}, lessonplan.Conflict("já existe um aluno com este e-mail nesta turma")
		}
	}
	st := Student{ID: id, Name: name, Email: email, CreatedAt: now}
	c.Students = append(c.Students, st)
	c.UpdatedAt = now
	return st, nil
}

// RemoveStudent remove um aluno pelo ID.
func (c *Class) RemoveStudent(studentID string, now time.Time) error {
	for i, s := range c.Students {
		if s.ID == studentID {
			c.Students = append(c.Students[:i], c.Students[i+1:]...)
			c.UpdatedAt = now
			return nil
		}
	}
	return lessonplan.NotFound("aluno não encontrado nesta turma")
}
