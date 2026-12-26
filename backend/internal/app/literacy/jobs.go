package literacy

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Fila de processamento e correção por IA (SPEC-023 Entregas G e H).

// featureOf é a funcionalidade de IA de cada tipo de tarefa.
func featureOf(k lit.JobKind) usage.Feature {
	if k == lit.JobTranscribe {
		return usage.FeatureLiteracyTranscribe
	}
	return usage.FeatureLiteracyEvaluate
}

// jobFeature é a funcionalidade cobrada pela tarefa: a gravada ao enfileirar
// ou, em tarefa antiga, a da espécie.
func jobFeature(j *lit.Job) usage.Feature {
	if j.Feature != "" {
		return usage.Feature(j.Feature)
	}
	return featureOf(j.Kind)
}

// evaluateFeature separa a correção ENEM (Haiku, peso 4) da de produção
// textual (Sonnet, peso 8) pela rubrica fixada na atividade (calibração de
// dez/2026). Sem achar a rubrica, cobra como produção textual.
func (s *Service) evaluateFeature(ctx context.Context, a *lit.Activity) usage.Feature {
	if r, err := s.rubrics.FindRubricVersion(ctx, a.TenantID, a.RubricID, a.RubricVersion); err == nil && r.IsENEM() {
		return usage.FeatureLiteracyEnem
	}
	return usage.FeatureLiteracyEvaluate
}

// jobPart é a parte cobrada da tarefa; na tarefa antiga, a do Feature.
func jobPart(j *lit.Job) school.Module {
	if j.Part != "" {
		return school.Module(j.Part)
	}
	if j.Feature == string(usage.FeatureLiteracyEnem) {
		return school.ModuleRedacaoEnem
	}
	return school.ModuleProducaoTextual
}

func noPack(err error) bool { return lessonplan.CodeOf(err) == lessonplan.CodeLiteracyNoCorrections }

// reserve consome a correção do pacote. Só a correção (JobEvaluate) consome,
// uma vez por versão do texto; a transcrição da foto só confere se há
// correção disponível; a Fluência Leitora não é cobrada. ok=false: sem
// pacote, a tarefa espera.
func (s *Service) reserve(ctx context.Context, j *lit.Job, key string) (ok bool, err error) {
	if s.packs == nil {
		return true, nil
	}
	switch j.Kind {
	case lit.JobEvaluate:
		if err := s.packs.Charge(ctx, j.TenantID, j.ChargedTo, key, jobPart(j)); err != nil {
			if noPack(err) {
				return false, nil
			}
			return false, err
		}
		j.Charged, j.ChargeKey = true, key
		return true, nil
	case lit.JobTranscribe:
		return s.packs.Available(ctx, j.TenantID, jobPart(j))
	}
	return true, nil
}

// enqueue põe a tarefa na fila, idempotente pela versão (JB-03), e consome
// a correção do pacote da escola no nome do professor dono da atividade. Sem
// pacote, a tarefa fica waiting_pack e a produção segue enviada.
func (s *Service) enqueue(ctx context.Context, a *lit.Activity, sub *lit.Submission, kind lit.JobKind, ref string) error {
	now := s.clock.Now()
	j := lit.NewJob(s.ids.NewID("ljb"), sub.TenantID, kind, sub.ID, ref, lit.JobKey(kind, ref), s.ids.NewID("trc"), now)
	j.ChargedTo, j.ChargeKey = a.AuthorID, "lit:"+string(kind)+":"+ref
	j.Feature = string(featureOf(kind))
	enem := s.evaluateFeature(ctx, a) == usage.FeatureLiteracyEnem
	if kind == lit.JobEvaluate && enem {
		j.Feature = string(usage.FeatureLiteracyEnem)
	} else if kind == lit.JobEvaluate {
		j.Feature = string(usage.FeatureLiteracyEvaluate)
	}
	j.Part = string(school.ModuleProducaoTextual)
	if enem {
		j.Part = string(school.ModuleRedacaoEnem)
	}
	existing, created, err := s.jobs.EnqueueLiteracyJob(ctx, j)
	if err != nil {
		return err
	}
	if !created {
		*j = *existing
		return nil
	}
	if s.packs != nil && kind.UsesPack() {
		ok, err := s.reserve(ctx, j, j.ChargeKey)
		if err != nil {
			return err
		}
		if !ok {
			j.WaitPack(now)
		}
		if err := s.jobs.UpdateLiteracyJob(ctx, j); err != nil {
			return err
		}
	}
	s.Wake()
	return nil
}

