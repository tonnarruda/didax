// Package interventions orquestra a intervenção pedagógica (F2-08, PRD §7.3
// e §7.4): registrar, a partir do diagnóstico, o que a escola faz com um
// grupo de alunos; ligar as atividades; e acompanhar até concluir.
//
// Regras:
//   - a foto do diagnóstico (Baseline) é recalculada aqui, no servidor, com o
//     acesso de quem pede; só entram alunos em dificuldade ou hipótese;
//   - o professor registra nas turmas em que dá aula e conduz (edita, muda a
//     situação, liga atividades) as intervenções de que é responsável ou que
//     registrou; os outros professores da turma só acompanham;
//   - a coordenação acompanha e conduz no recorte dela; a direção acompanha;
//   - o histórico da escola registra cada passo, sem as anotações.
package interventions

import (
	"context"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/analytics"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Diagnoser é a lista de alunos em atenção (analytics.Service).
type Diagnoser interface {
	Attention(ctx context.Context, actor lessonplan.Actor, q analytics.AttentionQuery) (*analytics.AttentionResult, error)
	Cycle(ctx context.Context, actor lessonplan.Actor, skills bool) (*analytics.Cycle, error)
	PeriodFilter(ctx context.Context, actor lessonplan.Actor, period string) (analytics.PeriodRef, func(time.Time) bool, error)
}

// Service lê e grava intervenções.
type Service struct {
	repo        ports.InterventionRepository
	classes     ports.ClassRepository
	assessments ports.AssessmentRepository
	diag        Diagnoser
	clock       sys.Clock
	ids         sys.IDGen
	submissions ports.CorrectionRepository
	facts       ports.SkillFactReader
	names       func(context.Context, ...*classroom.Class) map[string]string
	audit       ports.AuditRecorder
	notifier    DoneNotifier
	snoozes     ports.NextStepSnoozeRepository
	// Radar: reavaliação por investigação e sugestão da IA (radar.go).
	investigations ports.InvestigationRepository
	suggestions    ports.InterventionSuggestionRepository
	ai             ports.InterventionAI
	catalog        ports.SkillCatalog
}

// New monta o serviço.
func New(repo ports.InterventionRepository, classes ports.ClassRepository, assessments ports.AssessmentRepository,
	diag Diagnoser, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, classes: classes, assessments: assessments, diag: diag, clock: clock, ids: ids}
}

// WithSubmissions liga a contagem de envios das atividades.
func (s *Service) WithSubmissions(r ports.CorrectionRepository) *Service {
	s.submissions = r
	return s
}

// WithFacts liga a leitura das notas por habilidade, de onde sai o "depois"
// da comparação (F2-09). Sem ela, não há comparação.
func (s *Service) WithFacts(r ports.SkillFactReader) *Service {
	s.facts = r
	return s
}

// WithTeacherNames liga os nomes dos professores (responsável).
func (s *Service) WithTeacherNames(f func(context.Context, ...*classroom.Class) map[string]string) *Service {
	s.names = f
	return s
}

// WithAudit liga o histórico de alterações da escola (F0-06).
// DoneNotifier recebe a intervenção concluída (F4-01: aviso para a
// coordenação e para quem registrou).
type DoneNotifier interface {
	InterventionDone(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, class *classroom.Class) error
}

// WithNotifier liga o aviso de intervenção concluída.
func (s *Service) WithNotifier(n DoneNotifier) *Service {
	s.notifier = n
	return s
}

func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// BaselineInput é o recorte do diagnóstico.
type BaselineInput struct {
	ClassID string
	// Subject vazio vale quando o ator dá uma disciplina só na turma.
	Subject    string
	Period     string
	SkillCodes []string
}

