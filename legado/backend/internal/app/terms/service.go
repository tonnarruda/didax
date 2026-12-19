// Package terms orquestra o ano letivo da escola (SPEC-017 BL-01, BL-02).
package terms

import (
	"context"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/term"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service lê e altera o ano letivo.
type Service struct {
	repo        ports.TermRepository
	assessments ports.AssessmentRepository
	clock       sys.Clock
	audit       ports.AuditRecorder
}

// WithAudit liga o histórico de alterações da escola (F0-06).
func (s *Service) WithAudit(a ports.AuditRecorder) *Service {
	s.audit = a
	return s
}

// New monta o serviço. assessments pode ser nil (sem a checagem de UpdateInput).
func New(repo ports.TermRepository, assessments ports.AssessmentRepository, clock sys.Clock) *Service {
	return &Service{repo: repo, assessments: assessments, clock: clock}
}

// Location é o fuso das datas letivas: as escolas são brasileiras.
var Location = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// Today devolve a data de hoje no fuso das escolas.
func (s *Service) Today() time.Time { return s.clock.Now().In(Location) }

// ForTenant devolve o ano letivo configurado ou o padrão.
func (s *Service) ForTenant(ctx context.Context, tenantID string, year int) (*term.Term, error) {
	got, err := s.repo.GetTerm(ctx, tenantID, year)
	if err == nil {
		return got, nil
	}
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	return term.Default(tenantID, year), nil
}

// Get devolve o ano letivo para qualquer usuário da escola. Ano 0 = ano atual.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, year int) (*term.Term, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if year == 0 {
		year = s.Today().Year()
	}
	return s.ForTenant(ctx, actor.TenantID, year)
}

// UpdateInput é a configuração enviada pela coordenação.
type UpdateInput struct {
	Periods       []term.Period
	MinGrade      float64
	MinAttendance float64
	// Diagnosis nil mantém os critérios atuais do diagnóstico (a tela do
	// ano letivo não os envia).
	Diagnosis *diagnosis.Criteria
}

// Update grava o ano letivo. Só coordenação (ou admin).
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, year int, in UpdateInput) (*term.Term, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Term, access.Manage) {
		return nil, lessonplan.Forbidden("só a coordenação configura o ano letivo")
	}
	prev, err := s.ForTenant(ctx, actor.TenantID, year)
	if err != nil {
		return nil, err
	}
	next := &term.Term{
		TenantID: actor.TenantID, Year: year, Periods: append([]term.Period(nil), in.Periods...),
		MinGrade: in.MinGrade, MinAttendance: in.MinAttendance, Diagnosis: prev.Diagnosis, UpdatedAt: s.clock.Now(),
	}
	if in.Diagnosis != nil {
		next.Diagnosis = *in.Diagnosis
	}
	if err := next.Validate(); err != nil {
		return nil, err
	}
	if err := s.ensureNoOrphans(ctx, actor.TenantID, next); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertTerm(ctx, next); err != nil {
		return nil, err
	}
	next.Custom = true
	if s.audit != nil {
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.TermChange, Target: fmt.Sprintf("term:%d", year),
			TargetLabel: fmt.Sprintf("Ano letivo %d", year), Changes: termChanges(prev, next)})
	}
	return next, nil
}

// ensureNoOrphans recusa sumir com um período que já tem avaliação: ela
// ficaria sem bimestre e sairia do boletim sem ninguém perceber.
func (s *Service) ensureNoOrphans(ctx context.Context, tenantID string, next *term.Term) error {
	if s.assessments == nil {
		return nil
	}
	list, err := s.assessments.ListAssessments(ctx, tenantID, "", ports.AssessmentFilter{})
	if err != nil {
		return err
	}
	used := 0
	for _, a := range list {
		if y, ok := term.YearOfPeriod(a.PeriodID); ok && y == next.Year {
			if _, exists := next.Period(a.PeriodID); !exists {
				used++
			}
		}
	}
	if used > 0 {
		return lessonplan.Conflict(fmt.Sprintf(
			"%d avaliação(ões) estão em um período que deixaria de existir: mude o período delas antes", used))
	}
	return nil
}

// PeriodAt devolve o período da data para a escola.
func (s *Service) PeriodAt(ctx context.Context, tenantID string, at time.Time) (term.Period, error) {
	at = at.In(Location)
	t, err := s.ForTenant(ctx, tenantID, at.Year())
	if err != nil {
		return term.Period{}, err
	}
	return t.PeriodAt(at), nil
}

// Resolve confere que o período existe no ano letivo da escola.
func (s *Service) Resolve(ctx context.Context, tenantID, periodID string) (*term.Term, term.Period, error) {
	year, ok := term.YearOfPeriod(periodID)
	notFound := lessonplan.Invalid("período inválido", lessonplan.FieldError{Field: "period_id", Reason: "invalid"})
	if !ok {
		return nil, term.Period{}, notFound
	}
	t, err := s.ForTenant(ctx, tenantID, year)
	if err != nil {
		return nil, term.Period{}, err
	}
	p, ok := t.Period(periodID)
	if !ok {
		return nil, term.Period{}, notFound
	}
	return t, p, nil
}

// termChanges compara o calendário salvo com o novo: cada período e os
// mínimos de média e frequência.
func termChanges(prev, next *term.Term) []audit.Change {
	fields, before, after := []string{}, map[string]string{}, map[string]string{}
	n := max(len(prev.Periods), len(next.Periods))
	for i := range n {
		f := fmt.Sprintf("Período %d", i+1)
		fields = append(fields, f)
		if i < len(prev.Periods) {
			p := prev.Periods[i]
			before[f] = audit.PeriodLabel(p.Name, p.Start, p.End)
		}
		if i < len(next.Periods) {
			p := next.Periods[i]
			after[f] = audit.PeriodLabel(p.Name, p.Start, p.End)
		}
	}
	fields = append(fields, "Média mínima", "Frequência mínima", "Critérios do diagnóstico")
	before["Critérios do diagnóstico"], after["Critérios do diagnóstico"] = criteriaLabel(prev.Diagnosis), criteriaLabel(next.Diagnosis)
	before["Média mínima"], after["Média mínima"] = audit.FormatScore(&prev.MinGrade), audit.FormatScore(&next.MinGrade)
	before["Frequência mínima"], after["Frequência mínima"] = audit.FormatPercent(prev.MinAttendance), audit.FormatPercent(next.MinAttendance)
	return audit.Diff(fields, before, after)
}

// criteriaLabel resume os critérios do diagnóstico no histórico de alterações.
func criteriaLabel(c diagnosis.Criteria) string {
	c = c.OrDefault()
	return fmt.Sprintf("evidência: %d questões em %d avaliações; dificuldade abaixo de %s; hipótese abaixo de %s; confiança alta: %d questões em %d avaliações",
		c.MinQuestions, c.MinAssessments, audit.FormatPercent(c.DifficultyBelow), audit.FormatPercent(c.HypothesisBelow), c.HighQuestions, c.HighAssessments)
}
