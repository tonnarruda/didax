package literacy

import (
	"context"
	"log/slog"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// IdleAfter é quanto tempo sem sinal do aluno entrega a redação digitada (D-17).
const IdleAfter = 10 * time.Minute

// CorrectionRequest é o resultado de "Corrigir com IA" para várias produções.
type CorrectionRequest struct {
	Queued  []string          // ids postos na fila (leitura das fotos ou correção)
	Skipped map[string]string // id → motivo
}

// CorrectWithAI é a ação do professor que põe na fila a correção por IA das
// produções entregues (D-18). Manuscrito sem leitura começa pela leitura das
// fotos; a correção segue sozinha depois dela. O crédito sai do professor dono
// da atividade, como antes.
func (s *Service) CorrectWithAI(ctx context.Context, actor lessonplan.Actor, ids []string) (*CorrectionRequest, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	if len(ids) == 0 || len(ids) > 200 {
		return nil, lessonplan.Invalid("escolha de 1 a 200 produções", lessonplan.FieldError{Field: "ids", Reason: "count"})
	}
	out := &CorrectionRequest{Skipped: map[string]string{}}
	for _, id := range ids {
		sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
		if err != nil {
			out.Skipped[id] = "produção não encontrada"
			continue
		}
		a, err := s.canSeeSubmission(ctx, actor, sub)
		if err != nil || (a.AuthorID != actor.UserID && actor.Role != lessonplan.RoleAdmin) {
			out.Skipped[id] = "produção não encontrada"
			continue
		}
		switch {
		case sub.NoText:
			out.Skipped[id] = "entregue sem texto"
			continue
		case !sub.AwaitingTeacherAI():
			out.Skipped[id] = "não está esperando correção"
			continue
		}
		if sub.NeedsTranscription() {
			if err := sub.StartTranscription(s.clock.Now()); err != nil {
				out.Skipped[id] = err.Error()
				continue
			}
			if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
				return out, err
			}
			if err := s.enqueueTranscription(ctx, a, sub); err != nil {
				return out, err
			}
		} else if err := s.enqueue(ctx, a, sub, lit.JobEvaluate, sub.CurrentVersionID); err != nil {
			return out, err
		}
		out.Queued = append(out.Queued, id)
	}
	return out, nil
}

// LatestJobStatus é a situação da última tarefa da produção ("" sem tarefa),
// para a lista do professor mostrar "na fila" logo depois do pedido.
func (s *Service) LatestJobStatus(ctx context.Context, tenantID, submissionID string) string {
	if s.jobs == nil {
		return ""
	}
	j, err := s.jobs.LatestLiteracyJob(ctx, tenantID, submissionID)
	if err != nil || j == nil {
		return ""
	}
	return string(j.Status)
}

// LeaveSubmission entrega a redação digitada porque o aluno saiu da página
// (D-17). Grava antes o texto que veio junto (o que ainda não foi salvo).
func (s *Service) LeaveSubmission(ctx context.Context, actor lessonplan.Actor, id string, content *string, expectedVersion int) (*lit.Submission, error) {
	sub, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !sub.Editable() {
		return sub, nil // já entregue (duas abas, ou o envio ao sair chegou duas vezes)
	}
	now := s.clock.Now()
	if content != nil && *content != sub.DraftContent {
		// Conflito de versão (outra aba salvou antes) não impede a entrega: vale o que está no servidor.
		_ = sub.SaveDraft(*content, expectedVersion, now)
	}
	return sub, s.deliverOnLeave(ctx, sub)
}

func (s *Service) deliverOnLeave(ctx context.Context, sub *lit.Submission) error {
	a, err := s.activities.FindActivity(ctx, sub.TenantID, sub.ActivityID)
	if err != nil {
		return err
	}
	late := false
	if !sub.Rewriting {
		if late, err = a.AcceptsSubmission(s.clock.Now()); err != nil {
			return err
		}
	}
	v, err := sub.SubmitOnLeave(s.ids.NewID("wvr"), late, s.clock.Now())
	if err != nil {
		return err
	}
	if v != nil {
		if err := s.subs.InsertWritingVersion(ctx, v); err != nil {
			return err
		}
	}
	return s.subs.UpdateWritingSubmission(ctx, sub)
}

// TouchSubmission registra que o aluno está com a página aberta (D-17).
func (s *Service) TouchSubmission(ctx context.Context, actor lessonplan.Actor, id string) error {
	sub, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return err
	}
	if !sub.Editable() {
		return nil
	}
	sub.Touch(s.clock.Now())
	return s.subs.UpdateWritingSubmission(ctx, sub)
}

