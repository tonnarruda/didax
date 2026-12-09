package home

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// CoordinatorStats contém contagens do conteúdo da escola. Turmas,
// professores e alunos vêm do serviço de indicadores (F1-10), que conta os
// vínculos das turmas, e não quem criou conteúdo.
type CoordinatorStats struct {
	Plans       int `json:"plans"`
	Assessments int `json:"assessments"`
	// Materials é nil sem o módulo Engajamento: o campo some (SPEC-022 MD-22).
	Materials *int `json:"materials,omitempty"`
}

// CoordinatorPlanCard resume um plano recente da escola.
type CoordinatorPlanCard struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subject   string `json:"subject"`
	Grade     string `json:"grade"`
	OwnerID   string `json:"owner_id"`
	UpdatedAt string `json:"updated_at"`
}

// CoordinatorAssessmentCard resume uma avaliação recente da escola.
type CoordinatorAssessmentCard struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subject   string `json:"subject"`
	Grade     string `json:"grade"`
	OwnerID   string `json:"owner_id"`
	UpdatedAt string `json:"updated_at"`
}

// CoordinatorPendingPlan resume um rascunho na fila de aprovação.
type CoordinatorPendingPlan struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Subject       string `json:"subject"`
	Grade         string `json:"grade"`
	OwnerID       string `json:"owner_id"`
	UpdatedAt     string `json:"updated_at"`
	ReviewComment string `json:"review_comment,omitempty"`
	ReviewDueAt   string `json:"review_due_at,omitempty"`
}

// CoordinatorResult é o payload de GET /v1/coordenador/home.
type CoordinatorResult struct {
	Stats             CoordinatorStats            `json:"stats"`
	RecentPlans       []CoordinatorPlanCard       `json:"recent_plans"`
	RecentAssessments []CoordinatorAssessmentCard `json:"recent_assessments"`
	PendingApprovals  []CoordinatorPendingPlan    `json:"pending_approvals"`
}

// awaitingReview lista toda a fila de aprovação, página a página.
func (s *Service) awaitingReview(ctx context.Context, actor lessonplan.Actor) ([]*lessonplan.Plan, error) {
	q := lessonplan.Query{
		Statuses: []lessonplan.Status{lessonplan.StatusDraft}, AwaitingReview: true,
		Limit: lessonplan.MaxLimit,
	}.Normalize()
	var out []*lessonplan.Plan
	for {
		page, err := s.plans.List(ctx, actor, q)
		if err != nil {
			return nil, err
		}
		out = append(out, page.Items...)
		if page.NextCursor == "" || len(page.Items) == 0 {
			return out, nil
		}
		cursor, err := lessonplan.DecodeCursor(page.NextCursor)
		if err != nil {
			return nil, err
		}
		q.Cursor = cursor
	}
}

// GetCoordinatorHome agrega indicadores e recentes da escola.
func (s *Service) GetCoordinatorHome(ctx context.Context, actor lessonplan.Actor) (*CoordinatorResult, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.SchoolOverview, access.View) {
		return nil, lessonplan.Forbidden("apenas coordenadores podem acessar esta visão")
	}

	owner := access.ListOwner(actor, access.SchoolOverview)
	// Normalize esconde lixeira e arquivados de "recentes" e do total (M2).
	page, err := s.plans.List(ctx, actor, lessonplan.Query{Limit: 50}.Normalize())
	if err != nil {
		return nil, err
	}
	// A fila tem consulta própria. Antes era filtrada dentro dos 50 planos
	// editados mais recentemente, e um plano enviado sumia da fila quando a
	// escola editava outros 50 depois dele (M2).
	queue, err := s.awaitingReview(ctx, actor)
	if err != nil {
		return nil, err
	}
	assessments, err := s.assessments.ListAssessments(ctx, actor.TenantID, owner, ports.AssessmentFilter{})
	if err != nil {
		return nil, err
	}
	// Recorte da coordenação (F1-01b): conteúdo dos professores das turmas dela.
	assessments = access.InScope(actor, assessments, func(a lessonplan.Actor, v *assessment.Assessment) bool { return a.SeesOwner(v.OwnerID) })
	// Sem Engajamento, os materiais não entram no resumo (SPEC-022 MD-22).
	var materialCount *int
	if school.ModuleEnabled(ctx, school.ModuleEngajamento) {
		materials, err := s.materials.ListMaterials(ctx, actor.TenantID, owner, ports.MaterialFilter{})
		if err != nil {
			return nil, err
		}
		materials = access.InScope(actor, materials, func(a lessonplan.Actor, v *material.Material) bool { return a.SeesOwner(v.OwnerID) })
		n := len(materials)
		materialCount = &n
	}
	recentPlans := make([]CoordinatorPlanCard, 0, 5)
	pending := make([]CoordinatorPendingPlan, 0)
	for i, p := range page.Items {
		if i < 5 {
			recentPlans = append(recentPlans, CoordinatorPlanCard{
				ID: p.ID, Title: p.Info.Title, Subject: p.Info.Subject, Grade: p.Info.Grade,
				OwnerID: p.OwnerID, UpdatedAt: p.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
			})
		}
	}
	for _, p := range queue {
		item := CoordinatorPendingPlan{
			ID: p.ID, Title: p.Info.Title, Subject: p.Info.Subject, Grade: p.Info.Grade,
			OwnerID: p.OwnerID, UpdatedAt: p.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
			ReviewComment: p.ReviewComment,
		}
		if p.ReviewDueAt != nil {
			item.ReviewDueAt = p.ReviewDueAt.UTC().Format("2006-01-02T15:04:05Z")
		}
		pending = append(pending, item)
	}
	recentAssessments := make([]CoordinatorAssessmentCard, 0, 5)
	for i, a := range assessments {
		if i < 5 {
			recentAssessments = append(recentAssessments, CoordinatorAssessmentCard{
				ID: a.ID, Title: a.Title, Subject: a.Subject, Grade: a.Grade,
				OwnerID: a.OwnerID, UpdatedAt: a.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
			})
		}
	}

	return &CoordinatorResult{
		Stats:       CoordinatorStats{Plans: int(page.Total), Assessments: len(assessments), Materials: materialCount},
		RecentPlans: recentPlans, RecentAssessments: recentAssessments,
		PendingApprovals: pending,
	}, nil
}
