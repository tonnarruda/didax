// Package questions executa o banco de questões.
package questions

import (
	"context"
	"errors"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/question"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é questão inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Store persiste questões.
type Store interface {
	InsertQuestion(ctx context.Context, value question.Question) error
	UpdateQuestion(ctx context.Context, value question.Question) error
	FindQuestion(ctx context.Context, tenantID, id string) (question.Question, error)
	ListQuestions(ctx context.Context, tenantID string) ([]question.Question, error)
	DeleteQuestion(ctx context.Context, tenantID, id string) error
}

// Query filtra a lista.
type Query struct {
	Text    string
	Type    string
	Subject string
	Grade   string
}

// GenerateInput é o pedido de geração.
type GenerateInput struct {
	Subject    string
	Grade      string
	Theme      string
	Count      int
	Type       question.Type
	Difficulty question.Difficulty
	SkillCodes []string
}

// Service executa as regras da Fase 5.
type Service struct {
	store   Store
	campus  *campus.Service
	catalog *bncc.Catalog
	ai      ai.QuestionEngine
	clock   sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, catalog *bncc.Catalog, engine ai.QuestionEngine, clock sys.Clock) *Service {
	if engine == nil {
		engine = ai.Fake{}
	}
	return &Service{store: store, campus: campusSvc, catalog: catalog, ai: engine, clock: clock}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canManage(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin
}

func canSeeAll(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleCoordinator || role == identity.RoleAdmin
}

// Create grava uma questão.
func (s *Service) Create(ctx context.Context, actor campus.Actor, in question.Input) (question.Question, error) {
	if !canManage(actor) {
		return question.Question{}, ErrForbidden
	}
	if err := s.checkSkills(in.SkillCodes); err != nil {
		return question.Question{}, err
	}
	item, err := question.New(sys.NewID(), actor.TenantID, actor.UserID, in, s.clock.Now())
	if err != nil {
		return question.Question{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertQuestion(ctx, *item); err != nil {
		return question.Question{}, err
	}
	return *item, nil
}

// List lista as questões visíveis.
func (s *Service) List(ctx context.Context, actor campus.Actor, query Query) ([]question.Question, error) {
	if !canManage(actor) {
		return nil, ErrForbidden
	}
	items, err := s.store.ListQuestions(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []question.Question{}
	for _, item := range items {
		if !s.visible(actor, item) {
			continue
		}
		if query.Type != "" && string(item.Type) != query.Type {
			continue
		}
		if query.Subject != "" && !strings.EqualFold(item.Subject, query.Subject) {
			continue
		}
		if query.Grade != "" && item.Grade != query.Grade {
			continue
		}
		if query.Text != "" && !strings.Contains(strings.ToLower(item.Prompt+" "+item.Subject), strings.ToLower(query.Text)) {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Get devolve a questão se o ator puder vê-la.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (question.Question, error) {
	if !canManage(actor) {
		return question.Question{}, ErrForbidden
	}
	item, err := s.store.FindQuestion(ctx, actor.TenantID, id)
	if err != nil || !s.visible(actor, item) {
		return question.Question{}, ErrNotFound
	}
	return item, nil
}

// Update edita a questão.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, patch question.Patch) (question.Question, error) {
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return question.Question{}, err
	}
	if patch.SkillCodes != nil {
		if err := s.checkSkills(*patch.SkillCodes); err != nil {
			return question.Question{}, err
		}
	}
	if err := item.Update(patch, s.clock.Now()); err != nil {
		return question.Question{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateQuestion(ctx, item); err != nil {
		return question.Question{}, err
	}
	return item, nil
}

// Delete apaga a questão.
func (s *Service) Delete(ctx context.Context, actor campus.Actor, id string) error {
	if _, err := s.Get(ctx, actor, id); err != nil {
		return err
	}
	return s.store.DeleteQuestion(ctx, actor.TenantID, id)
}

// Generate cria questões com IA.
func (s *Service) Generate(ctx context.Context, actor campus.Actor, in GenerateInput) ([]question.Question, error) {
	if !canManage(actor) {
		return nil, ErrForbidden
	}
	if strings.TrimSpace(in.Theme) == "" || strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Grade) == "" || in.Count < 1 || in.Count > 20 {
		return nil, ErrValidation
	}
	if err := s.checkSkills(in.SkillCodes); err != nil {
		return nil, err
	}
	generated, err := s.ai.GenerateQuestions(ctx, ai.QuestionInput{
		Subject: in.Subject, Grade: in.Grade, Theme: in.Theme, Count: in.Count,
		Type: in.Type, Difficulty: in.Difficulty, SkillCodes: in.SkillCodes,
	})
	if err != nil {
		return nil, err
	}
	out := make([]question.Question, 0, len(generated))
	for _, input := range generated {
		item, err := s.Create(ctx, actor, input)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Service) visible(actor campus.Actor, item question.Question) bool {
	if item.TenantID != actor.TenantID {
		return false
	}
	return canSeeAll(actor) || item.OwnerID == actor.UserID
}

func (s *Service) checkSkills(codes []string) error {
	if s.catalog == nil || len(codes) == 0 {
		return nil
	}
	for _, code := range codes {
		if len(s.catalog.Search(code, "", "", 1)) == 0 {
			return ErrValidation
		}
	}
	return nil
}