// Baseline recalcula o diagnóstico da turma com o acesso do ator e devolve a
// foto das habilidades pedidas, a turma e a descrição de cada habilidade.
// Habilidade sem ninguém da turma em dificuldade ou hipótese é recusada.
func (s *Service) Baseline(ctx context.Context, actor lessonplan.Actor, in BaselineInput) (*diagnosis.Snapshot, *classroom.Class, map[string]string, error) {
	if err := actor.Validate(); err != nil {
		return nil, nil, nil, err
	}
	classID := strings.TrimSpace(in.ClassID)
	if classID == "" {
		return nil, nil, nil, lessonplan.Invalid("escolha a turma", lessonplan.FieldError{Field: "class_id", Reason: "required"})
	}
	skills := normalizeCodes(in.SkillCodes)
	if len(skills) == 0 || len(skills) > intervention.MaxSkills {
		return nil, nil, nil, lessonplan.Invalid("escolha de 1 a 3 habilidades", lessonplan.FieldError{Field: "skill_codes", Reason: "invalid"})
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, classID)
	if err != nil {
		return nil, nil, nil, err
	}
	subject, err := pickSubject(class.Subjects(), class.SubjectsTaughtBy(actor), strings.TrimSpace(in.Subject))
	if err != nil {
		return nil, nil, nil, err
	}
	// Com o acesso de quem pede: professor que não dá aula na turma não acha
	// nada (e cai em "não encontrado" no recorte).
	att, err := s.diag.Attention(ctx, actor, analytics.AttentionQuery{DiagnosisQuery: analytics.DiagnosisQuery{
		Period: in.Period, ClassID: class.ID, Subject: subject,
	}})
	if err != nil {
		return nil, nil, nil, err
	}
	snap := &diagnosis.Snapshot{ClassID: class.ID, Subject: subject, Period: att.Period.ID, SkillCodes: skills,
		Criteria: att.Criteria, DiagnosedAt: att.UpdatedAt}
	desc := map[string]string{}
	for _, code := range skills {
		count := 0
		for _, g := range att.Groups {
			if g.SkillCode != code {
				continue
			}
			desc[code] = g.Description
			for _, st := range g.Students {
				if st.ClassID != class.ID {
					continue
				}
				count++
				snap.Students = append(snap.Students, diagnosis.SnapshotStudent{
					StudentID: st.StudentID, SkillCode: code, Status: st.Status, Confidence: st.Confidence,
					Percent: st.Percent, Questions: st.Questions, Assessments: st.Assessments, Points: st.Points, Max: st.Max,
				})
			}
		}
		if count == 0 {
			return nil, nil, nil, lessonplan.Invalid("nenhum aluno da turma em dificuldade ou hipótese em "+code,
				lessonplan.FieldError{Field: "skill_codes", Reason: "not_flagged"})
		}
	}
	return snap, class, desc, nil
}

// NewID reserva o ID de uma intervenção (a recuperação grava a atividade
// já ligada a ele, antes de abrir a intervenção).
func (s *Service) NewID() string { return s.ids.NewID("itv") }

// CreateInput é o pedido de registro.
type CreateInput struct {
	BaselineInput
	// StudentIDs vazio são todos os sinalizados.
	StudentIDs []string
	Title      string
	Notes      string
	// ResponsibleID vazio é quem registra. O professor só se põe como
	// responsável; a coordenação escolhe um professor da turma.
	ResponsibleID string
	// Plan é o plano (Radar 4.1); SuggestionID, a sugestão da IA de que partiu.
	Plan         *intervention.Plan
	SuggestionID string
}

// Create registra a intervenção a partir do diagnóstico.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*intervention.Intervention, error) {
	if err := s.canCreate(actor); err != nil {
		return nil, err
	}
	snap, class, _, err := s.Baseline(ctx, actor, in.BaselineInput)
	if err != nil {
		return nil, err
	}
	return s.Open(ctx, actor, OpenInput{ID: s.NewID(), Baseline: snap, Class: class, StudentIDs: in.StudentIDs,
		Title: in.Title, Notes: in.Notes, ResponsibleID: in.ResponsibleID, Plan: in.Plan, SuggestionID: in.SuggestionID})
}

// OpenInput abre a intervenção com uma foto já calculada (Create, ou a
// recuperação da F2-07, que já gerou a atividade).
type OpenInput struct {
	ID            string
	Baseline      *diagnosis.Snapshot
	Class         *classroom.Class
	StudentIDs    []string
	Title         string
	Notes         string
	ResponsibleID string
	ActivityID    string
	Plan          *intervention.Plan
	SuggestionID  string
}

