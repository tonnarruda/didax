// Package library unifica a busca de conteúdos do professor.
package library

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// LibraryQuery contém os filtros da biblioteca.
type LibraryQuery struct {
	Type, Text, Subject, Grade string
	Limit                      int
}

// Item representa um conteúdo pesquisável.
type Item struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Subject   string    `json:"subject"`
	Grade     string    `json:"grade"`
	UpdatedAt time.Time `json:"updated_at"`
	Path      string    `json:"path"`
	// Status é a situação do conteúdo no módulo de origem (rascunho,
	// publicado…), para a lista mostrar o mesmo selo das telas de cada módulo.
	Status string `json:"status,omitempty"`
	// AwaitingReview marca o plano em rascunho enviado à coordenação ("Em
	// aprovação"), como na lista de Planos.
	AwaitingReview bool `json:"awaiting_review,omitempty"`
}

// Service pesquisa planos, avaliações e materiais.
type Service struct {
	plans       ports.Repository
	assessments ports.AssessmentRepository
	materials   ports.MaterialRepository
}

// New monta o serviço da biblioteca.
func New(plans ports.Repository, assessments ports.AssessmentRepository, materials ports.MaterialRepository) *Service {
	return &Service{plans: plans, assessments: assessments, materials: materials}
}

// Search devolve uma lista unificada, ordenada pela atualização mais recente.
func (s *Service) Search(ctx context.Context, actor lessonplan.Actor, q LibraryQuery) ([]Item, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	q.Type, q.Text, q.Subject, q.Grade = strings.TrimSpace(q.Type), strings.TrimSpace(q.Text), strings.TrimSpace(q.Subject), strings.TrimSpace(q.Grade)
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.Limit < 1 || q.Limit > 100 || (q.Type != "" && q.Type != "plan" && q.Type != "assessment" && q.Type != "material" && q.Type != "question") {
		return nil, lessonplan.Invalid("consulta da biblioteca inválida")
	}
	items := make([]Item, 0)
	if q.Type == "" || q.Type == "plan" {
		page, err := s.plans.List(ctx, actor, lessonplan.Query{Text: q.Text, Subject: q.Subject, Grade: q.Grade, Limit: q.Limit}.Normalize()) // sem lixeira e arquivados (M2)
		if err != nil {
			return nil, err
		}
		for _, value := range page.Items {
			items = append(items, Item{ID: value.ID, Type: "plan", Title: value.Info.Title, Subject: value.Info.Subject, Grade: value.Info.Grade, UpdatedAt: value.UpdatedAt, Path: "/lesson-plans/" + value.ID, Status: string(value.Status), AwaitingReview: value.AwaitingReview})
		}
	}
	if q.Type == "" || q.Type == "assessment" {
		// Mesmo recorte da lista de Avaliações: a coordenação acha pela busca o
		// que já vê no módulo (antes só via as próprias).
		values, err := s.assessments.ListAssessments(ctx, actor.TenantID, access.ListOwner(actor, access.Assessment), ports.AssessmentFilter{Text: q.Text, Subject: q.Subject, Grade: q.Grade})
		if err != nil {
			return nil, err
		}
		values = access.InScope(actor, values, func(a lessonplan.Actor, v *assessment.Assessment) bool { return a.SeesOwner(v.OwnerID) })
		for _, value := range values {
			items = append(items, Item{ID: value.ID, Type: "assessment", Title: value.Title, Subject: value.Subject, Grade: value.Grade, UpdatedAt: value.UpdatedAt, Path: "/assessments/" + value.ID, Status: string(value.Status)})
		}
	}
	// Sem Engajamento: pedir só materiais é 403; a busca geral os deixa de
	// fora (SPEC-022 MD-21).
	materialsOn := school.ModuleEnabled(ctx, school.ModuleEngajamento)
	if q.Type == "material" && !materialsOn {
		return nil, school.ErrModuleDisabled(school.ModuleEngajamento)
	}
	if materialsOn && (q.Type == "" || q.Type == "material") {
		// Mesmo recorte da lista de Materiais.
		values, err := s.materials.ListMaterials(ctx, actor.TenantID, access.ListOwner(actor, access.Material), ports.MaterialFilter{Text: q.Text, Subject: q.Subject, Grade: q.Grade})
		if err != nil {
			return nil, err
		}
		values = access.InScope(actor, values, func(a lessonplan.Actor, v *material.Material) bool { return a.SeesOwner(v.OwnerID) })
		for _, value := range values {
			items = append(items, Item{ID: value.ID, Type: "material", Title: value.Title, Subject: value.Subject, Grade: value.Grade, UpdatedAt: value.UpdatedAt, Path: "/materials/" + value.ID, Status: string(value.Status)})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	if len(items) > q.Limit {
		items = items[:q.Limit]
	}
	return items, nil
}
