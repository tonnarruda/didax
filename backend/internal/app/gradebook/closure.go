package gradebook

import (
	"context"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	domain "github.com/tonnarruda/didax/backend/internal/domain/gradebook"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// ReopenInfo é uma reabertura, para a tela.
type ReopenInfo struct {
	ByName string `json:"by_name"`
	At     string `json:"at"`
	Reason string `json:"reason"`
}

// ClosureInfo é o estado de fechamento, para a tela.
type ClosureInfo struct {
	Status       domain.Status `json:"status"`
	ClosedByName string        `json:"closed_by_name,omitempty"`
	ClosedAt     string        `json:"closed_at,omitempty"`
	Version      int           `json:"version"`
	Reopens      []ReopenInfo  `json:"reopens"`
}

func newClosureInfo(c *domain.Closure) *ClosureInfo {
	out := &ClosureInfo{Status: c.Status, ClosedByName: c.ClosedByName, Version: c.Version, Reopens: []ReopenInfo{}}
	if c.ClosedAt != nil && c.IsClosed() {
		out.ClosedAt = c.ClosedAt.UTC().Format(time.RFC3339)
	}
	for _, r := range c.Reopens {
		out.Reopens = append(out.Reopens, ReopenInfo{ByName: r.ByName, At: r.At.UTC().Format(time.RFC3339), Reason: r.Reason})
	}
	return out
}

// closure devolve o fechamento ou um aberto vazio.
func (s *Service) closure(ctx context.Context, tenantID, classID, subject, periodID string) (*domain.Closure, error) {
	c, err := s.repo.GetClosure(ctx, tenantID, classID, subject, periodID)
	if err == nil {
		return c, nil
	}
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	return &domain.Closure{TenantID: tenantID, ClassID: classID, Subject: subject, PeriodID: periodID, Status: domain.StatusOpen}, nil
}

// Close fecha o período de uma disciplina da turma: só o professor dela (ou a
// administração), sem correção pendente. Grava a foto de cada aluno (BL-07).
// Cada disciplina fecha sozinha (F1-02).
func (s *Service) Close(ctx context.Context, actor lessonplan.Actor, classID, subject, periodID string) (*Result, error) {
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
	subject, err = class.ResolveSubject(actor, subject)
	if err != nil {
		return nil, err
	}
	if !access.AllowsFor(actor, access.Gradebook, access.Close, class.SubjectTaughtBy(actor, subject)) {
		return nil, lessonplan.Forbidden("só o professor da disciplina fecha o período")
	}
	if strings.TrimSpace(periodID) == "" {
		return nil, lessonplan.Invalid("informe o período", lessonplan.FieldError{Field: "period_id", Reason: "required"})
	}
	r, err := s.compute(ctx, actor, class, subject, periodID)
	if err != nil {
		return nil, err
	}
	if r.Pending > 0 {
		return nil, lessonplan.Conflict(fmt.Sprintf(
			"%d envio(s) ainda sem correção nas avaliações que contam para a média: corrija antes de fechar", r.Pending))
	}
	c, err := s.closure(ctx, actor.TenantID, class.ID, subject, r.Period.ID)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	if err := c.Close(actor.UserID, actor.Name, now); err != nil {
		return nil, err
	}
	results := make([]domain.StudentResult, 0, len(r.Students))
	for _, st := range r.Students {
		res := domain.StudentResult{
			TenantID: actor.TenantID, ClassID: class.ID, Subject: subject, PeriodID: r.Period.ID, StudentID: st.ID, StudentName: st.Name,
			Average: st.Average, Attendance: st.Attendance, Present: st.Present, Sessions: st.Sessions,
			Version: c.Version, ClosedAt: now,
		}
		for _, it := range st.Items {
			res.Items = append(res.Items, domain.ResultItem{AssessmentID: it.AssessmentID, Title: it.Title, Kind: string(it.Kind),
				Counts: it.Counts, Weight: it.Weight, Score: it.Score})
		}
		results = append(results, res)
	}
	// Foto antes do estado: se a foto falhar, o período segue aberto.
	if err := s.repo.InsertResults(ctx, results); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertClosure(ctx, c); err != nil {
		return nil, err
	}
	if s.audit != nil {
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.PeriodClose, ClassIDs: []string{class.ID},
			Target: "closure:" + class.ID + "/" + subject + "/" + r.Period.ID, TargetLabel: closureLabel(class.Name, subject, r.Period.Name),
			Changes: []audit.Change{{Field: "Período", Before: "aberto", After: fmt.Sprintf("fechado (versão %d, %s)", c.Version, students(len(results)))}}})
	}
	r.Closure = newClosureInfo(c)
	return r, nil
}

