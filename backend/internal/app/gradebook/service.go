package gradebook

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/app/classes"
	"github.com/tonnarruda/didax/backend/internal/app/terms"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service monta o boletim da turma para professor e coordenação.
type Service struct {
	classes     *classes.Service
	assessments ports.AssessmentRepository
	corrections ports.CorrectionRepository
	terms       *terms.Service
	repo        ports.GradebookRepository
	clock       sys.Clock
	audit       ports.AuditRecorder
}

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// New monta o serviço.
func New(cls *classes.Service, asm ports.AssessmentRepository, corr ports.CorrectionRepository, t *terms.Service, repo ports.GradebookRepository, clock sys.Clock) *Service {
	return &Service{classes: cls, assessments: asm, corrections: corr, terms: t, repo: repo, clock: clock}
}

// ClassPeriod calcula o boletim da turma no período (vazio = período atual).
// Aluno não vê o boletim da turma, só o próprio (BL-11).
func (s *Service) ClassPeriod(ctx context.Context, actor lessonplan.Actor, classID, periodID string) (*Result, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		return nil, lessonplan.NotFound("turma não encontrada")
	}
	class, err := s.classes.Get(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	r, err := s.compute(ctx, actor, class, periodID)
	if err != nil {
		return nil, err
	}
	closure, err := s.closure(ctx, actor.TenantID, class.ID, r.Period.ID)
	if err != nil {
		return nil, err
	}
	r.Closure = newClosureInfo(closure)
	return r, nil
}

func (s *Service) compute(ctx context.Context, actor lessonplan.Actor, class *classroom.Class, periodID string) (*Result, error) {
	periodID = strings.TrimSpace(periodID)
	if periodID == "" {
		p, err := s.terms.PeriodAt(ctx, actor.TenantID, s.terms.Today())
		if err != nil {
			return nil, err
		}
		periodID = p.ID
	}
	tm, period, err := s.terms.Resolve(ctx, actor.TenantID, periodID)
	if err != nil {
		return nil, err
	}
	all, err := s.assessments.ListAssessments(ctx, actor.TenantID, "", ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	var inPeriod []*assessment.Assessment
	for _, a := range all {
		if a.Status == assessment.StatusDraft || a.Status == assessment.StatusTrashed || !contains(a.ClassIDs, class.ID) {
			continue
		}
		pid, err := s.periodOf(ctx, a)
		if err != nil {
			return nil, err
		}
		if pid == period.ID {
			inPeriod = append(inPeriod, a)
		}
	}
	subs, err := s.corrections.ListSubmissions(ctx, actor.TenantID, "", ports.CorrectionFilter{ClassID: class.ID})
	if err != nil {
		return nil, err
	}
	sessions, err := s.classes.ListAttendance(ctx, actor, class.ID)
	if err != nil {
		return nil, err
	}
	r := Compute(Input{Class: class, Term: tm, Period: period, Assessments: inPeriod, Submissions: subs, Sessions: sessions})
	return &r, nil
}

// periodOf é o período da avaliação; as antigas usam a data de criação.
func (s *Service) periodOf(ctx context.Context, a *assessment.Assessment) (string, error) {
	if a.PeriodID != "" {
		return a.PeriodID, nil
	}
	p, err := s.terms.PeriodAt(ctx, a.TenantID, a.CreatedAt)
	if err != nil {
		return "", err
	}
	return p.ID, nil
}

func contains(values []string, v string) bool {
	for _, x := range values {
		if x == v {
			return true
		}
	}
	return false
}
