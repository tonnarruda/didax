// Package home agrega os dados da página inicial.
package home

import (
	"context"
	"sort"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/aichat"
	"github.com/tonnarruda/didax/backend/internal/app/calendar"
	"github.com/tonnarruda/didax/backend/internal/app/library"
	"github.com/tonnarruda/didax/backend/internal/app/reports"
	appsettings "github.com/tonnarruda/didax/backend/internal/app/settings"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	domainchat "github.com/tonnarruda/didax/backend/internal/domain/aichat"
	"github.com/tonnarruda/didax/backend/internal/domain/assessment"
	"github.com/tonnarruda/didax/backend/internal/domain/calevent"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Result contém os dados consolidados da página inicial.
type Result struct {
	ContinueItems  []library.Item    `json:"continue_items"`
	Recent         []library.Item    `json:"recent"`
	UpcomingEvents []*calevent.Event `json:"upcoming_events"`
	Tip            domainchat.Tip    `json:"tip"`
	QuickActions   []string          `json:"quick_actions"`
	// ReturnedPlans são os planos do professor que a coordenação devolveu e
	// que ele ainda não reenviou, do mais recente para o mais antigo.
	ReturnedPlans []ReturnedPlan `json:"returned_plans"`
}

// ReturnedPlan é um plano devolvido, com o comentário da coordenação.
type ReturnedPlan struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Comment    string    `json:"comment"`
	ReturnedAt time.Time `json:"returned_at"`
}

// Service é a fachada da página inicial.
type Service struct {
	plans       ports.Repository
	assessments ports.AssessmentRepository
	materials   ports.MaterialRepository
	classes     ports.ClassRepository
	corrections ports.CorrectionRepository
	calendar    *calendar.Service
	reports     *reports.Service
	aichat      *aichat.Service
	settings    *appsettings.Service
	clock       sys.Clock
}

// New monta a fachada da página inicial.
func New(plans ports.Repository, assessments ports.AssessmentRepository, materials ports.MaterialRepository, classes ports.ClassRepository, corrections ports.CorrectionRepository, calendar *calendar.Service, reports *reports.Service, aichat *aichat.Service, settings *appsettings.Service, clock sys.Clock) *Service {
	return &Service{plans: plans, assessments: assessments, materials: materials, classes: classes, corrections: corrections, calendar: calendar, reports: reports, aichat: aichat, settings: settings, clock: clock}
}

// GetHome agrega rascunhos, recentes, agenda, indicadores, dica e ações rápidas.
func (s *Service) GetHome(ctx context.Context, actor lessonplan.Actor) (*Result, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	drafts, err := s.mixed(ctx, actor, true)
	if err != nil {
		return nil, err
	}
	recent, err := s.mixed(ctx, actor, false)
	if err != nil {
		return nil, err
	}
	now := s.clock.Now()
	events, err := s.calendar.List(ctx, actor, now, now.AddDate(0, 0, 7))
	if err != nil {
		return nil, err
	}
	tip, err := s.aichat.DailyTip(ctx, actor)
	if err != nil {
		return nil, err
	}
	prefs, err := s.settings.Get(ctx, actor)
	if err != nil {
		return nil, err
	}
	returned, err := s.returnedPlans(ctx, actor)
	if err != nil {
		return nil, err
	}
	return &Result{ContinueItems: drafts, Recent: recent, UpcomingEvents: events, Tip: tip, QuickActions: append([]string{}, prefs.QuickActions...),
		ReturnedPlans: returned}, nil
}

// returnedPlans só vale para o professor da escola com planos de aula.
func (s *Service) returnedPlans(ctx context.Context, actor lessonplan.Actor) ([]ReturnedPlan, error) {
	out := []ReturnedPlan{}
	if actor.Role != lessonplan.RoleProfessor || !school.ModuleEnabled(ctx, school.ModulePlanejamento) {
		return out, nil
	}
	page, err := s.plans.List(ctx, actor, lessonplan.Query{Statuses: []lessonplan.Status{lessonplan.StatusDraft}, Returned: true}.Normalize())
	if err != nil {
		return nil, err
	}
	for _, p := range page.Items {
		out = append(out, ReturnedPlan{ID: p.ID, Title: p.Info.Title, Comment: p.ReviewComment, ReturnedAt: p.ReviewedAt})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ReturnedAt.After(out[j].ReturnedAt) })
	return out, nil
}

func (s *Service) mixed(ctx context.Context, actor lessonplan.Actor, draftsOnly bool) ([]library.Item, error) {
	planQuery := lessonplan.Query{Limit: 20}.Normalize() // sem lixeira e arquivados (M2)
	assessmentFilter := ports.AssessmentFilter{}
	materialFilter := ports.MaterialFilter{}
	if draftsOnly {
		planQuery.Statuses = []lessonplan.Status{lessonplan.StatusDraft}
		assessmentFilter.Status = assessment.StatusDraft
		materialFilter.Status = material.StatusDraft
	}
	page, err := s.plans.List(ctx, actor, planQuery)
	if err != nil {
		return nil, err
	}
	assessments, err := s.assessments.ListAssessments(ctx, actor.TenantID, access.ListOwner(actor, access.Assessment), assessmentFilter)
	if err != nil {
		return nil, err
	}
	// Sem Materiais, a home não traz materiais (SPEC-022 MD-20).
	var materials []*material.Material
	if school.ModuleEnabled(ctx, school.ModuleMateriais) {
		materials, err = s.materials.ListMaterials(ctx, actor.TenantID, access.ListOwner(actor, access.Material), materialFilter)
		if err != nil {
			return nil, err
		}
	}
	items := make([]library.Item, 0, len(page.Items)+len(assessments)+len(materials))
	for _, value := range page.Items {
		items = append(items, library.Item{ID: value.ID, Type: "plan", Title: value.Info.Title, Subject: value.Info.Subject, Grade: value.Info.Grade, UpdatedAt: value.UpdatedAt, Path: "/lesson-plans/" + value.ID})
	}
	for _, value := range assessments {
		items = append(items, library.Item{ID: value.ID, Type: "assessment", Title: value.Title, Subject: value.Subject, Grade: value.Grade, UpdatedAt: value.UpdatedAt, Path: "/assessments/" + value.ID})
	}
	for _, value := range materials {
		items = append(items, library.Item{ID: value.ID, Type: "material", Title: value.Title, Subject: value.Subject, Grade: value.Grade, UpdatedAt: value.UpdatedAt, Path: "/materials/" + value.ID})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	if len(items) > 5 {
		items = items[:5]
	}
	return items, nil
}
