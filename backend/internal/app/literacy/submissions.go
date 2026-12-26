package literacy

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/app/privacy"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/classroom"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	lit "github.com/tonnarruda/didax/backend/internal/domain/literacy"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Produção do aluno (SPEC-023 Entrega E).

func (s *Service) submissionsReady() error {
	if err := s.activitiesReady(); err != nil {
		return err
	}
	if s.subs == nil || s.jobs == nil || s.results == nil {
		return lessonplan.Internal("produções do Letramento indisponíveis", nil)
	}
	return nil
}

// studentContext acha a atividade visível ao aluno e a turma dele nela.
func (s *Service) studentContext(ctx context.Context, actor lessonplan.Actor, activityID string) (*lit.Activity, *classroom.Class, error) {
	a, err := s.GetActivity(ctx, actor, activityID)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range a.ClassIDs {
		c, err := s.classes.FindClassByID(ctx, actor.TenantID, id)
		if err == nil && c.Enrolls(actor) {
			return a, c, nil
		}
	}
	return nil, nil, lessonplan.NotFound("atividade não encontrada")
}

func studentName(c *classroom.Class, id string) string {
	for _, st := range c.Students {
		if st.ID == id {
			return st.Name
		}
	}
	return ""
}

// OpenSubmission abre (ou retoma) a produção do aluno na atividade (ED-01).
func (s *Service) OpenSubmission(ctx context.Context, actor lessonplan.Actor, activityID string) (*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("só o aluno escreve a própria produção")
	}
	a, c, err := s.studentContext(ctx, actor, activityID)
	if err != nil {
		return nil, err
	}
	if sub, err := s.subs.FindStudentWritingSubmission(ctx, actor.TenantID, a.ID, actor.UserID); err == nil {
		return sub, nil
	} else if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
		return nil, err
	}
	sub := lit.NewSubmission(s.ids.NewID("wsb"), actor.TenantID, a.ID, actor.UserID, studentName(c, actor.UserID), c.ID, s.clock.Now())
	if a.TimeLimitMinutes > 0 {
		now := s.clock.Now()
		sub.StartedAt = &now // o relógio do simulado começa ao abrir (EN-05)
	}
	if err := s.subs.InsertWritingSubmission(ctx, sub); err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeConflict { // duas abas abriram juntas
			return s.subs.FindStudentWritingSubmission(ctx, actor.TenantID, a.ID, actor.UserID)
		}
		return nil, err
	}
	return sub, nil
}

// ownSubmission carrega a produção do próprio aluno.
func (s *Service) ownSubmission(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleStudent || sub.StudentID != actor.UserID {
		return nil, lessonplan.NotFound("produção não encontrada")
	}
	return sub, nil
}

// SaveDraft grava o rascunho (ED-03, ED-05).
func (s *Service) SaveDraft(ctx context.Context, actor lessonplan.Actor, id, content string, expectedVersion int) (*lit.Submission, error) {
	sub, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if !sub.Rewriting {
		a, err := s.activities.FindActivity(ctx, actor.TenantID, sub.ActivityID)
		if err != nil {
			return nil, err
		}
		if a.TimeIsUp(sub.StartedAt, s.clock.Now()) {
			return nil, lessonplan.Conflict("o tempo da prova acabou: envie o que já foi salvo")
		}
	}
	if err := sub.SaveDraft(content, expectedVersion, s.clock.Now()); err != nil {
		return nil, err
	}
	return sub, s.subs.UpdateWritingSubmission(ctx, sub)
}