// Wake acorda o worker sem esperar o próximo ciclo (JB-06).
func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Run processa a fila até o contexto acabar (go literacySvc.Run(ctx)).
func (s *Service) Run(ctx context.Context, log *slog.Logger) {
	if s.jobs == nil {
		return
	}
	s.log = log
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		for {
			worked, err := s.ProcessNext(ctx)
			if err != nil && log != nil {
				log.ErrorContext(ctx, "letramento: fila", slog.String("erro", err.Error()))
			}
			if !worked || ctx.Err() != nil {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.wake:
		}
	}
}

// ProcessNext pega e processa uma tarefa. worked=false quando a fila está vazia.
func (s *Service) ProcessNext(ctx context.Context) (worked bool, err error) {
	if err := s.submissionsReady(); err != nil {
		return false, err
	}
	now := s.clock.Now()
	j, err := s.jobs.ClaimLiteracyJob(ctx, now, lit.JobLease)
	if err != nil || j == nil {
		return false, err
	}
	// Uma linha por tarefa (OB-02, OB-06): ids e números, nunca o texto do aluno.
	defer func() {
		if s.log != nil {
			s.log.InfoContext(ctx, "letramento: tarefa", slog.String("trace_id", j.TraceID), slog.String("tipo", string(j.Kind)),
				slog.String("situacao", string(j.Status)), slog.Int("tentativas", j.Attempts), slog.String("escola", j.TenantID),
				slog.Duration("duracao", s.clock.Now().Sub(now)), slog.String("erro", truncate(j.LastError, 200)))
		}
	}()
	// Tarefa sem consumo ainda: confere o pacote antes de gastar IA.
	if !j.Charged && s.packs != nil && j.Kind.UsesPack() {
		ok, err := s.reserve(ctx, j, j.ChargeKey)
		if err != nil {
			return true, s.failJob(ctx, j, "pacote de correções: "+err.Error())
		}
		if !ok {
			j.WaitPack(now)
			return true, s.jobs.UpdateLiteracyJob(ctx, j)
		}
	}
	switch j.Kind {
	case lit.JobEvaluate:
		err = s.runEvaluate(ctx, j)
	case lit.JobTranscribe:
		err = s.runTranscribe(ctx, j)
	case lit.JobRecognize:
		err = s.runRecognize(ctx, j)
	case lit.JobDiagnose:
		err = s.runDiagnose(ctx, j)
	default:
		err = errors.New("tipo de tarefa desconhecido: " + string(j.Kind))
	}
	if err != nil {
		return true, s.failJob(ctx, j, err.Error())
	}
	j.Done(s.clock.Now())
	return true, s.jobs.UpdateLiteracyJob(ctx, j)
}

// failJob registra a falha. Resposta inválida da IA conta como tentativa e
// tem uma única nova chamada (JB-05). Morta: produção em failed e correção
// devolvida ao pacote (JB-04).
func (s *Service) failJob(ctx context.Context, j *lit.Job, reason string) error {
	now := s.clock.Now()
	if strings.Contains(reason, string(lessonplan.CodeAIInvalidOutput)) && j.Attempts >= 2 {
		j.Attempts = j.MaxAttempts
	}
	dead := j.Fail(truncate(reason, 500), now)
	if err := s.jobs.UpdateLiteracyJob(ctx, j); err != nil {
		return err
	}
	if !dead {
		return nil
	}
	if j.Charged && s.packs != nil {
		_ = s.packs.Refund(ctx, j.TenantID, j.ChargeKey)
		j.Charged = false
		_ = s.jobs.UpdateLiteracyJob(ctx, j)
	}
	if j.Kind == lit.JobRecognize {
		s.readingFailed(ctx, j)
		return nil
	}
	if j.Kind == lit.JobDiagnose {
		s.diagnosisFailed(ctx, j)
		return nil
	}
	if sub, err := s.subs.FindWritingSubmission(ctx, j.TenantID, j.SubmissionID); err == nil {
		sub.MarkStatus(lit.SubmissionFailed, "A IA não conseguiu corrigir esta redação.", now)
		_ = s.subs.UpdateWritingSubmission(ctx, sub)
		s.notifyFailed(ctx, sub)
	}
	return nil
}

