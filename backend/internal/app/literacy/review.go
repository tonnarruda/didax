package literacy

import (
	"context"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/audit"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/domain/notification"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Revisão docente, publicação e reescrita (SPEC-023 Entregas I e J).

// PendingItem é uma correção na fila de revisão, com o contexto da tela.
type PendingItem struct {
	Result     *lit.AssessmentResult
	Submission *lit.Submission
	Activity   *lit.Activity
}

// PendingReviews é a fila de "Correções pendentes" do professor (RV-01): as
// que pedem atenção primeiro, depois as mais antigas. A administração vê as
// da escola.
func (s *Service) PendingReviews(ctx context.Context, actor lessonplan.Actor) ([]PendingItem, error) {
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
	if err != nil || len(acts) == 0 {
		return []PendingItem{}, err
	}
	byID := map[string]*lit.Activity{}
	ids := make([]string, 0, len(acts))
	for _, a := range acts {
		byID[a.ID] = a
		ids = append(ids, a.ID)
	}
	results, err := s.results.ListLiteracyResults(ctx, actor.TenantID, ports.ResultFilter{ActivityIDs: ids, Status: lit.ReviewPending})
	if err != nil {
		return nil, err
	}
	out := make([]PendingItem, 0, len(results))
	for _, r := range results {
		sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, r.SubmissionID)
		if err != nil {
			continue
		}
		out = append(out, PendingItem{Result: r, Submission: sub, Activity: byID[r.ActivityID]})
	}
	return out, nil
}

// ResultView é a correção com o texto avaliado e a rubrica usada.
type ResultView struct {
	Result     *lit.AssessmentResult
	Submission *lit.Submission
	Version    *lit.Version
	Rubric     *lit.Rubric
	Activity   *lit.Activity
}

// GetResult devolve a correção. O aluno só vê a dele, publicada (RV-06); o
// corte do que ele vê (sem ai_output nem confiança) é da camada HTTP.
func (s *Service) GetResult(ctx context.Context, actor lessonplan.Actor, id string) (*ResultView, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	r, err := s.results.FindLiteracyResult(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, r.SubmissionID)
	if err != nil {
		return nil, err
	}
	a, err := s.canSeeSubmission(ctx, actor, sub)
	if err != nil {
		return nil, err
	}
	if (actor.Role == lessonplan.RoleStudent || access.ScopeOf(actor.Role, access.Literacy, access.Manage) == access.None) && r.ReviewStatus != lit.ReviewPublished {
		return nil, lessonplan.NotFound("correção não encontrada")
	}
	v, err := s.subs.FindWritingVersion(ctx, actor.TenantID, r.VersionID)
	if err != nil {
		return nil, err
	}
	rub, err := s.rubrics.FindRubricVersion(ctx, actor.TenantID, r.RubricID, r.RubricVersion)
	if err != nil {
		return nil, err
	}
	return &ResultView{Result: r, Submission: sub, Version: v, Rubric: rub, Activity: a}, nil
}