// Open grava a intervenção. O chamador já recalculou a foto com o acesso do
// ator (Baseline).
func (s *Service) Open(ctx context.Context, actor lessonplan.Actor, in OpenInput) (*intervention.Intervention, error) {
	if err := s.canCreate(actor); err != nil {
		return nil, err
	}
	if in.Class == nil || !s.manageClass(actor, in.Class) {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	students := in.StudentIDs
	if len(students) == 0 {
		students = in.Baseline.StudentIDs()
	}
	respID, respName, err := s.responsible(ctx, actor, in.Class, strings.TrimSpace(in.ResponsibleID))
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	it, err := intervention.New(in.ID, actor.TenantID, in.Baseline, students, in.Title, in.Notes, respID, respName, actor.UserID, now)
	if err != nil {
		return nil, err
	}
	if in.ActivityID != "" {
		if err := it.AddActivity(in.ActivityID, now); err != nil {
			return nil, err
		}
	}
	sug, err := s.applyPlan(ctx, actor, it, in.Plan, in.SuggestionID, now)
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertIntervention(ctx, it); err != nil {
		return nil, err
	}
	s.saveDecision(ctx, sug)
	s.record(ctx, actor, audit.InterventionCreate, it, nil)
	return it, nil
}

// ForActivity devolve a intervenção em andamento que o ator conduz, para
// ligar uma atividade nova (a recuperação da F2-07).
func (s *Service) ForActivity(ctx context.Context, actor lessonplan.Actor, id string) (*intervention.Intervention, *classroom.Class, error) {
	it, class, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, nil, err
	}
	if !s.canManage(actor, it, class) {
		return nil, nil, lessonplan.Forbidden("só o responsável, quem registrou e a coordenação conduzem a intervenção")
	}
	if !it.IsActive() {
		return nil, nil, lessonplan.Invalid("a intervenção não está em andamento", lessonplan.FieldError{Field: "intervention_id", Reason: "not_active"})
	}
	return it, class, nil
}

// AttachGenerated liga à intervenção a atividade que a recuperação acabou de
// gerar (já gravada com o InterventionID).
func (s *Service) AttachGenerated(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, activityID, title string) error {
	if err := it.AddActivity(activityID, s.clock.Now()); err != nil {
		return err
	}
	if err := s.repo.UpdateIntervention(ctx, it); err != nil {
		return err
	}
	// O histórico mostra o título, como na atividade ligada à mão.
	s.record(ctx, actor, audit.InterventionActivity, it, []audit.Change{{Field: "Atividades", Before: "", After: title}})
	return nil
}

// Filter recorta a lista.
type Filter struct {
	ClassID string
	Status  intervention.Status
}

// List devolve as intervenções das turmas que o ator acompanha.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, f Filter) ([]*Detail, error) {
	if err := s.canView(actor); err != nil {
		return nil, err
	}
	if f.Status != "" && !f.Status.Valid() {
		return nil, lessonplan.Invalid("situação inválida", lessonplan.FieldError{Field: "status", Reason: "enum"})
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	byID := map[string]*classroom.Class{}
	ids := []string{}
	for _, c := range all {
		if !s.viewClass(actor, c) || (f.ClassID != "" && c.ID != f.ClassID) {
			continue
		}
		byID[c.ID] = c
		ids = append(ids, c.ID)
	}
	list, err := s.repo.ListInterventions(ctx, actor.TenantID, ports.InterventionFilter{ClassIDs: ids, Status: f.Status})
	if err != nil {
		return nil, err
	}
	out := make([]*Detail, 0, len(list))
	for _, it := range list {
		out = append(out, s.detail(ctx, actor, it, byID[it.ClassID], false))
	}
	return out, nil
}

// Get devolve a intervenção com as atividades e o andamento delas.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*Detail, error) {
	it, class, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, actor, it, class, true), nil
}

