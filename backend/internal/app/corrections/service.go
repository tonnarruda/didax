// Package corrections orquestra correções de atividades.
package corrections

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/correction"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia submissões do professor.
type Service struct {
	repo  ports.CorrectionRepository
	ai    ports.CorrectionAI
	clock sys.Clock
	ids   sys.IDGen
}
type ListFilter = ports.CorrectionFilter

// New monta o serviço de correções.
func New(repo ports.CorrectionRepository, ai ports.CorrectionAI, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, ai: ai, clock: clock, ids: ids}
}

// Create cria uma submissão.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in correction.Input) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem criar correções")
	}
	value, err := correction.New(s.ids.NewID("sub"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Get busca uma submissão visível ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindSubmissionByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if value.OwnerID != actor.UserID && !lessonplan.CanViewTenant(actor) {
		return nil, lessonplan.NotFound("submissão não encontrada")
	}
	return value, nil
}

// List lista submissões visíveis ao ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	return s.repo.ListSubmissions(ctx, actor.TenantID, lessonplan.ReadOwnerFilter(actor), filter)
}

// Grade corrige uma submissão.
func (s *Service) Grade(ctx context.Context, actor lessonplan.Actor, id string, score float64, feedback string) (*correction.Submission, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem corrigir submissões")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := value.Grade(score, feedback, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateSubmission(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// SuggestFeedback sugere feedback por IA sem alterar a submissão.
func (s *Service) SuggestFeedback(ctx context.Context, actor lessonplan.Actor, id string) (string, error) {
	if err := actor.Validate(); err != nil {
		return "", err
	}
	if !lessonplan.CanCreate(actor) {
		return "", lessonplan.Forbidden("apenas professores podem sugerir feedback")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return "", err
	}
	if s.ai == nil {
		return "", lessonplan.AIUnavailable(nil)
	}
	feedback, err := s.ai.SuggestFeedback(ctx, ports.FeedbackInput{StudentName: value.StudentName, Answers: value.Answers})
	if err != nil {
		return "", lessonplan.PreserveAIError(err)
	}
	return feedback, nil
}
