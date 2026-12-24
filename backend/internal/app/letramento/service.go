// Package letramento decide quais professores têm o Letramento quando o
// contrato cobre só parte deles (em geral os de Língua Portuguesa). Escolhem
// a direção, a coordenação e a administração da escola, na tela, e a equipe
// Didax, no backoffice. O limite é do contrato: só o backoffice muda.
package letramento

import (
	"context"
	"slices"
	"sort"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service guarda e consulta os professores com Letramento.
type Service struct {
	schools ports.SchoolRepository
	users   ports.UserDirectory
	classes ports.ClassRepository
	clock   sys.Clock
	audit   ports.AuditRecorder
}

// New monta o serviço.
func New(schools ports.SchoolRepository, users ports.UserDirectory, classes ports.ClassRepository, clock sys.Clock) *Service {
	if clock == nil {
		clock = sys.NewClock()
	}
	return &Service{schools: schools, users: users, classes: classes, clock: clock}
}

// WithAudit liga o histórico da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// Teacher é um professor da escola na escolha.
type Teacher struct {
	ID, Name, Email string
	// Pending: convidado que ainda não entrou.
	Pending bool
	// Portuguese: leciona Língua Portuguesa em alguma turma (sugestão).
	Portuguese bool
	Chosen     bool
}

// View é o quadro do Letramento na escola.
type View struct {
	// Enabled: a escola tem o módulo.
	Enabled bool
	// Limit 0 = todos os professores têm o Letramento.
	Limit     int
	Chosen    int
	OverLimit bool
	Teachers  []Teacher
	// WritingEnabled: a feature flag da Produção Textual está ligada e vale
	// (com o módulo contratado), SPEC-023 D-07.
	WritingEnabled bool
}

// CanManage: quem escolhe os professores na escola.
func CanManage(role lessonplan.Role) bool {
	return role == lessonplan.RoleAdmin || role == lessonplan.RoleDirector || role == lessonplan.RoleCoordinator
}

func errManage() error {
	return lessonplan.Forbidden("os professores com Letramento são escolhidos pela direção, pela coordenação ou pela administração da escola")
}

// Portuguese reconhece a disciplina com ou sem acento ("Língua Portuguesa",
// "portugues"), como o menu do app (lib/fluencyAccess.js).
func Portuguese(subject string) bool {
	return strings.Contains(strings.ToLower(domainid.FoldAccents(subject)), "portugu")
}

// View monta o quadro de uma escola.
func (s *Service) View(ctx context.Context, tenantID string) (*View, error) {
	sc, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return s.view(ctx, sc)
}

func (s *Service) view(ctx context.Context, sc *school.School) (*View, error) {
	users, err := s.users.ListUsersByTenant(ctx, sc.ID)
	if err != nil {
		return nil, err
	}
	portuguese := map[string]bool{}
	if s.classes != nil {
		classes, err := s.classes.ListClasses(ctx, sc.ID, "")
		if err != nil {
			return nil, err
		}
		for _, c := range classes {
			for _, a := range c.Teachers {
				if Portuguese(a.Subject) {
					portuguese[a.TeacherID] = true
				}
			}
		}
	}
	v := &View{Enabled: sc.HasLetramento(), Limit: sc.FluencyLimit, Chosen: len(sc.FluencyTeachers), OverLimit: sc.FluencyOverLimit(), WritingEnabled: sc.LiteracyWritingOn()}
	for _, u := range users {
		if u.Role != lessonplan.RoleProfessor || u.Status == domainid.StatusDisabled {
			continue
		}
		v.Teachers = append(v.Teachers, Teacher{
			ID: u.ID, Name: u.Name, Email: u.Email, Pending: u.Status == domainid.StatusPending,
			Portuguese: portuguese[u.ID], Chosen: slices.Contains(sc.FluencyTeachers, u.ID),
		})
	}
	// Escolhidos primeiro, depois quem dá Português, depois por nome.
	sort.SliceStable(v.Teachers, func(i, j int) bool {
		a, b := v.Teachers[i], v.Teachers[j]
		if a.Chosen != b.Chosen {
			return a.Chosen
		}
		if a.Portuguese != b.Portuguese {
			return a.Portuguese
		}
		return strings.ToLower(domainid.FoldAccents(a.Name)) < strings.ToLower(domainid.FoldAccents(b.Name))
	})
	return v, nil
}

// SetTeachers troca os professores com Letramento de uma escola. Só aceita
// professores ativos ou convidados da própria escola. Devolve o quadro novo e
// os nomes antes e depois, para a auditoria de quem chamou.
func (s *Service) SetTeachers(ctx context.Context, tenantID string, ids []string) (*View, []string, []string, error) {
	sc, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return nil, nil, nil, err
	}
	if !sc.HasLetramento() {
		return nil, nil, nil, lessonplan.Conflict("a escola não tem o Letramento")
	}
	users, err := s.users.ListUsersByTenant(ctx, tenantID)
	if err != nil {
		return nil, nil, nil, err
	}
	names := map[string]string{}
	for _, u := range users {
		if u.Role == lessonplan.RoleProfessor && u.Status != domainid.StatusDisabled {
			names[u.ID] = u.Name
		}
	}
	for _, id := range ids {
		if _, ok := names[id]; !ok {
			return nil, nil, nil, lessonplan.Invalid("escolha só professores ativos desta escola",
				lessonplan.FieldError{Field: "teacher_ids", Reason: "invalid"})
		}
	}
	before := nameList(sc.FluencyTeachers, names)
	if err := sc.SetFluencyTeachers(ids); err != nil {
		return nil, nil, nil, err
	}
	sc.UpdatedAt = s.clock.Now()
	if err := s.schools.UpdateSchool(ctx, sc); err != nil {
		return nil, nil, nil, err
	}
	v, err := s.view(ctx, sc)
	return v, before, nameList(sc.FluencyTeachers, names), err
}

