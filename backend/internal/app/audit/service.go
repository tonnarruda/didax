// Package audit grava e lê o histórico de alterações da escola (F0-06).
package audit

import (
	"context"
	"log/slog"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/reqid"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service grava e lê o histórico.
type Service struct {
	repo  ports.SchoolAuditLog
	clock sys.Clock
	ids   sys.IDGen
	log   *slog.Logger
}

// New cria o serviço; log pode ser nil.
func New(repo ports.SchoolAuditLog, clock sys.Clock, ids sys.IDGen, log *slog.Logger) *Service {
	return &Service{repo: repo, clock: clock, ids: ids, log: log}
}

// Record grava a alteração com o ator, a hora e o código da requisição.
// Uma alteração sem nenhum campo mudado (salvar a mesma nota) não é gravada.
// recordedWithoutChanges são as ações que entram no histórico mesmo sem
// campo alterado: o próprio ato é o registro (publicar, fechar, mudar a
// situação da turma, exportar os dados de um aluno, F4-03).
var recordedWithoutChanges = map[string]bool{
	audit.AssessmentPublic: true,
	audit.PeriodClose:      true,
	audit.ClassStatus:      true,
	audit.PrivacyExport:    true,
	// F2-05: a observação pedagógica é auditada a cada acesso.
	audit.ObservationRead:    true,
	audit.ObservationCreate:  true,
	audit.ObservationEdit:    true,
	audit.ObservationDelete:  true,
	audit.InterventionCreate: true,
	// F4-05: gerar o relatório executivo é o próprio registro.
	audit.ExecutiveReport: true,
}

func (s *Service) Record(ctx context.Context, actor lessonplan.Actor, e audit.Entry) {
	if s == nil {
		return
	}
	if len(e.Changes) == 0 && e.Reason == "" && !recordedWithoutChanges[e.Action] {
		return
	}
	e.ID = s.ids.NewID("hst")
	e.TenantID = actor.TenantID
	e.At = s.clock.Now()
	e.ActorID, e.ActorName, e.ActorRole = actor.UserID, actor.Name, string(actor.Role)
	if e.Origin == "" {
		e.Origin = audit.OriginApp
	}
	e.RequestID = reqid.FromContext(ctx)
	// Contexto próprio: a requisição pode ter sido cancelada logo depois da
	// alteração (cliente fechou a aba), e o histórico ainda tem que entrar.
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.repo.AppendSchoolAudit(wctx, e); err != nil && s.log != nil {
		s.log.ErrorContext(ctx, "auditoria da escola: falha ao gravar",
			slog.String("action", e.Action), slog.String("target", e.Target), slog.String("error", err.Error()))
	}
}

// Filter é o que a tela pede.
type Filter struct {
	// Group é o tipo de ação (chave de groups); vazio: todos.
	Group   string
	ClassID string
	Days    int
}

var groups = map[string][]string{
	"nota":       {audit.GradeSet, audit.GradeChange, audit.GradeSuggest},
	"avaliacao":  {audit.AssessmentPublic},
	"periodo":    {audit.PeriodClose, audit.PeriodReopen},
	"calendario": {audit.TermChange},
	"turma": {audit.ClassStatus, audit.CoordinatorClasses, audit.ClassRollover, audit.FluencyTeachers,
		audit.StudentCreate, audit.StudentUpdate, audit.StudentStatus, audit.StudentAccess,
		audit.EnrollmentCreate, audit.EnrollmentEnd, audit.EnrollmentMove, audit.TeacherInvite},
	// As ações sensíveis também precisam de filtro próprio: "quem leu as
	// observações deste aluno" é a pergunta típica de uma auditoria.
	"observacao":  {audit.ObservationRead, audit.ObservationCreate, audit.ObservationEdit, audit.ObservationDelete},
	"intervencao": {audit.InterventionCreate, audit.InterventionEdit, audit.InterventionStatus, audit.InterventionActivity},
	"leitura":     {audit.ReadingSampleDraw, audit.ReadingSampleCheck, audit.ReadingExport},
	"lgpd":        {audit.PrivacyExport, audit.PrivacyAnonymize, audit.PrivacyDelete},
	"responsavel": {audit.GuardianPortal, audit.GuardianLink, audit.GuardianRevoke},
	"gestao":      {audit.ExecutiveReport},
}

// maxList limita uma leitura.
const maxList = 300

// List lê o histórico da escola do ator: direção vê tudo; coordenação, as
// suas turmas (coordinatorClasses).
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, f Filter) ([]audit.Entry, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.SchoolHistory, access.View) {
		return nil, lessonplan.Forbidden("o histórico de alterações é da direção e da coordenação")
	}
	q, err := s.filter(f)
	if err != nil {
		return nil, err
	}
	if access.ScopeOf(actor.Role, access.SchoolHistory, access.View) != access.Tenant {
		q.ClassIDs = coordinatorClasses(actor)
	}
	return s.repo.ListSchoolAudit(ctx, actor.TenantID, q)
}

// ListForSchool é a leitura do suporte Didax (backoffice), sem restrição.
func (s *Service) ListForSchool(ctx context.Context, schoolID string, f Filter) ([]audit.Entry, error) {
	if schoolID == "" {
		return nil, lessonplan.Invalid("informe a escola", lessonplan.FieldError{Field: "school_id", Reason: "required"})
	}
	q, err := s.filter(f)
	if err != nil {
		return nil, err
	}
	return s.repo.ListSchoolAudit(ctx, schoolID, q)
}

func (s *Service) filter(f Filter) (ports.SchoolAuditFilter, error) {
	q := ports.SchoolAuditFilter{Limit: maxList}
	if f.Group != "" {
		actions, ok := groups[f.Group]
		if !ok {
			return q, lessonplan.Invalid("tipo de alteração inválido", lessonplan.FieldError{Field: "group", Reason: "unknown"})
		}
		q.Actions = actions
	}
	switch f.Days {
	case 0:
		f.Days = 30
	case 7, 30, 90, 365:
	default:
		return q, lessonplan.Invalid("janela inválida", lessonplan.FieldError{Field: "days", Reason: "use_7_30_90_or_365"})
	}
	q.Since = s.clock.Now().Add(-time.Duration(f.Days) * 24 * time.Hour)
	if f.ClassID != "" {
		q.ClassIDs = []string{f.ClassID}
	}
	return q, nil
}

// coordinatorClasses são as turmas sob responsabilidade do coordenador (D3,
// F1-01b): as do recorte calculado na autenticação. Sem recorte (nenhuma
// turma atribuída ainda), nil: a escola toda.
func coordinatorClasses(actor lessonplan.Actor) []string {
	if actor.Scope == nil {
		return nil
	}
	out := make([]string, 0, len(actor.Scope.Classes))
	for id := range actor.Scope.Classes {
		out = append(out, id)
	}
	return out
}
