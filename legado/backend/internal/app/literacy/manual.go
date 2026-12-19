package literacy

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
)

// Correção pelo professor, sem IA (D-19).

// ManualForm é o que a tela de correção manual precisa: a produção, a
// atividade, o texto (vazio quando é só a foto) e a rubrica da atividade.
type ManualForm struct {
	Submission *lit.Submission
	Activity   *lit.Activity
	Text       string
	Rubric     *lit.Rubric
}

// ManualInput é a correção que o professor preenche.
type ManualInput struct {
	Criteria        []lit.CriterionResult // Key, LevelCode, Feedback
	Strengths       []string
	Difficulties    []string
	NextSteps       []string
	RewriteGuidance string
	TeacherComment  string
	Publish         bool
}

// manualTarget confere quem corrige e se a produção pode ser corrigida à mão:
// entregue (com ou sem texto), com a leitura da foto para conferir, ou com
// falha na correção; nunca com a IA trabalhando nela.
func (s *Service) manualTarget(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, *lit.Activity, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, nil, err
	}
	if err := canManage(actor); err != nil {
		return nil, nil, err
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, nil, err
	}
	a, err := s.canSeeSubmission(ctx, actor, sub)
	if err != nil || (a.AuthorID != actor.UserID && actor.Role != lessonplan.RoleAdmin) {
		return nil, nil, lessonplan.NotFound("produção não encontrada")
	}
	switch sub.Status {
	case lit.SubmissionSubmitted, lit.SubmissionAwaitingValidation, lit.SubmissionFailed:
	case lit.SubmissionCompleted:
		// A IA já corrigiu e ainda não foi publicada: o professor pode corrigir à mão no lugar.
		res, err := s.ResultForVersion(ctx, actor.TenantID, sub.CurrentVersionID)
		if err != nil || res.ReviewStatus == lit.ReviewPublished {
			return nil, nil, lessonplan.Conflict("esta redação já foi corrigida e publicada")
		}
	default:
		return nil, nil, lessonplan.Conflict("esta redação não está esperando correção")
	}
	if job := s.LatestJobStatus(ctx, actor.TenantID, sub.ID); job == string(lit.JobQueued) || job == string(lit.JobProcessing) {
		return nil, nil, lessonplan.Conflict("a IA está corrigindo esta redação: espere terminar")
	}
	return sub, a, nil
}

// GetManualForm monta a tela de correção manual.
func (s *Service) GetManualForm(ctx context.Context, actor lessonplan.Actor, id string) (*ManualForm, error) {
	sub, a, err := s.manualTarget(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	r, err := s.rubrics.FindRubricVersion(ctx, actor.TenantID, a.RubricID, a.RubricVersion)
	if err != nil {
		return nil, err
	}
	text := ""
	if sub.CurrentVersionID != "" {
		if v, err := s.subs.FindWritingVersion(ctx, actor.TenantID, sub.CurrentVersionID); err == nil {
			text = v.Content
		}
	} else if sub.Status == lit.SubmissionAwaitingValidation {
		text = sub.Transcription // leitura da IA, ainda não conferida: ajuda a ler a foto
	}
	return &ManualForm{Submission: sub, Activity: a, Text: text, Rubric: r}, nil
}

// SaveManualAssessment grava a correção feita pelo professor e, se pedido,
// publica para o aluno. Devolve a correção.
func (s *Service) SaveManualAssessment(ctx context.Context, actor lessonplan.Actor, id string, in ManualInput) (*lit.AssessmentResult, error) {
	sub, a, err := s.manualTarget(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	r, err := s.rubrics.FindRubricVersion(ctx, actor.TenantID, a.RubricID, a.RubricVersion)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	var v *lit.Version
	if sub.CurrentVersionID != "" {
		if v, err = s.subs.FindWritingVersion(ctx, actor.TenantID, sub.CurrentVersionID); err != nil {
			return nil, err
		}
	} else {
		v = sub.ManualVersion(s.ids.NewID("wvr"), now)
		if err := s.subs.InsertWritingVersion(ctx, v); err != nil {
			return nil, err
		}
	}
	ev := lit.Evaluation{Strengths: clean(in.Strengths), Difficulties: clean(in.Difficulties), NextSteps: clean(in.NextSteps),
		RewriteGuidance: strings.TrimSpace(in.RewriteGuidance)}
	for _, c := range in.Criteria {
		ev.Criteria = append(ev.Criteria, lit.CriterionResult{Key: c.Key, LevelCode: c.LevelCode, Feedback: strings.TrimSpace(c.Feedback), Confidence: 1})
	}
	ev, err = lit.BuildEvaluation(r, v.Content, ev)
	if err != nil {
		return nil, lessonplan.Invalid("escolha o nível de todos os critérios da rubrica", lessonplan.FieldError{Field: "criteria", Reason: "incomplete"})
	}
	// Uma correção por versão: se a IA já corrigiu (sem publicar), a do professor fica no lugar dela.
	existing, findErr := s.ResultForVersion(ctx, actor.TenantID, v.ID)
	var res *lit.AssessmentResult
	if findErr == nil {
		if err := existing.ReplaceManually(r, ev, now); err != nil {
			return nil, err
		}
		res = existing
	} else if res, err = lit.NewManualAssessment(s.ids.NewID("asr"), sub, v, r, ev, actor.UserID, now); err != nil {
		return nil, err
	}
	res.TeacherComment = strings.TrimSpace(in.TeacherComment)
	if in.Publish {
		if err := res.Publish(actor.UserID, now); err != nil {
			return nil, err
		}
	}
	if findErr == nil {
		err = s.results.UpdateLiteracyResult(ctx, res)
	} else {
		err = s.results.InsertLiteracyResult(ctx, res)
	}
	if err != nil {
		return nil, err
	}
	sub.MarkStatus(lit.SubmissionCompleted, "", now)
	if err := s.subs.UpdateWritingSubmission(ctx, sub); err != nil {
		return nil, err
	}
	// Tarefa de IA ainda esperando (sem crédito): encerra, para não cobrar depois por nada.
	if j, err := s.jobs.LatestLiteracyJob(ctx, actor.TenantID, sub.ID); err == nil && j.Status == lit.JobWaitingCredits {
		j.Done(now)
		_ = s.jobs.UpdateLiteracyJob(ctx, j)
	}
	if in.Publish {
		view := &ResultView{Result: res, Submission: sub, Version: v, Rubric: r, Activity: a}
		s.recordManual(ctx, actor, view)
		s.notifyFeedback(ctx, view)
	}
	return res, nil
}

// recordManual registra a publicação da correção manual no histórico da escola,
// com a origem "app" (feita na tela, sem IA) e a nota.
func (s *Service) recordManual(ctx context.Context, actor lessonplan.Actor, v *ResultView) {
	if s.audit == nil {
		return
	}
	var classes []string
	if v.Submission.ClassID != "" {
		classes = []string{v.Submission.ClassID}
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: audit.LiteracyPublish, ClassIDs: classes, Target: "literacy_result:" + v.Result.ID,
		TargetLabel: v.Activity.Prompt.Title + " · " + v.Submission.StudentName,
		Changes:     []audit.Change{{Field: "Correção", After: "feita pelo professor, sem IA"}, {Field: "Nota", After: fmt.Sprintf("%.1f", v.Result.Score)}},
		Origin:      audit.OriginApp})
}

func clean(list []string) []string {
	out := []string{}
	for _, x := range list {
		if t := strings.TrimSpace(x); t != "" {
			out = append(out, t)
		}
	}
	return out
}