// Submit envia a produção digital (ou a reescrita) e cria a versão (ED-06).
// A correção por IA é ação do professor (D-18: CorrectWithAI).
func (s *Service) Submit(ctx context.Context, actor lessonplan.Actor, id string) (*lit.Submission, error) {
	sub, err := s.ownSubmission(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	a, err := s.activities.FindActivity(ctx, actor.TenantID, sub.ActivityID)
	if err != nil {
		return nil, err
	}
	if sub.InputType == lit.InputHandwritten && !sub.Rewriting {
		return sub, s.submitHandwritten(ctx, sub, a)
	}
	late := false
	if !sub.Rewriting {
		if !a.AllowsMode(lit.ModeDigital) {
			return nil, lessonplan.Invalid("esta atividade só aceita entrega manuscrita", lessonplan.FieldError{Field: "mode", Reason: "not_allowed"})
		}
		if late, err = a.AcceptsSubmission(s.clock.Now()); err != nil {
			return nil, err
		}
	}
	v, err := sub.Submit(s.ids.NewID("wvr"), late, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.subs.InsertWritingVersion(ctx, v); err != nil {
		return nil, err
	}
	return sub, s.subs.UpdateWritingSubmission(ctx, sub)
}

// SubmissionView é a produção com as versões e as correções que o ator pode ver.
type SubmissionView struct {
	Submission *lit.Submission
	Versions   []*lit.Version
	Results    []*lit.AssessmentResult
	Job        *lit.Job
}

// canSeeSubmission: o aluno dono; o professor dono da atividade; a gestão
// (coordenação: só das turmas do recorte).
func (s *Service) canSeeSubmission(ctx context.Context, actor lessonplan.Actor, sub *lit.Submission) (*lit.Activity, error) {
	a, err := s.activities.FindActivity(ctx, actor.TenantID, sub.ActivityID)
	if err != nil {
		return nil, err
	}
	switch {
	case actor.Role == lessonplan.RoleStudent && sub.StudentID == actor.UserID:
		return a, nil
	case actor.Role == lessonplan.RoleStudent:
	case !seesSubmission(actor, sub):
	case access.ScopeFor(actor, access.Literacy, access.View) == access.Tenant:
		return a, nil
	case a.AuthorID == actor.UserID:
		return a, nil
	}
	return nil, lessonplan.NotFound("produção não encontrada")
}

// GetSubmission devolve a produção. O aluno vê só as correções publicadas, e
// só a parte publicada (RV-06).
func (s *Service) GetSubmission(ctx context.Context, actor lessonplan.Actor, id string) (*SubmissionView, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	sub, err := s.subs.FindWritingSubmission(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.canSeeSubmission(ctx, actor, sub); err != nil {
		return nil, err
	}
	versions, err := s.subs.ListWritingVersions(ctx, actor.TenantID, sub.ID)
	if err != nil {
		return nil, err
	}
	f := ports.ResultFilter{SubmissionID: sub.ID}
	if actor.Role == lessonplan.RoleStudent || access.ScopeFor(actor, access.Literacy, access.Manage) == access.None {
		f.Status = lit.ReviewPublished
	}
	results, err := s.results.ListLiteracyResults(ctx, actor.TenantID, f)
	if err != nil {
		return nil, err
	}
	view := &SubmissionView{Submission: sub, Versions: versions, Results: results}
	if actor.Role != lessonplan.RoleStudent {
		if j, err := s.jobs.LatestLiteracyJob(ctx, actor.TenantID, sub.ID); err == nil {
			view.Job = j
		}
	}
	return view, nil
}

// ListActivitySubmissions lista as produções de uma atividade, para o
// professor dono ou a gestão.
func (s *Service) ListActivitySubmissions(ctx context.Context, actor lessonplan.Actor, activityID string) ([]*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if actor.Role == lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("sem permissão")
	}
	if _, err := s.GetActivity(ctx, actor, activityID); err != nil {
		return nil, err
	}
	list, err := s.subs.ListWritingSubmissions(ctx, actor.TenantID, ports.SubmissionFilter{ActivityID: activityID})
	if err != nil {
		return nil, err
	}
	return access.InScope(actor, list, seesSubmission), nil
}

// MySubmissions lista as produções do aluno (para a lista "Minhas produções").
func (s *Service) MySubmissions(ctx context.Context, actor lessonplan.Actor) ([]*lit.Submission, error) {
	if err := s.submissionsReady(); err != nil {
		return nil, err
	}
	if actor.Role != lessonplan.RoleStudent {
		return nil, lessonplan.Forbidden("sem permissão")
	}
	return s.subs.ListWritingSubmissions(ctx, actor.TenantID, ports.SubmissionFilter{StudentID: actor.UserID})
}

// ResultForVersion acha a correção da versão (para a lista do professor).
func (s *Service) ResultForVersion(ctx context.Context, tenantID, versionID string) (*lit.AssessmentResult, error) {
	if s.results == nil || versionID == "" {
		return nil, lessonplan.NotFound("correção não encontrada")
	}
	return s.results.FindLiteracyResultByVersion(ctx, tenantID, versionID)
}

// StudentWritings monta as produções do aluno para a exportação LGPD
// (OB-04): versões e feedbacks publicados, sem a resposta original da IA.
func (s *Service) StudentWritings(ctx context.Context, tenantID, studentID string) ([]privacy.ExportWriting, error) {
	if s.subs == nil {
		return []privacy.ExportWriting{}, nil
	}
	subs, err := s.subs.ListWritingSubmissions(ctx, tenantID, ports.SubmissionFilter{StudentID: studentID})
	if err != nil {
		return nil, err
	}
	out := make([]privacy.ExportWriting, 0, len(subs))
	for _, sub := range subs {
		w := privacy.ExportWriting{ActivityID: sub.ActivityID, HasPhotos: len(sub.FileKeys) > 0, Draft: sub.DraftContent, Transcription: sub.Transcription,
			Versions: []privacy.ExportWritingDraft{}, Feedbacks: []privacy.ExportWritingNote{}}
		if a, err := s.activities.FindActivity(ctx, tenantID, sub.ActivityID); err == nil {
			w.Title = a.Prompt.Title
		}
		versions, err := s.subs.ListWritingVersions(ctx, tenantID, sub.ID)
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			w.Versions = append(w.Versions, privacy.ExportWritingDraft{Number: v.Number, Content: v.Content, CreatedAt: v.CreatedAt})
		}
		results, err := s.results.ListLiteracyResults(ctx, tenantID, ports.ResultFilter{SubmissionID: sub.ID, Status: lit.ReviewPublished})
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			w.Feedbacks = append(w.Feedbacks, privacy.ExportWritingNote{VersionNumber: r.VersionNumber, Mastery: r.Mastery, Score: r.Score,
				Strengths: r.Final.Strengths, NextSteps: r.Final.NextSteps, Comment: r.TeacherComment, PublishedAt: r.PublishedAt})
		}
		out = append(out, w)
	}
	return out, nil
}
