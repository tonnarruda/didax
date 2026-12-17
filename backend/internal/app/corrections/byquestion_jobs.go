package corrections

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/opengrade"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Correção em segundo plano (fase 2, RN-P3-29 e 30): as partes vão para a
// fila de lote da Anthropic, pela metade do preço. O débito é feito no
// envio (o professor só envia com saldo) e o que a fila não completar volta
// na entrega. Um worker confere a fila e aplica o resultado.

// jobTimeout é quanto um job espera a fila antes de desistir e devolver o
// débito. A Anthropic encerra o lote em até 24 h; a folga cobre o atraso do
// worker.
const jobTimeout = 25 * time.Hour

// OpenGradeRefunder devolve créditos de uma cobrança já feita, pela chave
// (o worker devolve fora da requisição que cobrou).
type OpenGradeRefunder interface {
	RefundByKey(ctx context.Context, tenantID, key string, amount int, tag string) error
}

// WithOpenGradeRefunder liga a devolução do que a fila não completar.
func (s *Service) WithOpenGradeRefunder(r OpenGradeRefunder) *Service {
	s.refunder = r
	return s
}

// OpenCharge é o débito feito pelo handler antes de enviar à fila.
type OpenCharge struct {
	Key        string
	Credits    int
	UnitWeight int
}

// StartOpenAIJob aplica já o que sai do cache e envia as partes restantes à
// fila. Plano sem parte não abre job: o cache basta. Erro no envio devolve o
// erro, e o handler devolve o débito.
func (s *Service) StartOpenAIJob(ctx context.Context, plan *OpenAIPlan, charge OpenCharge) (*OpenAIRun, *opengrade.Job, error) {
	if s.jobs == nil {
		return nil, nil, lessonplan.Internal("correção em segundo plano indisponível", nil)
	}
	if active, err := s.jobs.LatestOpenGradeJob(ctx, plan.actor.TenantID, plan.bundle.asm.ID, plan.bundle.classID); err != nil {
		return nil, nil, err
	} else if active != nil && active.Status == opengrade.JobRunning {
		return nil, nil, lessonplan.Conflict("já existe uma correção em segundo plano desta turma na fila")
	}
	// O cache e as notas de colegas do grupo entram na hora, sem fila.
	direct := &OpenAIPlan{actor: plan.actor, bundle: plan.bundle, fromCache: plan.fromCache, fromGroup: plan.fromGroup, Cached: plan.Cached}
	run, err := s.RunOpenAI(ctx, direct)
	if err != nil {
		return nil, nil, err
	}
	if len(plan.parts) == 0 {
		return run, nil, nil
	}
	now := s.clock.Now()
	job := &opengrade.Job{
		ID: s.ids.NewID("ogj"), TenantID: plan.actor.TenantID, OwnerID: plan.actor.UserID,
		AssessmentID: plan.bundle.asm.ID, ClassID: plan.bundle.classID, Status: opengrade.JobRunning,
		ChargeKey: charge.Key, ChargedCredits: charge.Credits, UnitWeight: charge.UnitWeight,
		CreatedAt: now, UpdatedAt: now,
	}
	reqs := make([]ports.OpenBatchRequest, 0, len(plan.parts))
	for i, part := range plan.parts {
		numbers := make([]int, len(part.groups))
		jp := opengrade.JobPart{CustomID: fmt.Sprintf("%s-p%d", job.ID, i), ItemIndex: part.itemIndex, Numbers: map[int]string{}, Units: part.units}
		for gi, g := range part.groups {
			numbers[gi] = gi + 1
			jp.Numbers[gi+1] = g.Key
		}
		job.Parts = append(job.Parts, jp)
		reqs = append(reqs, ports.OpenBatchRequest{CustomID: jp.CustomID, Input: s.partInput(plan.bundle.asm, part, numbers)})
	}
	batchID, err := s.batchAI.SubmitOpenBatches(ctx, reqs)
	if err != nil {
		return nil, nil, lessonplan.PreserveAIError(err)
	}
	job.BatchID = batchID
	if err := s.jobs.InsertOpenGradeJob(ctx, job); err != nil {
		return nil, nil, err
	}
	return run, job, nil
}