// CloseIdleDrafts entrega as redações digitadas sem sinal do aluno há mais de
// IdleAfter (fechou a aba, bloqueou o celular, ficou sem bateria). Devolve
// quantas entregou.
func (s *Service) CloseIdleDrafts(ctx context.Context, log *slog.Logger) int {
	if s.subs == nil || s.activities == nil {
		return 0
	}
	list, err := s.subs.ListIdleDrafts(ctx, s.clock.Now().Add(-IdleAfter))
	if err != nil {
		log.Error("letramento: rascunhos parados", "erro", err)
		return 0
	}
	n := 0
	for _, sub := range list {
		if !sub.Typed() {
			continue
		}
		if err := s.deliverOnLeave(ctx, sub); err != nil {
			log.Debug("letramento: rascunho parado não entregue", "producao", sub.ID, "erro", err)
			continue
		}
		n++
	}
	return n
}

// RunIdleDrafts roda CloseIdleDrafts a cada minuto até o contexto acabar.
func (s *Service) RunIdleDrafts(ctx context.Context, log *slog.Logger) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if n := s.CloseIdleDrafts(ctx, log); n > 0 {
				log.Info("letramento: redações entregues por inatividade", "quantidade", n)
			}
		}
	}
}

// O que a redação espera do professor (seção "Esperando você" das correções pendentes).
const (
	WaitCorrect  = "correct"    // entregue: pedir a correção por IA
	WaitValidate = "validate"   // leitura das fotos com baixa confiança: conferir
	WaitRetry    = "retry"      // a correção falhou: tentar de novo
	WaitQueued   = "queued"     // já pedida: na fila ou com a IA (só informa)
	WaitCredits  = "no_credits" // pedida, mas a escola ou o professor está sem crédito de IA
)

// WaitingItem é uma redação que só anda com uma ação do professor.
type WaitingItem struct {
	Submission *lit.Submission
	Activity   *lit.Activity
	Action     string
	JobStatus  string
	// ENEM diz se a atividade é corrigida pela matriz ENEM: a correção dela fica na aba Redação ENEM.
	ENEM bool
}

// WaitingForTeacher junta, de todas as atividades do professor, as redações que
// esperam uma ação dele (D-18): pedir a correção, conferir a leitura das fotos
// ou tentar de novo; e, só para informar, as que já estão com a IA. Mais
// antigas primeiro.
func (s *Service) WaitingForTeacher(ctx context.Context, actor lessonplan.Actor) ([]WaitingItem, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	f := ports.ActivityFilter{}
	if access.ScopeOf(actor.Role, access.Literacy, access.Manage) != access.Tenant {
		f.AuthorID = actor.UserID
	}
	acts, err := s.activities.ListActivities(ctx, actor.TenantID, f)
	if err != nil {
		return nil, err
	}
	out := []WaitingItem{}
	cache := rubricCache{}
	for _, a := range acts {
		r := s.rubricFor(ctx, cache, actor.TenantID, a.RubricID, a.RubricVersion)
		enem := r != nil && r.IsENEM()
		subs, err := s.subs.ListWritingSubmissions(ctx, actor.TenantID, ports.SubmissionFilter{ActivityID: a.ID,
			Statuses: []lit.SubmissionStatus{lit.SubmissionSubmitted, lit.SubmissionProcessing, lit.SubmissionEvaluating, lit.SubmissionAwaitingValidation, lit.SubmissionFailed}})
		if err != nil {
			return nil, err
		}
		for _, sub := range subs {
			job := s.LatestJobStatus(ctx, actor.TenantID, sub.ID)
			var action string
			switch sub.Status {
			case lit.SubmissionProcessing, lit.SubmissionEvaluating:
				action = WaitQueued
			case lit.SubmissionAwaitingValidation:
				action = WaitValidate
			case lit.SubmissionFailed:
				action = WaitRetry
			default:
				switch {
				case !sub.AwaitingTeacherAI():
					continue
				case job == string(lit.JobWaitingCredits):
					action = WaitCredits
				case job == string(lit.JobQueued) || job == string(lit.JobProcessing):
					action = WaitQueued
				default:
					action = WaitCorrect
				}
			}
			out = append(out, WaitingItem{Submission: sub, Activity: a, Action: action, JobStatus: job, ENEM: enem})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return waitingSince(out[i].Submission).Before(waitingSince(out[j].Submission)) })
	return out, nil
}

func waitingSince(s *lit.Submission) time.Time {
	if s.SubmittedAt != nil {
		return *s.SubmittedAt
	}
	return s.UpdatedAt
}