// reviewable carrega a correção para o professor dono da atividade (ou a
// administração) mexer.
func (s *Service) reviewable(ctx context.Context, actor lessonplan.Actor, id string) (*ResultView, error) {
	if err := canManage(actor); err != nil {
		return nil, err
	}
	v, err := s.GetResult(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if access.ScopeOf(actor.Role, access.Literacy, access.Manage) != access.Tenant && v.Activity.AuthorID != actor.UserID {
		return nil, lessonplan.Forbidden("só o professor da atividade revisa a correção")
	}
	return v, nil
}

// ReviewResult aplica a revisão antes de publicar (RV-03).
func (s *Service) ReviewResult(ctx context.Context, actor lessonplan.Actor, id string, in lit.ReviewInput) (*ResultView, error) {
	v, err := s.reviewable(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := v.Result.Review(v.Rubric, in, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	return v, s.results.UpdateLiteracyResult(ctx, v.Result)
}

// PublishResult libera a correção ao aluno, com auditoria e aviso (RV-03,
// RV-04, RV-08).
func (s *Service) PublishResult(ctx context.Context, actor lessonplan.Actor, id string) (*ResultView, error) {
	v, err := s.reviewable(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := v.Result.Publish(actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.results.UpdateLiteracyResult(ctx, v.Result); err != nil {
		return nil, err
	}
	s.recordReview(ctx, actor, v, audit.LiteracyPublish, "")
	s.notifyFeedback(ctx, v)
	s.notifyPending(ctx, v.Activity)
	return v, nil
}

// PublishBatch publica várias correções de uma vez (RV-05). As que pedem
// atenção ficam de fora: precisam ser abertas uma a uma.
func (s *Service) PublishBatch(ctx context.Context, actor lessonplan.Actor, ids []string) (published []string, skipped []string, err error) {
	for _, id := range ids {
		v, err := s.reviewable(ctx, actor, id)
		if err != nil {
			skipped = append(skipped, id)
			continue
		}
		if v.Result.NeedsAttention || v.Result.ReviewStatus == lit.ReviewPublished {
			skipped = append(skipped, id)
			continue
		}
		if _, err := s.PublishResult(ctx, actor, id); err != nil {
			skipped = append(skipped, id)
			continue
		}
		published = append(published, id)
	}
	return published, skipped, nil
}

// ReviseResult corrige uma correção já publicada, com motivo (RV-03).
func (s *Service) ReviseResult(ctx context.Context, actor lessonplan.Actor, id string, in lit.ReviewInput, reason string) (*ResultView, error) {
	v, err := s.reviewable(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := v.Result.Revise(v.Rubric, in, reason, actor.UserID, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.results.UpdateLiteracyResult(ctx, v.Result); err != nil {
		return nil, err
	}
	s.recordReview(ctx, actor, v, audit.LiteracyRevise, reason)
	return v, nil
}

// recordReview vai para o histórico da escola com a origem "ia" e os
// critérios em que o professor mudou o nível sugerido (RV-04).
func (s *Service) recordReview(ctx context.Context, actor lessonplan.Actor, v *ResultView, action, reason string) {
	if s.audit == nil {
		return
	}
	changed := v.Result.ChangedFromAI()
	ai := map[string]string{}
	for _, c := range v.Result.AI.Criteria {
		ai[c.Key] = c.LevelLabel
	}
	var changes []audit.Change
	for _, c := range v.Result.Final.Criteria {
		for _, k := range changed {
			if k == c.Key {
				changes = append(changes, audit.Change{Field: c.Name, Before: ai[c.Key], After: c.LevelLabel})
			}
		}
	}
	changes = append(changes, audit.Change{Field: "Nota", After: fmt.Sprintf("%.1f", v.Result.Score)})
	label := v.Activity.Prompt.Title + " · " + v.Submission.StudentName
	var classes []string
	if v.Submission.ClassID != "" {
		classes = []string{v.Submission.ClassID}
	}
	s.audit.Record(ctx, actor, audit.Entry{Action: action, ClassIDs: classes, Target: "literacy_result:" + v.Result.ID,
		TargetLabel: label, Changes: changes, Reason: strings.TrimSpace(reason), Origin: audit.OriginAI})
}

func (s *Service) notifyFeedback(ctx context.Context, v *ResultView) {
	if s.notify == nil {
		return
	}
	now := s.clock.Now()
	_, _ = s.notify.AddNotification(ctx, &notification.Notification{TenantID: v.Result.TenantID, UserID: v.Submission.StudentID,
		Key: "literacy_feedback:" + v.Result.ID, Kind: notification.KindLiteracyFeedback, Title: "Sua produção foi corrigida",
		Body: v.Activity.Prompt.Title, Reason: "O professor publicou o feedback da sua produção.", Link: "/letramento/producao-textual",
		CreatedAt: now, UpdatedAt: now})
}

// StartRewrite reabre a produção para reescrita, a partir da última versão,
// depois da correção publicada (RE-01). A versão original não muda (RE-02) e
// a correção usa a mesma versão de rubrica da atividade (RE-03).
func (s *Service) StartRewrite(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, error) {
	sub, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	a, err := s.activities.FindActivity(ctx, actor.TenantID, sub.ActivityID)
	if err != nil {
		return nil, err
	}
	last, err := s.results.FindLiteracyResultByVersion(ctx, actor.TenantID, sub.CurrentVersionID)
	if err != nil || last.ReviewStatus != lit.ReviewPublished {
		return nil, lessonplan.Conflict("a reescrita abre depois que o professor publicar a correção")
	}
	v, err := s.subs.FindWritingVersion(ctx, actor.TenantID, sub.CurrentVersionID)
	if err != nil {
		return nil, err
	}
	if err := sub.StartRewrite(v.Content, a.MaxRewrites, s.clock.Now()); err != nil {
		return nil, err
	}
	return sub, s.subs.UpdateWritingSubmission(ctx, sub)
}
