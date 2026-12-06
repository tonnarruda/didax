// Package guardians é o portal dos responsáveis (F4-02, PRD §9.1): a
// administração liga o portal, escolhe o que ele mostra e vincula cada
// responsável a um aluno; o responsável vê só os alunos vinculados.
//
// Regras da revisão de LGPD (specs/019-evolucao-prd/lgpd-portal-responsaveis.md):
//   - tudo começa desligado, e cada seção é ligada à parte;
//   - o vínculo é conferido a cada requisição: revogado deixa de valer na hora;
//   - o responsável lê pelo mesmo caminho do aluno (o mesmo serviço, com um
//     ator de aluno montado depois da conferência), então nunca vê mais do
//     que o próprio aluno: só o publicado para ele, só o período fechado do
//     boletim, só a correção concluída;
//   - observação, diagnóstico, intervenção, devolutiva e respostas nunca
//     vão para o portal.
package guardians

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/gradebook"
	appidentity "github.com/tonnarruda/didax/backend/internal/app/identity"
	appterms "github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/guardian"
	domainid "github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Users é o que o portal lê do diretório.
type Users interface {
	FindUserByEmail(ctx context.Context, email string) (*domainid.User, error)
	FindUserByID(ctx context.Context, id string) (*domainid.User, error)
}

// Accounts cria a conta pendente do responsável e emite o convite.
type Accounts interface {
	CreatePendingUser(ctx context.Context, u domainid.User) (*domainid.User, error)
	IssueInvite(ctx context.Context, userID string, ttl time.Duration) (*appidentity.IssuedInvite, error)
}

// ReportCards é o boletim do aluno (SPEC-017).
type ReportCards interface {
	StudentReport(ctx context.Context, actor lessonplan.Actor, year int) (*gradebook.ReportCard, error)
}

// Assessments lista as avaliações visíveis ao ator (o aluno: as publicadas para ele).
type Assessments interface {
	List(ctx context.Context, actor lessonplan.Actor, filter ports.AssessmentFilter) ([]*assessment.Assessment, error)
}

// Submissions lista as correções visíveis ao ator (o aluno: as dele).
type Submissions interface {
	List(ctx context.Context, actor lessonplan.Actor, filter ports.CorrectionFilter) ([]*correction.Submission, error)
}

// Terms é o ano letivo da escola: os períodos (bimestres) que separam as notas.
type Terms interface {
	ForTenant(ctx context.Context, tenantID string, year int) (*term.Term, error)
}

// Service é o portal dos responsáveis.
type Service struct {
	repo        ports.GuardianRepository
	classes     ports.ClassRepository
	users       Users
	accounts    Accounts
	reports     ReportCards
	assessments Assessments
	submissions Submissions
	terms       Terms
	audit       ports.AuditRecorder
	clock       sys.Clock
	ids         sys.IDGen
}

// New monta o serviço.
func New(repo ports.GuardianRepository, classes ports.ClassRepository, users Users, accounts Accounts, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, classes: classes, users: users, accounts: accounts, clock: clock, ids: ids}
}

// WithReaders liga o que o portal mostra.
func (s *Service) WithReaders(r ReportCards, a Assessments, sub Submissions) *Service {
	s.reports, s.assessments, s.submissions = r, a, sub
	return s
}

// WithTerms liga o ano letivo da escola. Sem ele, valem os 4 bimestres padrão.
func (s *Service) WithTerms(t Terms) *Service {
	s.terms = t
	return s
}

// WithAudit liga o histórico da escola.
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// ------------------------------------------------------------ administração --

