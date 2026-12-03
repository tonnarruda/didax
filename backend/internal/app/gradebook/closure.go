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
func (s *Service) closure(ctx context.Context, tenantID, classID, periodID string) (*domain.Closure, error) {
	c, err := s.repo.GetClosure(ctx, tenantID, classID, periodID)
	if err == nil {
		return c, nil
	}
	if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	return &domain.Closure{TenantID: tenantID, ClassID: classID, PeriodID: periodID, Status: domain.StatusOpen}, nil
}

// Close fecha o período da turma: só o professor dono, sem correção
// pendente. Grava a foto de cada aluno (BL-07).
func (s *Service) Close(ctx context.Context, actor lessonplan.Actor, classID, periodID string) (*Result, error) {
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
	if !access.AllowsOn(actor, access.Gradebook, access.Close, class.OwnerID) {
		return nil, lessonplan.Forbidden("só o professor da turma fecha o período")
	}
	if strings.TrimSpace(periodID) == "" {
		return nil, lessonplan.Invalid("informe o período", lessonplan.FieldError{Field: "period_id", Reason: "required"})
	}
	r, err := s.compute(ctx, actor, class, periodID)
	if err != nil {
		return nil, err
	}
	if r.Pending > 0 {
		return nil, lessonplan.Conflict(fmt.Sprintf(
			"%d envio(s) ainda sem correção nas avaliações que contam para a média: corrija antes de fechar", r.Pending))
	}
	c, err := s.closure(ctx, actor.TenantID, class.ID, r.Period.ID)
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
			TenantID: actor.TenantID, ClassID: class.ID, PeriodID: r.Period.ID, StudentID: st.ID, StudentName: st.Name,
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
			Target: "closure:" + class.ID + "/" + r.Period.ID, TargetLabel: class.Name + " · " + r.Period.Name,
			Changes: []audit.Change{{Field: "Período", Before: "aberto", After: fmt.Sprintf("fechado (versão %d, %s)", c.Version, students(len(results)))}}})
	}
	r.Closure = newClosureInfo(c)
	return r, nil
}

// Reopen reabre o período: só coordenação, com motivo (BL-08).
func (s *Service) Reopen(ctx context.Context, actor lessonplan.Actor, classID, periodID, reason string) (*Result, error) {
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
	c, err := s.closure(ctx, actor.TenantID, class.ID, strings.TrimSpace(periodID))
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
		label := class.Name + " · " + c.PeriodID
		if _, p, err := s.terms.Resolve(ctx, actor.TenantID, c.PeriodID); err == nil {
			label = class.Name + " · " + p.Name
		}
		s.audit.Record(ctx, actor, audit.Entry{Action: audit.PeriodReopen, ClassIDs: []string{class.ID},
			Target: "closure:" + class.ID + "/" + c.PeriodID, TargetLabel: label, Reason: strings.TrimSpace(reason),
			Changes: []audit.Change{{Field: "Período", Before: "fechado", After: "reaberto"}}})
	}
	return s.ClassPeriod(ctx, actor, class.ID, c.PeriodID)
}

// ensureOpen recusa mexer em período fechado (BL-07).
func (s *Service) ensureOpen(ctx context.Context, tenantID, classID, periodID string) error {
	c, err := s.repo.GetClosure(ctx, tenantID, classID, periodID)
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
	return lessonplan.Conflict(fmt.Sprintf(
		"o %s desta turma está fechado: para alterar notas ou chamada, peça à coordenação para reabrir", name))
}

// CheckGrade implementa a trava das correções.
func (s *Service) CheckGrade(ctx context.Context, tenantID string, sub *correction.Submission) error {
	a, err := s.assessments.FindAssessmentByID(ctx, tenantID, sub.AssessmentID)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return nil
		}
		return err
	}
	pid, err := s.periodOf(ctx, a)
	if err != nil {
		return err
	}
	return s.ensureOpen(ctx, tenantID, sub.ClassID, pid)
}

// CheckAssessmentChange implementa a trava das avaliações: o período atual
// e o de destino (troca de período) precisam estar abertos em todas as turmas.
func (s *Service) CheckAssessmentChange(ctx context.Context, a *assessment.Assessment, targetPeriodID string) error {
	pid, err := s.periodOf(ctx, a)
	if err != nil {
		return err
	}
	for _, classID := range a.ClassIDs {
		if err := s.ensureOpen(ctx, a.TenantID, classID, pid); err != nil {
			return err
		}
		if targetPeriodID != "" && targetPeriodID != pid {
			if err := s.ensureOpen(ctx, a.TenantID, classID, targetPeriodID); err != nil {
				return err
			}
		}
	}
	return nil
}

// CheckAttendance implementa a trava da chamada.
func (s *Service) CheckAttendance(ctx context.Context, tenantID, classID, date string) error {
	at, err := time.ParseInLocation("2006-01-02", date, time.UTC)
	if err != nil {
		return nil // a validação da data é da chamada
	}
	p, err := s.terms.PeriodAt(ctx, tenantID, at.Add(12*time.Hour))
	if err != nil {
		return err
	}
	return s.ensureOpen(ctx, tenantID, classID, p.ID)
}

func students(n int) string {
	if n == 1 {
		return "1 aluno"
	}
	return fmt.Sprintf("%d alunos", n)
}