// notifyFailed pede ao professor que corrija à mão a redação que a IA não
// conseguiu corrigir (a correção voltou ao pacote).
func (s *Service) notifyFailed(ctx context.Context, sub *lit.Submission) {
	if s.notify == nil {
		return
	}
	a, err := s.activities.FindActivity(ctx, sub.TenantID, sub.ActivityID)
	if err != nil {
		return
	}
	now := s.clock.Now()
	_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: sub.TenantID, UserID: a.AuthorID,
		Key: "literacy_failed:" + sub.ID, Kind: notification.KindLiteracyPending, Title: "A IA não conseguiu corrigir uma redação",
		Body: a.Prompt.Title + " · " + sub.StudentName, Reason: "Corrija manualmente em Correções pendentes.",
		Link: "/letramento/producao-textual?aba=pendentes", CreatedAt: now, UpdatedAt: now})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// evaluationInput monta o pedido à IA a partir da atividade e da rubrica.
func evaluationInput(a *lit.Activity, r *lit.Rubric, text string) ports.EvaluationInput {
	in := ports.EvaluationInput{Text: text, Grade: a.Prompt.Grade.Label(), Stage: string(a.Prompt.Stage), Genre: a.Prompt.Genre.Label(),
		Title: a.Prompt.Title, Theme: a.Prompt.Theme, Instructions: a.Prompt.Instructions, MotivatingTexts: a.Prompt.MotivatingTexts,
		ENEM: r.IsENEM()}
	for _, c := range r.Criteria {
		ec := ports.EvaluationCriterion{Key: c.Key, Name: c.Name, Description: c.Description}
		for _, l := range c.Levels {
			ec.Levels = append(ec.Levels, ports.EvaluationLevel{Code: l.Code, Label: l.Label, Descriptor: l.Descriptor})
		}
		in.Criteria = append(in.Criteria, ec)
	}
	return in
}

func toEvaluation(out ports.EvaluationOutput) lit.Evaluation {
	ev := lit.Evaluation{Strengths: out.Strengths, Difficulties: out.Difficulties, NextSteps: out.NextSteps,
		RewriteGuidance: out.RewriteGuidance, OffTopic: out.OffTopic, OffGenre: out.OffGenre}
	for _, c := range out.Criteria {
		cr := lit.CriterionResult{Key: c.CriterionKey, LevelCode: c.LevelCode, Justification: c.Justification, Feedback: c.Feedback,
			Confidence: c.Confidence, Insufficient: c.InsufficientInformation}
		for _, e := range c.Evidence {
			cr.Evidence = append(cr.Evidence, lit.Evidence{Quote: e.Quote, Comment: e.Comment})
		}
		ev.Criteria = append(ev.Criteria, cr)
	}
	return ev
}