// Reopen reabre o período de uma disciplina: só coordenação, com motivo (BL-08).
func (s *Service) Reopen(ctx context.Context, actor lessonplan.Actor, classID, subject, periodID, reason string) (*Result, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Gradebook, access.Reopen) {
		return nil, lessonplan.Forbidden("só a coordenação reabre um período fechado")
	}
	class, err := s.classes.Get(ctx, actor, classID)
	if err != nil {
		return nil, err
	}
	subject, err = class.ResolveSubject(actor, subject)
	if err != nil {
		return nil, err
	}
	c, err := s.closure(ctx, actor.TenantID, class.ID, subject, strings.TrimSpace(periodID))
	if err != nil {
		return nil, err
	}
	if err := c.ReopenPeriod(actor.UserID, actor.Name, reason, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpsertClosure(ctx, c); err != nil {
		return nil, err
	}
	if s.audit != nil {
		periodName := c.PeriodID
		if _, p, err := s.terms.Resolve(ctx, actor.TenantID, c.PeriodID); err == nil {
			periodName = p.Name
		}
		label := closureLabel(class.Name, subject, periodName)
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.PeriodReopen, ClassIDs: []string{class.ID},
			Target: "closure:" + class.ID + "/" + subject + "/" + c.PeriodID, TargetLabel: label, Reason: strings.TrimSpace(reason),
			Changes: []audit.Change{{Field: "Período", Before: "fechado", After: "reaberto"}}})
	}
	return s.ClassPeriod(ctx, actor, class.ID, subject, c.PeriodID)
}

// ensureOpen recusa mexer em período fechado (BL-07).
func (s *Service) ensureOpen(ctx context.Context, tenantID, classID, subject, periodID string) error {
	// Sem Vida escolar ninguém reabre período (as rotas do boletim são do
	// módulo): o fechamento antigo não pode travar notas para sempre. Ele
	// continua gravado e volta a valer se o módulo for religado (SPEC-022).
	if !school.ModuleEnabled(ctx, school.ModuleFamiliaBoletim) {
		return nil
	}
	c, err := s.repo.GetClosure(ctx, tenantID, classID, subject, periodID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	if !c.IsClosed() {
		return nil
	}
	name := periodID
	if _, p, err := s.terms.Resolve(ctx, tenantID, periodID); err == nil {
		name = p.Name
	}
	where := "desta turma"
	if subject != "" {
		where = "de " + subject + " nesta turma"
	}
	return lessonplan.Conflict(fmt.Sprintf(
		"o %s %s está fechado: para alterar notas ou chamada, peça à coordenação para reabrir", name, where))
}

// CheckGrade implementa a trava das correções: vale o fechamento da
// disciplina da avaliação na turma do envio (F1-02).
func (s *Service) CheckGrade(ctx context.Context, tenantID string, sub *correction.Submission) error {
	a, err := s.assessments.FindAssessmentByID(ctx, tenantID, sub.AssessmentID)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil
		}
		return err
	}
	return s.ensureOpenFor(ctx, a, sub.ClassID, "")
}

// ensureOpenFor confere o fechamento da disciplina da avaliação na turma, no
// período dela (ou em periodID, se dado). Avaliação sem disciplina
// reconhecida (SubjectOf) não está em nenhum fechamento e não trava.
func (s *Service) ensureOpenFor(ctx context.Context, a *assessment.Assessment, classID, periodID string) error {
	class, err := s.classes.ClassByID(ctx, a.TenantID, classID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	subject, ok := SubjectOf(class, a)
	if !ok {
		return nil
	}
	if periodID == "" {
		if periodID, err = s.periodOf(ctx, a); err != nil {
			return err
		}
	}
	return s.ensureOpen(ctx, a.TenantID, classID, subject, periodID)
}

// CheckAssessmentChange implementa a trava das avaliações: o período atual
// e o de destino (troca de período) precisam estar abertos, na disciplina da
// avaliação, em todas as turmas.
func (s *Service) CheckAssessmentChange(ctx context.Context, a *assessment.Assessment, targetPeriodID string) error {
	pid, err := s.periodOf(ctx, a)
	if err != nil {
		return err
	}
	for _, classID := range a.ClassIDs {
		if err := s.ensureOpenFor(ctx, a, classID, pid); err != nil {
			return err
		}
		if targetPeriodID != "" && targetPeriodID != pid {
			if err := s.ensureOpenFor(ctx, a, classID, targetPeriodID); err != nil {
				return err
			}
		}
	}
	return nil
}

// CheckAttendance implementa a trava da chamada da disciplina.
func (s *Service) CheckAttendance(ctx context.Context, tenantID, classID, subject, date string) error {
	at, err := time.ParseInLocation("2006-01-02", date, time.UTC)
	if err != nil {
		return nil // a validação da data é da chamada
	}
	p, err := s.terms.PeriodAt(ctx, tenantID, at.Add(12*time.Hour))
	if err != nil {
		return err
	}
	return s.ensureOpen(ctx, tenantID, classID, subject, p.ID)
}

// closureLabel descreve o fechamento no histórico ("7º A · Matemática · 2º bimestre").
func closureLabel(className, subject, period string) string {
	if subject == "" {
		return className + " · " + period
	}
	return className + " · " + subject + " · " + period
}

func students(n int) string {
	if n == 1 {
		return "1 aluno"
	}
	return fmt.Sprintf("%d alunos", n)
}