// Patch muda título, anotações ou situação. nil não muda.
type Patch struct {
	Title  *string
	Notes  *string
	Status *intervention.Status
	// Plan troca o plano; vazio apaga. SuggestionID só com Plan.
	Plan         *intervention.Plan
	SuggestionID string
}

// Update aplica a mudança.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, p Patch) (*Detail, error) {
	it, class, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !s.canManage(actor, it, class) {
		return nil, lessonplan.Forbidden("só o responsável, quem registrou e a coordenação conduzem a intervenção")
	}
	now := s.clock.Now()
	if p.Title != nil || p.Notes != nil {
		title, notes := it.Title, it.Notes
		if p.Title != nil {
			title = *p.Title
		}
		if p.Notes != nil {
			notes = *p.Notes
		}
		before := it.Title
		notesChanged := notes != it.Notes
		if err := it.SetText(title, notes, now); err != nil {
			return nil, err
		}
		var ch []audit.Change
		if before != it.Title {
			ch = append(ch, audit.Change{Field: "Título", Before: before, After: it.Title})
		}
		if notesChanged {
			ch = append(ch, audit.Change{Field: "Anotações", Before: "texto anterior", After: "texto novo"})
		}
		defer s.record(ctx, actor, audit.InterventionEdit, it, ch)
	}
	var sug *intervention.Suggestion
	if p.Plan != nil {
		before := it.Plan.Clone()
		if sug, err = s.applyPlan(ctx, actor, it, p.Plan, p.SuggestionID, now); err != nil {
			return nil, err
		}
		if !before.Equal(it.Plan) {
			defer s.record(ctx, actor, audit.InterventionEdit, it, []audit.Change{{Field: "Plano", Before: "plano anterior", After: "plano novo"}})
		}
	}
	becameDone := false
	if p.Status != nil {
		before := it.Status
		if err := it.SetStatus(*p.Status, now); err != nil {
			return nil, err
		}
		becameDone = before != it.Status && it.Status == intervention.StatusDone
		// Concluir congela o "depois" (F2-09): o resultado registrado não
		// muda se notas forem corrigidas mais tarde. Reabrir descongela.
		if before != it.Status && it.Status == intervention.StatusDone {
			final, _, err := s.after(ctx, actor, it, class, it.StudentIDs)
			if err != nil {
				return nil, err
			}
			it.Freeze(final)
		}
		if before != it.Status {
			defer s.record(ctx, actor, audit.InterventionStatus, it, []audit.Change{{Field: "Situação", Before: StatusLabel(before), After: StatusLabel(it.Status)}})
		}
	}
	if err := s.repo.UpdateIntervention(ctx, it); err != nil {
		return nil, err
	}
	s.saveDecision(ctx, sug)
	if becameDone && s.notifier != nil {
		// O aviso não desfaz a conclusão: se falhar, a intervenção segue
		// concluída e a falha vai para o log.
		if err := s.notifier.InterventionDone(ctx, actor, it, class); err != nil {
			slog.Default().WarnContext(ctx, "intervenção: aviso de conclusão falhou", slog.String("error", err.Error()))
		}
	}
	return s.detail(ctx, actor, it, class, true), nil
}