// SettingsView é o que a escola libera, com os nomes das seções.
type SettingsView struct {
	Enabled    bool `json:"enabled"`
	ReportCard bool `json:"report_card"`
	Activities bool `json:"activities"`
	Grades     bool `json:"grades"`
	// UpdatedAt é nulo enquanto a escola nunca salvou (portal no padrão).
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// LinkView é um vínculo na tela da administração.
type LinkView struct {
	ID             string     `json:"id"`
	GuardianID     string     `json:"guardian_id"`
	GuardianName   string     `json:"guardian_name"`
	GuardianLogin  string     `json:"guardian_login"`
	GuardianAccess string     `json:"guardian_access"` // pending, active, disabled
	StudentID      string     `json:"student_id"`
	StudentName    string     `json:"student_name"`
	ClassID        string     `json:"class_id"`
	ClassName      string     `json:"class_name"`
	Relationship   string     `json:"relationship"`
	RelationLabel  string     `json:"relationship_label"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
}

// AdminView é a tela de configuração do portal.
type AdminView struct {
	Settings SettingsView `json:"settings"`
	Links    []LinkView   `json:"links"`
}

func (s *Service) requireAdmin(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Guardians, access.Manage) {
		return lessonplan.Forbidden("o portal dos responsáveis é configurado pela administração da escola")
	}
	return nil
}

func settingsView(st *guardian.Settings) SettingsView {
	v := SettingsView{Enabled: st.Enabled, ReportCard: st.ReportCard, Activities: st.Activities, Grades: st.Grades}
	if !st.UpdatedAt.IsZero() {
		at := st.UpdatedAt
		v.UpdatedAt = &at
	}
	return v
}

// Admin devolve a configuração e os vínculos da escola.
func (s *Service) Admin(ctx context.Context, actor lessonplan.Actor) (*AdminView, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	st, err := s.repo.GuardianSettings(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	links, err := s.repo.ListGuardianLinks(ctx, actor.TenantID, ports.GuardianLinkFilter{})
	if err != nil {
		return nil, err
	}
	classes, err := s.classMap(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := &AdminView{Settings: settingsView(st), Links: []LinkView{}}
	for _, l := range links {
		out.Links = append(out.Links, s.linkView(ctx, l, classes))
	}
	// Ativos primeiro; dentro de cada grupo, pelo nome do aluno.
	sort.SliceStable(out.Links, func(i, j int) bool {
		a, b := out.Links[i], out.Links[j]
		if (a.Status == string(guardian.StatusActive)) != (b.Status == string(guardian.StatusActive)) {
			return a.Status == string(guardian.StatusActive)
		}
		return a.StudentName < b.StudentName
	})
	return out, nil
}

func (s *Service) classMap(ctx context.Context, tenantID string) (map[string]*classroom.Class, error) {
	all, err := s.classes.ListClasses(ctx, tenantID, "")
	if err != nil {
		return nil, err
	}
	m := make(map[string]*classroom.Class, len(all))
	for _, c := range all {
		m[c.ID] = c
	}
	return m, nil
}

func studentName(c *classroom.Class, id string) string {
	if c == nil {
		return id
	}
	for _, st := range c.Students {
		if st.ID == id {
			return st.Name
		}
	}
	return id
}

func (s *Service) linkView(ctx context.Context, l *guardian.Link, classes map[string]*classroom.Class) LinkView {
	v := LinkView{ID: l.ID, GuardianID: l.GuardianID, StudentID: l.StudentID, ClassID: l.ClassID, Relationship: l.Relationship,
		RelationLabel: guardian.Relationships[l.Relationship], Status: string(l.Status), CreatedAt: l.CreatedAt, RevokedAt: l.RevokedAt}
	if c := classes[l.ClassID]; c != nil {
		v.ClassName = c.Name
	}
	v.StudentName = studentName(classes[l.ClassID], l.StudentID)
	if u, err := s.users.FindUserByID(ctx, l.GuardianID); err == nil {
		v.GuardianName, v.GuardianLogin = u.Name, u.Login()
		v.GuardianAccess = string(u.Status.Effective())
	}
	return v
}

// SettingsInput é o que a tela manda.
type SettingsInput struct {
	Enabled    bool `json:"enabled"`
	ReportCard bool `json:"report_card"`
	Activities bool `json:"activities"`
	Grades     bool `json:"grades"`
}

// SaveSettings grava o que a escola libera. Entra no histórico com o antes e
// o depois de cada chave que mudou.
func (s *Service) SaveSettings(ctx context.Context, actor lessonplan.Actor, in SettingsInput) (*SettingsView, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	old, err := s.repo.GuardianSettings(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	st := &guardian.Settings{TenantID: actor.TenantID, Enabled: in.Enabled, ReportCard: in.ReportCard, Activities: in.Activities,
		Grades: in.Grades, UpdatedBy: actor.UserID, UpdatedAt: s.clock.Now()}
	if err := s.repo.SaveGuardianSettings(ctx, st); err != nil {
		return nil, err
	}
	onOff := func(b bool) string {
		if b {
			return "liberado"
		}
		return "desligado"
	}
	var ch []audit.Change
	for _, c := range []struct {
		name     string
		old, new bool
	}{
		{"Portal", old.Enabled, st.Enabled}, {"Boletim", old.ReportCard, st.ReportCard},
		{"Atividades", old.Activities, st.Activities}, {"Notas", old.Grades, st.Grades},
	} {
		if c.old != c.new {
			ch = append(ch, audit.Change{Field: c.name, Before: onOff(c.old), After: onOff(c.new)})
		}
	}
	s.record(ctx, actor, audit.Entry{Action: audit.GuardianPortal, Target: "school:" + actor.TenantID, TargetLabel: "Portal dos responsáveis", Changes: ch})
	v := settingsView(st)
	return &v, nil
}

// LinkInput cria um vínculo; o responsável é achado ou criado pelo e-mail.
type LinkInput struct {
	GuardianName  string `json:"guardian_name"`
	GuardianEmail string `json:"guardian_email"`
	ClassID       string `json:"class_id"`
	StudentID     string `json:"student_id"`
	Relationship  string `json:"relationship"`
}

// Invite é o convite emitido: o token só existe nesta resposta.
type Invite struct {
	Token     string    `json:"token"`
	Login     string    `json:"login"`
	ExpiresAt time.Time `json:"expires_at"`
}

// LinkResult é o vínculo criado e, se a conta ainda não foi ativada, o convite.
type LinkResult struct {
	Link   LinkView `json:"link"`
	Invite *Invite  `json:"invite,omitempty"`
}

// CreateLink vincula um responsável a um aluno da turma. E-mail novo vira
// conta de responsável pendente, com convite; conta de responsável que já
// existe é reaproveitada, sem convite: para quem já entrou ele trocaria a
// senha, e para quem não entrou revogaria o link já enviado. E-mail de outro papel ou de outra
// escola é recusado: o mesmo login não acumula papéis.
func (s *Service) CreateLink(ctx context.Context, actor lessonplan.Actor, in LinkInput) (*LinkResult, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	email := domainid.NormalizeEmail(in.GuardianEmail)
	name := strings.TrimSpace(in.GuardianName)
	if email == "" || !strings.Contains(email, "@") {
		return nil, lessonplan.Invalid("informe o e-mail do responsável", lessonplan.FieldError{Field: "guardian_email", Reason: "required"})
	}
	c, err := s.classes.FindClassByID(ctx, actor.TenantID, strings.TrimSpace(in.ClassID))
	if err != nil {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	studentID := strings.TrimSpace(in.StudentID)
	if !c.HasStudent(studentID) || c.IsAnonymized(studentID) {
		return nil, lessonplan.NotFound("aluno não encontrado nesta turma")
	}

	var u *domainid.User
	created := false
	existing, err := s.users.FindUserByEmail(ctx, email)
	switch {
	case err == nil:
		if existing.TenantID != actor.TenantID {
			return nil, lessonplan.Invalid("este e-mail já é de outra conta do Didax: use outro e-mail",
				lessonplan.FieldError{Field: "guardian_email", Reason: "taken"})
		}
		if existing.Role != lessonplan.RoleGuardian {
			return nil, lessonplan.Invalid("este e-mail já é de um usuário da escola com outro papel: o responsável precisa de outro e-mail",
				lessonplan.FieldError{Field: "guardian_email", Reason: "other_role"})
		}
		if existing.Status.Effective() == domainid.StatusDisabled {
			return nil, lessonplan.Invalid("a conta deste responsável está desativada",
				lessonplan.FieldError{Field: "guardian_email", Reason: "disabled"})
		}
		u = existing
	case lessonplan.CodeOf(err) == lessonplan.CodeNotFound:
		if name == "" {
			return nil, lessonplan.Invalid("informe o nome do responsável", lessonplan.FieldError{Field: "guardian_name", Reason: "required"})
		}
		nu, err := s.accounts.CreatePendingUser(ctx, domainid.User{Name: name, Email: email, Role: lessonplan.RoleGuardian, TenantID: actor.TenantID})
		if err != nil {
			return nil, err
		}
		u, created = nu, true
	default:
		return nil, err
	}

	links, err := s.repo.ListGuardianLinks(ctx, actor.TenantID, ports.GuardianLinkFilter{GuardianID: u.ID, StudentID: studentID})
	if err != nil {
		return nil, err
	}
	for _, l := range links {
		if l.Active() {
			return nil, lessonplan.Conflict("este responsável já está vinculado a este aluno")
		}
	}
	l, err := guardian.NewLink(s.ids.NewID("gdn"), actor.TenantID, u.ID, studentID, c.ID, in.Relationship, actor.UserID, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertGuardianLink(ctx, l); err != nil {
		return nil, err
	}
	out := &LinkResult{Link: s.linkView(ctx, l, map[string]*classroom.Class{c.ID: c})}
	// Convite só para a conta recém-criada. Emitir de novo para uma conta
	// pendente revogaria o link que a escola já mandou (achado ao escrever o
	// TC-02): para reenviar, há o "novo convite" (ReissueInvite).
	if created {
		inv, err := s.accounts.IssueInvite(ctx, u.ID, 0)
		if err != nil {
			return nil, err
		}
		out.Invite = &Invite{Token: inv.Token, Login: inv.User.Login(), ExpiresAt: inv.ExpiresAt}
	}
	sname := studentName(c, studentID)
	s.record(ctx, actor, audit.Entry{Action: audit.GuardianLink, ClassIDs: []string{c.ID}, Target: "student:" + studentID,
		TargetLabel: sname + " · " + c.Name,
		Changes:     []audit.Change{{Field: "Responsável", After: u.Name + " (" + guardian.Relationships[l.Relationship] + ")"}}})
	return out, nil
}

// RevokeLink encerra o vínculo: vale na próxima requisição do responsável.
func (s *Service) RevokeLink(ctx context.Context, actor lessonplan.Actor, id string) (*LinkView, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	l, err := s.repo.FindGuardianLink(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if err := l.Revoke(actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateGuardianLink(ctx, l); err != nil {
		return nil, err
	}
	classes, err := s.classMap(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	v := s.linkView(ctx, l, classes)
	s.record(ctx, actor, audit.Entry{Action: audit.GuardianRevoke, ClassIDs: []string{l.ClassID}, Target: "student:" + l.StudentID,
		TargetLabel: v.StudentName + " · " + v.ClassName,
		Changes:     []audit.Change{{Field: "Responsável", Before: v.GuardianName + " (" + v.RelationLabel + ")"}}})
	return &v, nil
}

// ReissueInvite emite outro convite para o responsável que ainda não ativou.
func (s *Service) ReissueInvite(ctx context.Context, actor lessonplan.Actor, linkID string) (*Invite, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	l, err := s.repo.FindGuardianLink(ctx, actor.TenantID, linkID)
	if err != nil {
		return nil, err
	}
	if !l.Active() {
		return nil, lessonplan.Conflict("vínculo revogado")
	}
	u, err := s.users.FindUserByID(ctx, l.GuardianID)
	if err != nil {
		return nil, err
	}
	if u.Status.Effective() != domainid.StatusPending {
		return nil, lessonplan.Conflict("o responsável já ativou o acesso")
	}
	inv, err := s.accounts.IssueInvite(ctx, u.ID, 0)
	if err != nil {
		return nil, err
	}
	return &Invite{Token: inv.Token, Login: inv.User.Login(), ExpiresAt: inv.ExpiresAt}, nil
}

func (s *Service) record(ctx context.Context, actor lessonplan.Actor, e audit.Entry) {
	if s.audit != nil {
		s.audit.Record(ctx, actor, e)
	}
}

// --------------------------------------------------------------- responsável --

// PortalStudent é um aluno vinculado.
type PortalStudent struct {
	StudentID     string `json:"student_id"`
	StudentName   string `json:"student_name"`
	ClassName     string `json:"class_name"`
	RelationLabel string `json:"relationship_label"`
}

// PortalView é a tela inicial do responsável.
type PortalView struct {
	Enabled  bool            `json:"enabled"`
	Sections []string        `json:"sections"`
	Students []PortalStudent `json:"students"`
}

func (s *Service) requireGuardian(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if actor.Role != lessonplan.RoleGuardian {
		return lessonplan.Forbidden("o portal é dos responsáveis")
	}
	return nil
}

// activeStudents são os alunos com vínculo ativo, ainda na turma do vínculo
// e não anonimizados.
func (s *Service) activeStudents(ctx context.Context, actor lessonplan.Actor) ([]PortalStudent, map[string]*classroom.Class, error) {
	links, err := s.repo.ListGuardianLinks(ctx, actor.TenantID, ports.GuardianLinkFilter{GuardianID: actor.UserID})
	if err != nil {
		return nil, nil, err
	}
	out := []PortalStudent{}
	classOf := map[string]*classroom.Class{}
	for _, l := range links {
		if !l.Active() {
			continue
		}
		if _, seen := classOf[l.StudentID]; seen {
			continue
		}
		c, err := s.classes.FindClassByID(ctx, actor.TenantID, l.ClassID)
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				continue
			}
			return nil, nil, err
		}
		if !c.HasStudent(l.StudentID) || c.IsAnonymized(l.StudentID) {
			continue
		}
		classOf[l.StudentID] = c
		out = append(out, PortalStudent{StudentID: l.StudentID, StudentName: studentName(c, l.StudentID), ClassName: c.Name,
			RelationLabel: guardian.Relationships[l.Relationship]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StudentName < out[j].StudentName })
	return out, classOf, nil
}

// Portal devolve os alunos vinculados e as seções liberadas. Com o portal
// desligado, nenhum aluno aparece.
func (s *Service) Portal(ctx context.Context, actor lessonplan.Actor) (*PortalView, error) {
	if err := s.requireGuardian(actor); err != nil {
		return nil, err
	}
	st, err := s.repo.GuardianSettings(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := &PortalView{Enabled: st.Enabled, Sections: []string{}, Students: []PortalStudent{}}
	if !st.Enabled {
		return out, nil
	}
	for _, sec := range []string{guardian.SectionReportCard, guardian.SectionActivities, guardian.SectionGrades} {
		if st.Section(sec) {
			out.Sections = append(out.Sections, sec)
		}
	}
	students, _, err := s.activeStudents(ctx, actor)
	if err != nil {
		return nil, err
	}
	out.Students = students
	return out, nil
}

// studentActor confere portal, seção e vínculo, e devolve o ator do aluno
// para ler pelo caminho dele. Aluno sem vínculo ativo é "não encontrado":
// não diz se o aluno existe.
func (s *Service) studentActor(ctx context.Context, actor lessonplan.Actor, studentID, section string) (lessonplan.Actor, *classroom.Class, error) {
	if err := s.requireGuardian(actor); err != nil {
		return lessonplan.Actor{}, nil, err
	}
	st, err := s.repo.GuardianSettings(ctx, actor.TenantID)
	if err != nil {
		return lessonplan.Actor{}, nil, err
	}
	if !st.Section(section) {
		return lessonplan.Actor{}, nil, lessonplan.Forbidden("a escola não liberou esta parte do portal")
	}
	students, classOf, err := s.activeStudents(ctx, actor)
	if err != nil {
		return lessonplan.Actor{}, nil, err
	}
	for _, p := range students {
		if p.StudentID == strings.TrimSpace(studentID) {
			enrolled, err := s.enrolledClassIDs(ctx, actor.TenantID, p.StudentID)
			if err != nil {
				return lessonplan.Actor{}, nil, err
			}
			return lessonplan.Actor{UserID: p.StudentID, Name: p.StudentName, Role: lessonplan.RoleStudent,
				TenantID: actor.TenantID, ClassIDs: enrolled}, classOf[p.StudentID], nil
		}
	}
	return lessonplan.Actor{}, nil, lessonplan.NotFound("aluno não encontrado")
}

func (s *Service) enrolledClassIDs(ctx context.Context, tenantID, studentID string) ([]string, error) {
	all, err := s.classes.ListClasses(ctx, tenantID, "")
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, c := range all {
		if c.HasStudent(studentID) {
			out = append(out, c.ID)
		}
	}
	return out, nil
}

// ReportCard é o boletim do aluno: o mesmo que ele vê.
func (s *Service) ReportCard(ctx context.Context, actor lessonplan.Actor, studentID string, year int) (*gradebook.ReportCard, error) {
	sa, _, err := s.studentActor(ctx, actor, studentID, guardian.SectionReportCard)
	if err != nil {
		return nil, err
	}
	if s.reports == nil {
		return nil, lessonplan.Internal("boletim indisponível", nil)
	}
	return s.reports.StudentReport(ctx, sa, year)
}

// Activity é uma atividade publicada para o aluno, sem enunciado nem gabarito.
type Activity struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`
	Subject   string `json:"subject"`
	ClassName string `json:"class_name"`
	PeriodID  string `json:"period_id"`
	// Status: pendente (sem envio), entregue (enviado, sem nota) ou corrigida.
	Status string `json:"status"`
}

// Activities lista o que foi publicado para o aluno e se ele entregou.
func (s *Service) Activities(ctx context.Context, actor lessonplan.Actor, studentID string) ([]Activity, error) {
	sa, _, err := s.studentActor(ctx, actor, studentID, guardian.SectionActivities)
	if err != nil {
		return nil, err
	}
	if s.assessments == nil || s.submissions == nil {
		return nil, lessonplan.Internal("atividades indisponíveis", nil)
	}
	asms, err := s.assessments.List(ctx, sa, ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	subs, err := s.submissions.List(ctx, sa, ports.CorrectionFilter{})
	if err != nil {
		return nil, err
	}
	status := map[string]string{}
	for _, sub := range subs {
		st := "entregue"
		if sub.Status == correction.StatusGraded {
			st = "corrigida"
		}
		status[sub.AssessmentID] = st
	}
	classes, err := s.classMap(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []Activity{}
	for _, a := range asms {
		act := Activity{ID: a.ID, Title: a.Title, Kind: string(a.Kind.Effective()), Subject: a.Subject, PeriodID: a.PeriodID, Status: "pendente"}
		for _, cid := range a.ClassIDs {
			if c := classes[cid]; c != nil && c.HasStudent(sa.UserID) {
				act.ClassName = c.Name
				if subj, ok := gradebook.SubjectOf(c, a); ok {
					act.Subject = subj
				}
				break
			}
		}
		if st := status[a.ID]; st != "" {
			act.Status = st
		}
		out = append(out, act)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].PeriodID != out[j].PeriodID {
			return out[i].PeriodID > out[j].PeriodID
		}
		return out[i].Title < out[j].Title
	})
	return out, nil
}

// Grade é a nota de uma correção concluída, sem devolutiva nem respostas.
type Grade struct {
	AssessmentID string    `json:"assessment_id"`
	Title        string    `json:"title"`
	Subject      string    `json:"subject"`
	ClassName    string    `json:"class_name"`
	PeriodID     string    `json:"period_id"`
	Score        string    `json:"score"`
	GradedAt     time.Time `json:"graded_at"`
}

// GradePeriod é uma aba da seção de notas: um período letivo e quantas
// notas caem nele.
type GradePeriod struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Grades é a seção de notas separada por período: os períodos do ano letivo
// atual (com ou sem nota), os de anos anteriores que tenham nota, e o período
// de hoje.
type Grades struct {
	Periods []GradePeriod `json:"periods"`
	Current string        `json:"current"`
	Items   []Grade       `json:"items"`
}

// Grades lista as notas das correções concluídas do aluno, cada uma no seu
// período: o gravado na avaliação ou, nas antigas, o da data de criação (o
// mesmo critério do boletim).
func (s *Service) Grades(ctx context.Context, actor lessonplan.Actor, studentID string) (*Grades, error) {
	sa, _, err := s.studentActor(ctx, actor, studentID, guardian.SectionGrades)
	if err != nil {
		return nil, err
	}
	if s.assessments == nil || s.submissions == nil {
		return nil, lessonplan.Internal("notas indisponíveis", nil)
	}
	subs, err := s.submissions.List(ctx, sa, ports.CorrectionFilter{})
	if err != nil {
		return nil, err
	}
	asms, err := s.assessments.List(ctx, sa, ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	byID := map[string]*assessment.Assessment{}
	for _, a := range asms {
		byID[a.ID] = a
	}
	classes, err := s.classMap(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	today := s.clock.Now().In(appterms.Location)
	termOf := s.termCache(ctx, actor.TenantID)
	current, err := termOf(today.Year())
	if err != nil {
		return nil, err
	}
	out := &Grades{Current: current.PeriodAt(today).ID, Items: []Grade{}}
	count := map[string]int{}
	for _, sub := range subs {
		a := byID[sub.AssessmentID]
		// Só a correção concluída de uma avaliação que o aluno vê.
		if sub.Status != correction.StatusGraded || sub.Score == nil || a == nil {
			continue
		}
		pid := a.PeriodID
		if pid == "" {
			at := a.CreatedAt.In(appterms.Location)
			t, err := termOf(at.Year())
			if err != nil {
				return nil, err
			}
			pid = t.PeriodAt(at).ID
		}
		g := Grade{AssessmentID: a.ID, Title: a.Title, Subject: a.Subject, PeriodID: pid, Score: fmtScore(*sub.Score), GradedAt: sub.UpdatedAt}
		if c := classes[sub.ClassID]; c != nil {
			g.ClassName = c.Name
			if subj, ok := gradebook.SubjectOf(c, a); ok {
				g.Subject = subj
			}
		}
		count[pid]++
		out.Items = append(out.Items, g)
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].GradedAt.After(out.Items[j].GradedAt) })

	// Abas: todos os períodos do ano atual; de outros anos, só os com nota.
	seen := map[string]bool{}
	for _, p := range current.Periods {
		out.Periods = append(out.Periods, GradePeriod{ID: p.ID, Name: p.Name, Count: count[p.ID]})
		seen[p.ID] = true
	}
	for pid, n := range count {
		if seen[pid] {
			continue
		}
		name := pid
		if year, ok := term.YearOfPeriod(pid); ok {
			if t, err := termOf(year); err == nil {
				if p, ok := t.Period(pid); ok {
					name = p.Name
				}
			}
			name = fmt.Sprintf("%s de %d", name, year)
		}
		out.Periods = append(out.Periods, GradePeriod{ID: pid, Name: name, Count: n})
	}
	sort.SliceStable(out.Periods, func(i, j int) bool { return periodBefore(out.Periods[i].ID, out.Periods[j].ID) })
	return out, nil
}

// termCache lê o ano letivo da escola uma vez por ano consultado.
func (s *Service) termCache(ctx context.Context, tenantID string) func(year int) (*term.Term, error) {
	cache := map[int]*term.Term{}
	return func(year int) (*term.Term, error) {
		if t := cache[year]; t != nil {
			return t, nil
		}
		t := term.Default(tenantID, year)
		if s.terms != nil {
			var err error
			if t, err = s.terms.ForTenant(ctx, tenantID, year); err != nil {
				return nil, err
			}
		}
		cache[year] = t
		return t, nil
	}
}

// periodBefore ordena IDs "AAAA-N" por ano e posição (2026-10 não existe:
// são no máximo 6 períodos, mas a conta é numérica de qualquer forma).
func periodBefore(a, b string) bool {
	var ya, na, yb, nb int
	_, errA := fmt.Sscanf(a, "%d-%d", &ya, &na)
	_, errB := fmt.Sscanf(b, "%d-%d", &yb, &nb)
	if errA != nil || errB != nil {
		return a < b
	}
	if ya != yb {
		return ya < yb
	}
	return na < nb
}

func fmtScore(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}