func nameList(ids []string, names map[string]string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		n := names[id]
		if n == "" {
			n = "Professor desativado"
		}
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ViewFor é o quadro para a direção, a coordenação ou a administração.
func (s *Service) ViewFor(ctx context.Context, actor lessonplan.Actor) (*View, error) {
	if !CanManage(actor.Role) {
		return nil, errManage()
	}
	return s.View(ctx, actor.TenantID)
}

// SetFor troca os professores pela escola, com registro no histórico.
func (s *Service) SetFor(ctx context.Context, actor lessonplan.Actor, ids []string) (*View, error) {
	if !CanManage(actor.Role) {
		return nil, errManage()
	}
	v, before, after, err := s.SetTeachers(ctx, actor.TenantID, ids)
	if err != nil {
		return nil, err
	}
	if s.audit != nil && strings.Join(before, "|") != strings.Join(after, "|") {
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.FluencyTeachers, Target: "school:" + actor.TenantID,
			TargetLabel: "Professores com Letramento", Changes: []audit.Change{{Field: "professores", Before: strings.Join(before, ", "), After: strings.Join(after, ", ")}}})
	}
	return v, nil
}

// Access é o que o próprio usuário vê: se a escola limita e se ele tem.
type Access struct {
	Restricted bool
	Allowed    bool
}

// AccessFor diz se o usuário cria e publica tarefas de Letramento. Quem não
// é professor só consulta, como antes.
func (s *Service) AccessFor(ctx context.Context, actor lessonplan.Actor) (Access, error) {
	sc, err := s.schools.FindSchool(ctx, actor.TenantID)
	if err != nil {
		return Access{}, err
	}
	return Access{Restricted: sc.FluencyRestricted(), Allowed: actor.Role != lessonplan.RoleProfessor || actor.RoleView() || sc.FluencyAllowed(actor.UserID)}, nil
}

// Allowed implementa o vigia das tarefas de fluência (app/fluency).
func (s *Service) Allowed(ctx context.Context, tenantID, userID string) (bool, error) {
	sc, err := s.schools.FindSchool(ctx, tenantID)
	if err != nil {
		return false, err
	}
	return lessonplan.IsRoleViewID(userID) || sc.FluencyAllowed(userID), nil
}

// ErrNotAllowed é o erro do professor fora dos escolhidos (SPEC-023 LF-04):
// 403 com código próprio, para o app mostrar o aviso do Letramento e não um
// "sem permissão" genérico.
func ErrNotAllowed() error {
	return &lessonplan.Error{Code: lessonplan.CodeLetramentoNotAllowed,
		Message: "o Letramento não foi liberado para você: peça à coordenação ou à direção"}
}

// Require é o vigia das rotas de professor do Letramento (SPEC-023 LF-04):
// com limite no contrato, só o professor escolhido passa. Aluno, coordenação,
// direção e administração não são afetados: o limite conta professores.
func (s *Service) Require(ctx context.Context, actor lessonplan.Actor) error {
	if actor.Role != lessonplan.RoleProfessor {
		return nil
	}
	ok, err := s.Allowed(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotAllowed()
	}
	return nil
}

// ErrWritingDisabled é o erro da Produção Textual com a feature flag
// desligada para a escola (SPEC-023 D-07).
func ErrWritingDisabled() error {
	return &lessonplan.Error{Code: lessonplan.CodeLiteracyWritingDisabled,
		Message: "a Produção Textual ainda não foi liberada para a sua escola"}
}

// RequireWriting é a porta das rotas da Produção Textual: a flag da escola
// tem de estar ligada (e o módulo contratado, LiteracyWritingOn) e, para o
// professor, vale o limite de professores do contrato (Require).
func (s *Service) RequireWriting(ctx context.Context, actor lessonplan.Actor) error {
	sc, err := s.schools.FindSchool(ctx, actor.TenantID)
	if err != nil {
		return err
	}
	if !sc.LiteracyWritingOn() {
		return ErrWritingDisabled()
	}
	if actor.Role == lessonplan.RoleProfessor && !actor.RoleView() && !sc.FluencyAllowed(actor.UserID) {
		return ErrNotAllowed()
	}
	return nil
}