// ProcessOpenGradeJobs confere a fila: aplica o resultado dos lotes que
// terminaram, devolve o que falhou e avisa o professor. Chamado pelo worker.
func (s *Service) ProcessOpenGradeJobs(ctx context.Context, log *slog.Logger) {
	if s.jobs == nil || s.batchAI == nil {
		return
	}
	jobs, err := s.jobs.RunningOpenGradeJobs(ctx, 20)
	if err != nil {
		log.ErrorContext(ctx, "correção em segundo plano: fila ilegível", slog.String("error", err.Error()))
		return
	}
	for _, job := range jobs {
		if err := s.processJob(ctx, job); err != nil {
			log.ErrorContext(ctx, "correção em segundo plano: job falhou",
				slog.String("job", job.ID), slog.String("tenant", job.TenantID), slog.String("error", err.Error()))
		}
	}
}

func (s *Service) processJob(ctx context.Context, job *opengrade.Job) error {
	actor := lessonplan.Actor{TenantID: job.TenantID, UserID: job.OwnerID, Role: lessonplan.RoleProfessor}
	ctx = usage.WithOrigin(ctx, usage.Origin{TenantID: job.TenantID, UserID: job.OwnerID, Feature: usage.FeatureOpenGradeBatch})
	now := s.clock.Now()
	ended, err := s.batchAI.OpenBatchEnded(ctx, job.BatchID)
	if err != nil {
		if now.Sub(job.CreatedAt) > jobTimeout {
			return s.failJob(ctx, job, "a fila não respondeu em 24 horas")
		}
		return err
	}
	if !ended {
		if now.Sub(job.CreatedAt) > jobTimeout {
			return s.failJob(ctx, job, "a fila não terminou em 24 horas")
		}
		job.UpdatedAt = now
		return s.jobs.UpdateOpenGradeJob(ctx, job)
	}
	b, err := s.loadClass(ctx, actor, job.AssessmentID, job.ClassID, true)
	if err != nil {
		return s.failJob(ctx, job, "a avaliação ou a turma não está mais disponível")
	}
	// Remonta as partes a partir das submissões de agora, pelo GroupKey.
	inputs := map[string]ports.OpenBatchInput{}
	parts := map[string]openPart{}
	for _, jp := range job.Parts {
		item := b.asm.Items[jp.ItemIndex]
		groups, _ := groupsFor(b.subs, jp.ItemIndex)
		byKey := map[string]OpenGroup{}
		for _, g := range groups {
			byKey[g.Key] = g
		}
		part := openPart{itemIndex: jp.ItemIndex, question: questionOf(item), units: jp.Units}
		numbers := make([]int, 0, len(jp.Numbers))
		for n := 1; n <= len(jp.Numbers); n++ {
			g, ok := byKey[jp.Numbers[n]]
			if !ok {
				// O aluno apagou ou mudou a resposta depois do envio: o número
				// fica sem grupo e a nota dele é descartada.
				g = OpenGroup{Key: jp.Numbers[n]}
			}
			part.groups = append(part.groups, g)
			numbers = append(numbers, n)
		}
		parts[jp.CustomID] = part
		inputs[jp.CustomID] = s.partInput(b.asm, part, numbers)
	}
	outcomes, err := s.batchAI.OpenBatchResults(ctx, job.BatchID, inputs)
	if err != nil {
		return err
	}
	grades := map[int]map[string]groupGrade{}
	var entries []opengrade.Entry
	for i := range job.Parts {
		jp := &job.Parts[i]
		out, ok := outcomes[jp.CustomID]
		if !ok || out.Err != nil {
			jp.Failed = true
			continue
		}
		part := parts[jp.CustomID]
		res := out.Result
		checked := s.gradePart(ctx, b.asm, part, &res)
		for gi, g := range part.groups {
			grade, ok := checked.grades[gi+1]
			if !ok || g.normalized == "" {
				continue
			}
			if grades[jp.ItemIndex] == nil {
				grades[jp.ItemIndex] = map[string]groupGrade{}
			}
			grades[jp.ItemIndex][g.normalized] = groupGrade{points: grade.Points, comment: grade.Comment, source: correction.SourceAI}
			entries = append(entries, opengrade.Entry{
				Key: opengrade.CacheKey(job.TenantID, part.question, g.normalized), TenantID: job.TenantID,
				AssessmentID: job.AssessmentID, ItemIndex: jp.ItemIndex, Points: grade.Points, Comment: grade.Comment,
				Source: opengrade.SourceAI, PromptVersion: checked.version, Model: checked.model, UpdatedAt: now,
			})
		}
	}
	if s.cache != nil && len(entries) > 0 {
		if err := s.cache.SaveOpenGrades(ctx, entries); err != nil {
			return err
		}
	}
	if _, err := s.applySuggestions(ctx, actor, b, grades); err != nil {
		return err
	}
	s.refundJob(ctx, job, job.FailedUnits())
	job.Status, job.UpdatedAt, job.FinishedAt = opengrade.JobDone, now, now
	if err := s.jobs.UpdateOpenGradeJob(ctx, job); err != nil {
		return err
	}
	s.notifyJob(ctx, job, b.asm.Title)
	return nil
}

