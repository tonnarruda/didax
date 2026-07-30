// Package questions orquestra o banco de questões.
package questions

import (
	"context"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia questões do professor.
type Service struct {
	repo  ports.QuestionRepository
	ai    ports.QuestionAI
	clock sys.Clock
	ids   sys.IDGen
}

// CreateInput contém os dados para criar uma questão.
type CreateInput = question.Input

// UpdateInput contém os campos alteráveis de uma questão.
type UpdateInput = question.Patch

// ListFilter contém os filtros da listagem.
type ListFilter = ports.QuestionFilter

// GenerateInput contém o briefing para geração.
type GenerateInput = ports.QuestionGeneration

// New monta o serviço de questões.
func New(repo ports.QuestionRepository, ai ports.QuestionAI, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, ai: ai, clock: clock, ids: ids}
}

// Create cria uma questão.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in CreateInput) (*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem criar questões")
	}
	value, err := question.New(s.ids.NewID("qst"), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertQuestion(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Get busca uma questão do ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindQuestionByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if value.OwnerID != actor.UserID {
		return nil, lessonplan.NotFound("questão não encontrada")
	}
	return value, nil
}

// List lista as questões do ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	return s.repo.ListQuestions(ctx, actor.TenantID, actor.UserID, filter)
}

// Update altera uma questão do ator.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, in UpdateInput) (*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar questões")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := value.Update(in, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateQuestion(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Delete remove uma questão do ator.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !lessonplan.CanCreate(actor) {
		return lessonplan.Forbidden("apenas professores podem remover questões")
	}
	if _, err := s.Get(ctx, actor, id); err != nil {
		return err
	}
	return s.repo.DeleteQuestion(ctx, actor.TenantID, id)
}

// Generate gera e persiste questões a partir de um briefing.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in GenerateInput) ([]*question.Question, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem gerar questões")
	}
	if strings.TrimSpace(in.Theme) == "" || strings.TrimSpace(in.Subject) == "" ||
		strings.TrimSpace(in.Grade) == "" || in.Count < 1 || in.Count > 50 {
		return nil, lessonplan.Invalid("briefing de geração inválido",
			lessonplan.FieldError{Field: "theme", Reason: "required"},
			lessonplan.FieldError{Field: "subject", Reason: "required"},
			lessonplan.FieldError{Field: "grade", Reason: "required"},
			lessonplan.FieldError{Field: "count", Reason: "between_1_and_50"})
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	generated, err := s.ai.GenerateQuestions(ctx, in)
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	if len(generated) != in.Count {
		return nil, lessonplan.AIInvalidOutput("quantidade de questões divergente", nil)
	}
	out := make([]*question.Question, 0, len(generated))
	for _, item := range generated {
		value, err := question.New(s.ids.NewID("qst"), actor.TenantID, actor.UserID, item, s.clock.Now())
		if err != nil {
			return nil, lessonplan.AIInvalidOutput("questão inválida", err)
		}
		if err := s.repo.InsertQuestion(ctx, value); err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}
