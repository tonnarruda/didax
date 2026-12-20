// Package library unifica a busca de conteúdos da escola.
package library

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/assessments"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
)

var (
	// ErrForbidden é busca fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrValidation é consulta recusada.
	ErrValidation = errors.New("dados inválidos")
)

// Query contém os filtros da biblioteca.
type Query struct {
	Type, Text, Subject, Grade string
	Limit                      int
}

// Item representa um conteúdo pesquisável.
type Item struct {
	ID             string
	Type           string
	Title          string
	Subject        string
	Grade          string
	UpdatedAt      time.Time
	Path           string
	Status         string
	AwaitingReview bool
}

// Service pesquisa planos, avaliações e materiais.
type Service struct {
	plans       *plans.Service
	assessments *assessments.Service
	materials   *materials.Service
}

// New monta o serviço da biblioteca.
func New(planSvc *plans.Service, assessmentSvc *assessments.Service, materialSvc *materials.Service) *Service {
	return &Service{plans: planSvc, assessments: assessmentSvc, materials: materialSvc}
}

func roleOf(actor campus.Actor) identity.Role {
	if actor.Support {
		return identity.RoleAdmin
	}
	return actor.Role
}

func canSearch(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == identity.RoleProfessor || role == identity.RoleCoordinator || role == identity.RoleAdmin || role == identity.RoleDirector
}

// Search devolve uma lista unificada, ordenada pela atualização mais recente.
func (s *Service) Search(ctx context.Context, actor campus.Actor, q Query) ([]Item, error) {
	if !canSearch(actor) {
		return nil, ErrForbidden
	}
	q.Type, q.Text, q.Subject, q.Grade = strings.TrimSpace(q.Type), strings.TrimSpace(q.Text), strings.TrimSpace(q.Subject), strings.TrimSpace(q.Grade)
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.Limit < 1 || q.Limit > 100 || (q.Type != "" && q.Type != "plan" && q.Type != "assessment" && q.Type != "material") {
		return nil, ErrValidation
	}
	items := make([]Item, 0)
	if (q.Type == "" || q.Type == "plan") && s.plans != nil {
		values, err := s.plans.List(ctx, actor, plans.Query{Text: q.Text, Subject: q.Subject, Grade: q.Grade})
		if err != nil && !errors.Is(err, plans.ErrForbidden) {
			return nil, err
		}
		for _, value := range values {
			items = append(items, Item{ID: value.ID, Type: "plan", Title: value.Info.Title, Subject: value.Info.Subject, Grade: value.Info.Grade, UpdatedAt: value.UpdatedAt, Path: "/planos/" + value.ID, Status: string(value.Status), AwaitingReview: value.AwaitingReview})
		}
	}
	if (q.Type == "" || q.Type == "assessment") && s.assessments != nil {
		values, err := s.assessments.List(ctx, actor, assessments.Query{Text: q.Text})
		if err != nil && !errors.Is(err, assessments.ErrForbidden) {
			return nil, err
		}
		for _, value := range values {
			if q.Subject != "" && !strings.EqualFold(value.Subject, q.Subject) {
				continue
			}
			if q.Grade != "" && value.Grade != q.Grade {
				continue
			}
			if q.Text != "" && !strings.Contains(strings.ToLower(value.Title+" "+value.Subject), strings.ToLower(q.Text)) {
				continue
			}
			items = append(items, Item{ID: value.ID, Type: "assessment", Title: value.Title, Subject: value.Subject, Grade: value.Grade, UpdatedAt: value.UpdatedAt, Path: "/avaliacoes/" + value.ID, Status: string(value.Status)})
		}
	}
	if (q.Type == "" || q.Type == "material") && s.materials != nil {
		values, err := s.materials.List(ctx, actor, materials.Query{Text: q.Text})
		if err != nil && !errors.Is(err, materials.ErrForbidden) {
			return nil, err
		}
		for _, value := range values {
			if q.Subject != "" && !strings.EqualFold(value.Subject, q.Subject) {
				continue
			}
			if q.Grade != "" && value.Grade != q.Grade {
				continue
			}
			items = append(items, Item{ID: value.ID, Type: "material", Title: value.Title, Subject: value.Subject, Grade: value.Grade, UpdatedAt: value.UpdatedAt, Path: "/materiais/" + value.ID, Status: string(value.Status)})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	if len(items) > q.Limit {
		items = items[:q.Limit]
	}
	return items, nil
}