// LinkActivity liga uma avaliação já existente da turma à intervenção.
func (s *Service) LinkActivity(ctx context.Context, actor lessonplan.Actor, id, assessmentID string) (*Detail, error) {
	it, class, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !s.canManage(actor, it, class) {
		return nil, lessonplan.Forbidden("só o responsável, quem registrou e a coordenação conduzem a intervenção")
	}
	asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, strings.TrimSpace(assessmentID))
	if err != nil {
		return nil, err
	}
	// O professor liga as avaliações dele; a coordenação, as do recorte.
	if !access.AllowsOn(actor, access.Assessment, access.View, asm.OwnerID) || ((actor.Role == lessonplan.RoleProfessor) && !actor.Owns(asm.OwnerID)) {
		return nil, lessonplan.NotFound("avaliação não encontrada")
	}
	if !contains(asm.ClassIDs, it.ClassID) {
		return nil, lessonplan.Invalid("a avaliação não é da turma da intervenção", lessonplan.FieldError{Field: "assessment_id", Reason: "other_class"})
	}
	// A atividade precisa trabalhar alguma habilidade da intervenção: é com
	// ela que a reavaliação (F2-09) compara o antes e o depois.
	if !worksSkill(asm, it) {
		return nil, lessonplan.Invalid("a avaliação não tem questão das habilidades da intervenção", lessonplan.FieldError{Field: "assessment_id", Reason: "no_skill"})
	}
	if asm.InterventionID != "" && asm.InterventionID != it.ID {
		return nil, lessonplan.Invalid("a avaliação já faz parte de outra intervenção", lessonplan.FieldError{Field: "assessment_id", Reason: "taken"})
	}
	now := s.clock.Now()
	if err := it.AddActivity(asm.ID, now); err != nil {
		return nil, err
	}
	if asm.InterventionID != it.ID {
		asm.InterventionID = it.ID
		if err := s.assessments.UpdateAssessment(ctx, asm); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateIntervention(ctx, it); err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.InterventionActivity, it, []audit.Change{{Field: "Atividades", Before: "", After: asm.Title}})
	return s.detail(ctx, actor, it, class, true), nil
}

// UnlinkActivity desliga a atividade; ela continua existindo.
func (s *Service) UnlinkActivity(ctx context.Context, actor lessonplan.Actor, id, assessmentID string) (*Detail, error) {
	it, class, err := s.load(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !s.canManage(actor, it, class) {
		return nil, lessonplan.Forbidden("só o responsável, quem registrou e a coordenação conduzem a intervenção")
	}
	// Concluída ou cancelada, a lista de atividades é o registro: não muda
	// (a reavaliação da F2-09 compara com ela). Reabra para mexer.
	if !it.IsActive() {
		return nil, lessonplan.Invalid("reabra a intervenção para mudar as atividades", lessonplan.FieldError{Field: "status", Reason: "not_active"})
	}
	if !it.RemoveActivity(strings.TrimSpace(assessmentID), s.clock.Now()) {
		return nil, lessonplan.NotFound("atividade não encontrada na intervenção")
	}
	label := assessmentID
	if asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, assessmentID); err == nil {
		label = asm.Title
		if asm.InterventionID == it.ID {
			asm.InterventionID = ""
			if err := s.assessments.UpdateAssessment(ctx, asm); err != nil {
				return nil, err
			}
		}
	}
	if err := s.repo.UpdateIntervention(ctx, it); err != nil {
		return nil, err
	}
	s.record(ctx, actor, audit.InterventionActivity, it, []audit.Change{{Field: "Atividades", Before: label, After: ""}})
	return s.detail(ctx, actor, it, class, true), nil
}

// ---- leitura e acesso ----

func (s *Service) load(ctx context.Context, actor lessonplan.Actor, id string) (*intervention.Intervention, *classroom.Class, error) {
	if err := s.canView(actor); err != nil {
		return nil, nil, err
	}
	it, err := s.repo.FindInterventionByID(ctx, actor.TenantID, strings.TrimSpace(id))
	if err != nil {
		return nil, nil, err
	}
	class, err := s.classes.FindClassByID(ctx, actor.TenantID, it.ClassID)
	if err != nil || !s.viewClass(actor, class) {
		return nil, nil, lessonplan.NotFound("intervenção não encontrada")
	}
	return it, class, nil
}

func (s *Service) canView(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if access.ScopeFor(actor, access.Intervention, access.View) == access.None {
		return lessonplan.Forbidden("as intervenções são dos professores, da coordenação e da direção")
	}
	return nil
}

func (s *Service) canCreate(actor lessonplan.Actor) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if access.ScopeFor(actor, access.Intervention, access.Manage) == access.None {
		return lessonplan.Forbidden("só professores e a coordenação registram intervenções")
	}
	return nil
}

func (s *Service) viewClass(actor lessonplan.Actor, c *classroom.Class) bool {
	switch access.ScopeFor(actor, access.Intervention, access.View) {
	case access.Own:
		return c.TaughtBy(actor)
	case access.Tenant:
		return actor.SeesClass(c.ID)
	}
	return false
}