// runEvaluate corrige uma versão (Entrega H). A rubrica é a versão fixada na
// atividade, inclusive na reescrita (RE-03).
func (s *Service) runEvaluate(ctx context.Context, j *lit.Job) error {
	sub, err := s.subs.FindWritingSubmission(ctx, j.TenantID, j.SubmissionID)
	if err != nil {
		return err
	}
	if _, err := s.results.FindLiteracyResultByVersion(ctx, j.TenantID, j.VersionID); err == nil {
		return nil // já corrigida (tarefa repetida depois de queda)
	}
	v, err := s.subs.FindWritingVersion(ctx, j.TenantID, j.VersionID)
	if err != nil {
		return err
	}
	a, err := s.activities.FindActivity(ctx, j.TenantID, sub.ActivityID)
	if err != nil {
		return err
	}
	r, err := s.rubrics.FindRubricVersion(ctx, j.TenantID, a.RubricID, a.RubricVersion)
	if err != nil {
		return err
	}
	if s.ai == nil {
		return lessonplan.AIUnavailable(nil)
	}
	sub.MarkStatus(lit.SubmissionEvaluating, "", s.clock.Now())
	_ = s.subs.UpdateWritingSubmission(ctx, sub)

	feature := usage.FeatureLiteracyEvaluate
	if r.IsENEM() {
		feature = usage.FeatureLiteracyEnem
	}
	aictx := usage.WithOrigin(ctx, usage.Origin{TenantID: j.TenantID, UserID: j.ChargedTo, Feature: feature})
	out, err := s.ai.EvaluateWriting(aictx, evaluationInput(a, r, v.Content))
	if err != nil {
		return err
	}
	ev, err := lit.BuildEvaluation(r, v.Content, toEvaluation(out))
	if err != nil {
		var inv *lit.InvalidEvaluation
		if errors.As(err, &inv) {
			return lessonplan.AIInvalidOutput(inv.Reason, nil)
		}
		return err
	}
	meta := lit.ModelMetadata{Provider: "anthropic", Model: out.Model, PromptName: out.PromptName, PromptHash: out.PromptHash, TraceID: j.TraceID}
	res, err := lit.NewAssessment(s.ids.NewID("lar"), sub, v, r, ev, meta, s.clock.Now())
	if err != nil {
		return err
	}
	if err := s.results.InsertLiteracyResult(ctx, res); err != nil && lessonplan.CodeOf(err) != lessonplan.CodeConflict {
		return err
	}
	sub.MarkStatus(lit.SubmissionCompleted, "", s.clock.Now())
	if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
		return err
	}
	s.notifyPending(ctx, a)
	return nil
}

// notifyPending avisa o professor das correções esperando revisão, um aviso
// por atividade com a contagem (RV-08).
func (s *Service) notifyPending(ctx context.Context, a *lit.Activity) {
	if s.notify == nil {
		return
	}
	pending, err := s.results.ListLiteracyResults(ctx, a.TenantID, ports.ResultFilter{ActivityIDs: []string{a.ID}, Status: lit.ReviewPending})
	if err != nil || len(pending) == 0 {
		return
	}
	now := s.clock.Now()
	key := "literacy_pending:" + a.ID
	n, err := s.notify.FindNotification(ctx, a.TenantID, a.AuthorID, key)
	if err == nil && n != nil {
		n.Count, n.UpdatedAt = len(pending), now
		_ = s.notify.UpdateNotification(ctx, n)
		return
	}
	_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: a.TenantID, UserID: a.AuthorID, Key: key,
		Kind: notification.KindLiteracyPending, Title: "Correções para revisar", Body: a.Prompt.Title,
		Reason: "A IA sugeriu correções que esperam a sua revisão.", Link: "/letramento/producao-textual", Count: len(pending), CreatedAt: now, UpdatedAt: now})
}

// runTranscribe é a transcrição do manuscrito (Entrega F).
func (s *Service) runTranscribe(ctx context.Context, j *lit.Job) error {
	return s.transcribe(ctx, j)
}

// RetrySubmission põe de volta na fila a correção que morreu (JB-04), a
// pedido do professor dono da atividade.
func (s *Service) RetrySubmission(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, err
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	a, err := s.canSeeSubmission(ctx, actor, sub)
	if err != nil {
		return nil, err
	}
	if sub.Status != lit.SubmissionFailed {
		return nil, lessonplan.Conflict("só produção com falha volta para a fila")
	}
	j, err := s.jobs.LatestLiteracyJob(ctx, actor.TenantID, sub.ID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		// Falha sem tarefa (dado antigo ou importado): começa uma correção nova.
		sub.MarkStatus(lit.SubmissionSubmitted, "", s.clock.Now())
		if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
			return nil, err
		}
		if _, err := s.CorrectWithAI(ctx, actor, []string{sub.ID}); err != nil {
			return nil, err
		}
		return s.subs.FindWritingSubmission(ctx, actor.TenantID, sub.ID)
	}
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	j.Retry(now)
	if !j.Charged && s.packs != nil {
		j.ChargedTo = a.AuthorID
		if ok, err := s.reserve(ctx, j, j.ChargeKey+":retry"); err != nil {
			return nil, err
		} else if !ok {
			j.WaitPack(now)
		}
	}
	if err := s.jobs.UpdateLiteracyJob(ctx, j); err != nil {
		return nil, err
	}
	sub.MarkStatus(lit.SubmissionSubmitted, "", now)
	if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
		return nil, err
	}
	s.Wake()
	return sub, nil
}