// failJob encerra o job sem resultado e devolve o débito inteiro.
func (s *Service) failJob(ctx context.Context, job *opengrade.Job, reason string) error {
	for i := range job.Parts {
		job.Parts[i].Failed = true
	}
	s.refundJob(ctx, job, job.TotalUnits())
	now := s.clock.Now()
	job.Status, job.Error, job.UpdatedAt, job.FinishedAt = opengrade.JobFailed, reason, now, now
	if err := s.jobs.UpdateOpenGradeJob(ctx, job); err != nil {
		return err
	}
	s.notifyJob(ctx, job, "")
	return nil
}

// refundJob devolve os blocos que a fila não completou (RN-P3-30).
func (s *Service) refundJob(ctx context.Context, job *opengrade.Job, units int) {
	units -= job.RefundedUnits
	if s.refunder == nil || job.ChargeKey == "" || units <= 0 || job.UnitWeight <= 0 {
		return
	}
	amount := min(units*job.UnitWeight, job.ChargedCredits)
	if amount <= 0 {
		return
	}
	if err := s.refunder.RefundByKey(context.WithoutCancel(ctx), job.TenantID, job.ChargeKey, amount, "fila"); err == nil {
		job.RefundedUnits += units
	}
}

// notifyJob avisa o professor que a correção da turma terminou.
func (s *Service) notifyJob(ctx context.Context, job *opengrade.Job, title string) {
	if s.notes == nil {
		return
	}
	className := job.ClassID
	if s.classes != nil {
		if c, err := s.classes.FindClassByID(ctx, job.TenantID, job.ClassID); err == nil {
			className = c.Name
		}
	}
	body := fmt.Sprintf("A IA corrigiu as discursivas de %s · %s. Revise por questão e conclua.", title, className)
	head := "Correção da turma pronta"
	if job.Status == opengrade.JobFailed {
		head = "A correção em segundo plano não terminou"
		body = fmt.Sprintf("%s · %s: %s. O crédito voltou; corrija na hora.", title, className, job.Error)
	} else if n := job.FailedUnits(); n > 0 {
		body += " Parte das respostas ficou sem nota da IA e o crédito delas voltou."
	}
	now := s.clock.Now()
	_, _ = s.notes.AddNotification(context.WithoutCancel(ctx), &notification.Notification{
		TenantID: job.TenantID, UserID: job.OwnerID, Key: "open_grade:" + job.ID, Kind: notification.KindOpenGradeReady,
		Title: head, Body: body, Reason: "Você pediu a correção em segundo plano.",
		Link:      fmt.Sprintf("/correcoes/por-questao?avaliacao=%s&turma=%s", job.AssessmentID, job.ClassID),
		CreatedAt: now, UpdatedAt: now,
	})
}