func (s *Service) manageClass(actor lessonplan.Actor, c *classroom.Class) bool {
	switch access.ScopeFor(actor, access.Intervention, access.Manage) {
	case access.Own:
		return c.TaughtBy(actor)
	case access.Tenant:
		return actor.SeesClass(c.ID)
	}
	return false
}

// canManage: a coordenação no recorte; o professor da turma que é o
// responsável ou registrou.
func (s *Service) canManage(actor lessonplan.Actor, it *intervention.Intervention, c *classroom.Class) bool {
	switch access.ScopeFor(actor, access.Intervention, access.Manage) {
	case access.Own:
		return c.TaughtBy(actor) && (it.ResponsibleID == actor.UserID || it.CreatedBy == actor.UserID)
	case access.Tenant:
		return actor.SeesClass(c.ID)
	}
	return false
}

// responsible: o professor só se põe; a coordenação escolhe um professor da
// turma ou a si mesma.
func (s *Service) responsible(ctx context.Context, actor lessonplan.Actor, c *classroom.Class, id string) (string, string, error) {
	if id == "" || id == actor.UserID {
		return actor.UserID, actor.Name, nil
	}
	if (actor.Role == lessonplan.RoleProfessor) || !c.HasTeacher(id) {
		return "", "", lessonplan.Invalid("o responsável precisa ser um professor da turma", lessonplan.FieldError{Field: "responsible_id", Reason: "invalid"})
	}
	name := id
	if s.names != nil {
		if n := s.names(ctx, c)[id]; n != "" {
			name = n
		}
	}
	return id, name, nil
}

func (s *Service) record(ctx context.Context, actor lessonplan.Actor, action string, it *intervention.Intervention, ch []audit.Change) {
	if s.audit == nil {
		return
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: []string{it.ClassID}, Target: "intervention:" + it.ID, TargetLabel: it.Title, Changes: ch})
}

// ---- resposta ----

// Detail é a intervenção para a tela.
type Detail struct {
	*intervention.Intervention
	ClassName string `json:"class_name"`
	// Students são os alunos com o nome atual (anonimizado vira o código).
	Students   []StudentRef  `json:"students"`
	Activities []ActivityRef `json:"activities"`
	Skills     []SkillRef    `json:"skills"`
	// Comparison é o antes e depois (F2-09). Concluída, vem da foto
	// congelada (Frozen); senão, calculada agora.
	Comparison *diagnosis.Comparison `json:"comparison,omitempty"`
	Frozen     bool                  `json:"frozen"`
	// ComparedAt é quando o "depois" foi calculado.
	ComparedAt *time.Time `json:"compared_at,omitempty"`
	// Baseline é a foto para a tela: sem os alunos anonimizados depois
	// (F4-03). A foto gravada (Intervention.Baseline) não muda.
	Baseline *diagnosis.Snapshot `json:"baseline"`
	// CanManage diz se o ator conduz (editar, situação, atividades).
	CanManage bool `json:"can_manage"`
}

