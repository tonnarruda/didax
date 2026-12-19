package backoffice

import (
	"context"
	"sort"
	"strings"
	"time"

	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// SchoolStats resume uma escola para a lista do backoffice (BO-04).
type SchoolStats struct {
	School   school.School
	Users    int
	Pending  int
	Active   int
	Disabled int
	Students int
	Classes  int
	// Teachers são os professores que ocupam vaga (SPEC-022 LP-05).
	Teachers TeacherSeats
	// Onboarding é a etapa (SPEC-024 ON-02) e StalledDays há quantos dias a
	// escola foi cadastrada sem chegar a "em uso".
	Onboarding  string
	StalledDays int
	// Billing: contrato e situação financeira (CT-06); nil sem contrato.
	Billing *SchoolBilling
}

// UserView é um usuário na tela da escola. Nunca carrega o hash da senha.
type UserView struct {
	ID        string
	Name      string
	Role      lessonplan.Role
	Login     string
	Email     string
	Username  string
	Status    domainid.Status
	Classes   []UserClass
	CreatedAt time.Time
}

// UserClass é uma turma do usuário. A disciplina vai à parte porque o nome
// sozinho é ambíguo: a escola costuma ter uma turma por disciplina com o
// mesmo nome ("6º ano A" de Português, de Matemática...).
type UserClass struct {
	ID      string
	Name    string
	Subject string
}

// ClassView é uma turma na tela da escola.
type ClassView struct {
	ID        string
	Name      string
	Grade     string
	Subject   string
	OwnerID   string
	OwnerName string
	Students  int
}

// ListSchoolStats lista as escolas com as contagens de usuários e turmas.
func (s *Service) ListSchoolStats(ctx context.Context) ([]SchoolStats, error) {
	schools, err := s.schools.ListSchools(ctx)
	if err != nil {
		return nil, err
	}
	billing, err := s.billingBySchool(ctx)
	if err != nil {
		return nil, err
	}
	from := ""
	for _, sc := range schools {
		if d := sc.CreatedAt.In(statementZone).Format("2006-01-02"); !sc.CreatedAt.IsZero() && (from == "" || d < from) {
			from = d
		}
	}
	if from == "" {
		from = s.today()
	}
	usedAI, err := s.schoolsWithPlans(ctx, from)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	out := make([]SchoolStats, 0, len(schools))
	for _, sc := range schools {
		st := SchoolStats{School: *sc}
		users, err := s.users.ListUsersByTenant(ctx, sc.ID)
		if err != nil {
			return nil, err
		}
		st.Teachers = countTeacherSeats(users)
		for _, u := range users {
			st.Users++
			switch u.Status.Effective() {
			case domainid.StatusPending:
				st.Pending++
			case domainid.StatusActive:
				st.Active++
			case domainid.StatusDisabled:
				st.Disabled++
			}
			if u.Role == lessonplan.RoleStudent {
				st.Students++
			}
		}
		classes, err := s.classes.ListClasses(ctx, sc.ID, "")
		if err != nil {
			return nil, err
		}
		st.Classes = len(classes)
		st.Onboarding = onboardingStage(users, classes, usedAI[sc.ID])
		st.StalledDays = stalledDays(st.Onboarding, sc.CreatedAt, now)
		if b, ok := billing[sc.ID]; ok {
			st.Billing = &b
		}
		out = append(out, st)
	}
	return out, nil
}

// GetSchool devolve a escola.
func (s *Service) GetSchool(ctx context.Context, id string) (*school.School, error) {
	return s.schools.FindSchool(ctx, id)
}

// SchoolUsers lista os usuários da escola, por papel e nome.
func (s *Service) SchoolUsers(ctx context.Context, schoolID string) ([]UserView, error) {
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	users, err := s.users.ListUsersByTenant(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	classes, err := s.classes.ListClasses(ctx, schoolID, "")
	if err != nil {
		return nil, err
	}
	// As turmas de cada usuário saem das turmas, como no app: o professor vê
	// as que são dele (OwnerID) e o aluno as em que está matriculado. O
	// ClassIDs do usuário não serve: turma criada pelo professor no app não
	// entra nele, turma passada a outro professor numa reimportação não sai
	// dele, e professor listado em usuarios.csv ganha a turma só ali, sem ser
	// dono. O backoffice mostrava turma que o professor não via, e escondia a
	// que ele via.
	// Com vários professores por turma (F1-02), o professor ganha uma linha
	// por disciplina que dá; o aluno, uma por turma, com todas as disciplinas.
	byUser := map[string][]UserClass{}
	for _, c := range classes {
		for _, a := range c.Teachers {
			byUser[a.TeacherID] = append(byUser[a.TeacherID], UserClass{ID: c.ID, Name: c.Name, Subject: a.Subject})
		}
		uc := UserClass{ID: c.ID, Name: c.Name, Subject: c.SubjectLabel()}
		for _, st := range c.Students {
			if st.ID != "" && !c.HasTeacher(st.ID) {
				byUser[st.ID] = append(byUser[st.ID], uc)
			}
		}
	}
	out := make([]UserView, 0, len(users))
	for _, u := range users {
		v := UserView{
			ID: u.ID, Name: u.Name, Role: u.Role, Login: u.Login(), Email: u.Email, Username: u.Username,
			Status: u.Status.Effective(), CreatedAt: u.CreatedAt,
			Classes: byUser[u.ID],
		}
		sort.Slice(v.Classes, func(i, j int) bool {
			if v.Classes[i].Name != v.Classes[j].Name {
				return v.Classes[i].Name < v.Classes[j].Name
			}
			return v.Classes[i].Subject < v.Classes[j].Subject
		})
		out = append(out, v)
	}
	order := map[lessonplan.Role]int{lessonplan.RoleAdmin: 0, lessonplan.RoleDirector: 1, lessonplan.RoleCoordinator: 2, lessonplan.RoleProfessor: 3, lessonplan.RoleStudent: 4}
	sort.SliceStable(out, func(i, j int) bool {
		if order[out[i].Role] != order[out[j].Role] {
			return order[out[i].Role] < order[out[j].Role]
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// SchoolClasses lista as turmas da escola com professor e número de alunos.
func (s *Service) SchoolClasses(ctx context.Context, schoolID string) ([]ClassView, error) {
	if _, err := s.schools.FindSchool(ctx, schoolID); err != nil {
		return nil, err
	}
	classes, err := s.classes.ListClasses(ctx, schoolID, "")
	if err != nil {
		return nil, err
	}
	users, err := s.users.ListUsersByTenant(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	owners := map[string]string{}
	for _, u := range users {
		owners[u.ID] = u.Name
	}
	out := make([]ClassView, 0, len(classes))
	for _, c := range classes {
		v := ClassView{ID: c.ID, Name: c.Name, Grade: c.Grade, Subject: c.SubjectLabel(), Students: len(c.Students)}
		names := []string{}
		for _, id := range c.TeacherIDs() {
			if v.OwnerID == "" {
				v.OwnerID = id
			}
			if n := owners[id]; n != "" {
				names = append(names, n)
			}
		}
		v.OwnerName = strings.Join(names, ", ")
		out = append(out, v)
	}
	return out, nil
}

// UserByID devolve o usuário sem o hash (para conferir a escola na rota).
func (s *Service) UserByID(ctx context.Context, id string) (*domainid.User, error) {
	u, err := s.users.FindUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	pub := u.Public()
	return &pub, nil
}

// ListAudit lê o log de auditoria, mais recente primeiro.
func (s *Service) ListAudit(ctx context.Context, schoolID string, limit int) ([]operator.AuditEntry, error) {
	if s.audit == nil {
		return []operator.AuditEntry{}, nil
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	return s.audit.ListAudit(ctx, ports.AuditFilter{SchoolID: schoolID, Limit: limit})
}