// StudentRef é um aluno da intervenção.
type StudentRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SkillRef é uma habilidade da intervenção com o texto oficial da BNCC (vazio
// fora do catálogo).
type SkillRef struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// ActivityRef é uma atividade da intervenção e o andamento dela.
type ActivityRef struct {
	ID     string            `json:"id"`
	Title  string            `json:"title"`
	Status assessment.Status `json:"status"`
	Kind   assessment.Kind   `json:"kind"`
	// Recipients é quantos alunos recebem; Submitted, quantos enviaram.
	Recipients int  `json:"recipients"`
	Submitted  int  `json:"submitted"`
	Missing    bool `json:"missing,omitempty"`
	// ToGrade é quantos alunos da intervenção já entregaram e esperam a
	// correção; os outros da turma não entram.
	ToGrade int `json:"to_grade"`
	// EvidenceAfter e EvidenceBefore contam os alunos da intervenção com
	// nota nesta atividade corrigida depois e antes da abertura: só o
	// depois entra na comparação (F2-09).
	EvidenceAfter  int `json:"evidence_after"`
	EvidenceBefore int `json:"evidence_before"`
}

func (s *Service) detail(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, c *classroom.Class, withActivities bool) *Detail {
	d := &Detail{Intervention: it, Students: []StudentRef{}, Activities: []ActivityRef{}, Skills: []SkillRef{}}
	for _, code := range it.SkillCodes {
		ref := SkillRef{Code: code}
		if s.catalog != nil {
			if _, text, ok := s.catalog.SkillDescription(code); ok {
				ref.Description = text
			}
		}
		d.Skills = append(d.Skills, ref)
	}
	if c != nil {
		d.ClassName = c.Name
		d.CanManage = s.canManage(actor, it, c)
	}
	names := map[string]string{}
	if c != nil {
		for _, st := range c.Students {
			names[st.ID] = st.Name
		}
	}
	visible := []string{}
	for _, id := range it.StudentIDs {
		if c != nil && c.IsAnonymized(id) {
			continue
		}
		visible = append(visible, id)
		n := names[id]
		if n == "" {
			n = "Aluno fora da turma"
		}
		d.Students = append(d.Students, StudentRef{ID: id, Name: n})
	}
	sort.SliceStable(d.Students, func(i, j int) bool { return d.Students[i].Name < d.Students[j].Name })
	d.Baseline = it.Baseline.Only(visible, it.SkillCodes)
	// Antes e depois (F2-09): congelado na conclusão, ou calculado agora. A
	// lista calcula só as em andamento: sem isso, dizia "aguardando a correção"
	// com o resultado pronto.
	var final *diagnosis.Snapshot
	var evidence map[string][2]int
	switch {
	case it.Final != nil:
		final, d.Frozen = it.Final.Only(visible, it.SkillCodes), true
	case (withActivities || it.IsActive()) && s.facts != nil && c != nil:
		if f, ev, err := s.after(ctx, actor, it, c, visible); err == nil {
			final, evidence = f, ev
		}
	}
	if final != nil {
		cmp := diagnosis.Compare(d.Baseline, final)
		d.Comparison = &cmp
		t := final.DiagnosedAt
		d.ComparedAt = &t
	}
	for _, aid := range it.ActivityIDs {
		ref := ActivityRef{ID: aid}
		asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, aid)
		if err != nil || asm.Status == assessment.StatusTrashed {
			ref.Missing = true
			d.Activities = append(d.Activities, ref)
			continue
		}
		ref.Title, ref.Status, ref.Kind = asm.Title, asm.Status, asm.Kind.Effective()
		ref.Recipients = len(asm.StudentIDs)
		if ref.Recipients == 0 && c != nil {
			ref.Recipients = len(c.Students)
		}
		// Na lista, só as em andamento: a concluída mostra o resultado, não
		// as entregas.
		if s.submissions != nil && (withActivities || it.IsActive()) {
			if subs, err := s.submissions.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{AssessmentID: aid}); err == nil {
				ref.Submitted = len(subs)
				waiting := map[string]bool{}
				for _, sub := range subs {
					if sub.Status == correction.StatusPending && slices.Contains(visible, sub.StudentID) {
						waiting[sub.StudentID] = true
					}
				}
				ref.ToGrade = len(waiting)
			}
		}
		ref.EvidenceAfter, ref.EvidenceBefore = evidence[aid][0], evidence[aid][1]
		d.Activities = append(d.Activities, ref)
	}
	return d
}

// graded monta a foto do "depois" (F2-09): as notas por habilidade das
// atividades da intervenção, só dos alunos pedidos e das habilidades dela, e
// só as corrigidas depois da abertura. Atividade corrigida antes (a prova
// que já estava no diagnóstico de origem) não conta duas vezes. A régua é a
// da foto de origem. Devolve também, por atividade, quantos alunos têm nota
// depois e antes da abertura, e quando foi a última correção de cada aluno e
// habilidade.
func (s *Service) graded(ctx context.Context, actor lessonplan.Actor, it *intervention.Intervention, c *classroom.Class, students []string) (*diagnosis.Snapshot, map[string][2]int, map[string]time.Time, error) {
	last := map[string]time.Time{}
	snap := &diagnosis.Snapshot{ClassID: it.ClassID, Subject: it.Subject, SkillCodes: append([]string(nil), it.SkillCodes...),
		Students: []diagnosis.SnapshotStudent{}, DiagnosedAt: s.clock.Now().UTC()}
	if it.Baseline != nil {
		snap.Period, snap.Criteria = it.Baseline.Period, it.Baseline.Criteria
	}
	evidence := map[string][2]int{}
	if s.facts == nil || len(students) == 0 {
		return snap, evidence, last, nil
	}
	ids := []string{}
	for _, aid := range it.ActivityIDs {
		asm, err := s.assessments.FindAssessmentByID(ctx, actor.TenantID, aid)
		if err != nil || asm.Status == assessment.StatusTrashed {
			continue
		}
		ids = append(ids, aid)
	}
	if len(ids) == 0 {
		return snap, evidence, last, nil
	}
	facts, err := s.facts.ListSkillFacts(ctx, actor.TenantID, ports.SkillFactFilter{
		AssessmentIDs: ids, ClassIDs: []string{c.ID}, StudentIDs: students, SkillCodes: it.SkillCodes,
	})
	if err != nil {
		return nil, nil, nil, err
	}
	byStudent := map[string][]correction.SkillFact{}
	after, before := map[string]map[string]bool{}, map[string]map[string]bool{}
	mark := func(m map[string]map[string]bool, a, st string) {
		if m[a] == nil {
			m[a] = map[string]bool{}
		}
		m[a][st] = true
	}
	for _, f := range facts {
		if f.GradedAt.Before(it.CreatedAt) {
			mark(before, f.AssessmentID, f.StudentID)
			continue
		}
		mark(after, f.AssessmentID, f.StudentID)
		if k := f.StudentID + "|" + f.SkillCode; f.GradedAt.After(last[k]) {
			last[k] = f.GradedAt
		}
		byStudent[f.StudentID] = append(byStudent[f.StudentID], f)
	}
	for _, aid := range ids {
		evidence[aid] = [2]int{len(after[aid]), len(before[aid])}
	}
	crit := snap.Criteria.OrDefault()
	for _, st := range students {
		for _, r := range diagnosis.Summarize(byStudent[st], crit) {
			if !it.HasSkill(r.SkillCode) {
				continue
			}
			snap.Students = append(snap.Students, diagnosis.SnapshotStudent{StudentID: st, SkillCode: r.SkillCode, Status: r.Status,
				Confidence: r.Confidence, Percent: r.Percent, Questions: r.Questions, Assessments: r.Assessments, Points: r.Points, Max: r.Max})
		}
	}
	return snap, evidence, last, nil
}

// StatusLabel é a situação na língua da escola (histórico).
func StatusLabel(s intervention.Status) string {
	switch s {
	case intervention.StatusActive:
		return "Em andamento"
	case intervention.StatusDone:
		return "Concluída"
	case intervention.StatusCanceled:
		return "Cancelada"
	}
	return string(s)
}

// ---- auxiliares ----

func pickSubject(all, own []string, asked string) (string, error) {
	if asked != "" {
		if contains(all, asked) {
			return asked, nil
		}
		return "", lessonplan.Invalid("a turma não tem esta disciplina", lessonplan.FieldError{Field: "subject", Reason: "invalid"})
	}
	if len(own) == 1 {
		return own[0], nil
	}
	if len(own) == 0 && len(all) == 1 {
		return all[0], nil
	}
	return "", lessonplan.Invalid("escolha a disciplina", lessonplan.FieldError{Field: "subject", Reason: "required"})
}

func normalizeCodes(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, c := range in {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

func worksSkill(a *assessment.Assessment, it *intervention.Intervention) bool {
	for _, item := range a.Items {
		for _, c := range item.SkillCodes {
			if it.HasSkill(c) {
				return true
			}
		}
	}
	return false
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
