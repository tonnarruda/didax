// Package plans executa o ciclo do plano de aula.
package plans

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/adapters/bncc"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é plano inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
	// ErrConflict é regra de negócio impedindo a ação.
	ErrConflict = errors.New("conflito")
)

// Store persiste planos, versões e aulas.
type Store interface {
	InsertPlan(ctx context.Context, value lessonplan.Plan) error
	UpdatePlan(ctx context.Context, value lessonplan.Plan) error
	FindPlan(ctx context.Context, tenantID, id string) (lessonplan.Plan, error)
	ListPlans(ctx context.Context, tenantID string) ([]lessonplan.Plan, error)
	DeletePlan(ctx context.Context, tenantID, id string) error
	InsertVersion(ctx context.Context, value lessonplan.Version) error
	ListVersions(ctx context.Context, tenantID, planID string) ([]lessonplan.Version, error)
	FindVersion(ctx context.Context, tenantID, planID string, number int) (lessonplan.Version, error)
	InsertLesson(ctx context.Context, value lessonplan.Lesson) error
	UpdateLesson(ctx context.Context, value lessonplan.Lesson) error
	FindLesson(ctx context.Context, tenantID, id string) (lessonplan.Lesson, error)
	ListLessons(ctx context.Context, tenantID, planID string) ([]lessonplan.Lesson, error)
	DeleteLesson(ctx context.Context, tenantID, id string) error
	InsertSearchDoc(ctx context.Context, value search.Doc) error
}

// Query filtra a lista de planos.
type Query struct {
	Text     string
	Status   string
	Subject  string
	Grade    string
	Favorite bool
	Shared   bool
}

// WizardInput é o pedido do wizard.
type WizardInput struct {
	Subject     string
	Grade       string
	Theme       string
	Duration    int
	Methodology string
	Answers     []string
}

// Onboarding diz se o professor ainda não tem plano.
type Onboarding struct {
	FirstAccess    bool `json:"first_access"`
	OwnedPlanCount int  `json:"owned_plan_count"`
}

// Service executa as regras da Fase 4.
type Service struct {
	store   Store
	campus  *campus.Service
	catalog *bncc.Catalog
	ai      ai.Engine
	clock   sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, catalog *bncc.Catalog, engine ai.Engine, clock sys.Clock) *Service {
	if engine == nil {
		engine = ai.Fake{}
	}
	return &Service{store: store, campus: campusSvc, catalog: catalog, ai: engine, clock: clock}
}

func roleOf(actor campus.Actor) lessonplan.Role {
	if actor.Support {
		return lessonplan.RoleAdmin
	}
	return lessonplan.Role(actor.Role)
}

func planActor(actor campus.Actor) lessonplan.Actor {
	return lessonplan.Actor{TenantID: actor.TenantID, UserID: actor.UserID, Role: roleOf(actor)}
}

func canWrite(actor campus.Actor) bool {
	role := roleOf(actor)
	return role == lessonplan.RoleProfessor || role == lessonplan.RoleCoordinator || role == lessonplan.RoleAdmin
}

func canRead(actor campus.Actor) bool {
	role := roleOf(actor)
	return canWrite(actor) || role == lessonplan.RoleDirector
}

// Create grava um plano manual.
func (s *Service) Create(ctx context.Context, actor campus.Actor, info lessonplan.Info, content lessonplan.Content) (lessonplan.Plan, error) {
	if !canWrite(actor) {
		return lessonplan.Plan{}, ErrForbidden
	}
	plan, err := lessonplan.New(sys.NewID(), actor.TenantID, actor.UserID, lessonplan.OriginManual, info, content, s.clock.Now())
	if err != nil {
		return lessonplan.Plan{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertPlan(ctx, *plan); err != nil {
		return lessonplan.Plan{}, err
	}
	if err := s.snapshot(ctx, *plan); err != nil {
		return lessonplan.Plan{}, err
	}
	_ = s.index(ctx, *plan)
	return *plan, nil
}

// List lista os planos visíveis.
func (s *Service) List(ctx context.Context, actor campus.Actor, query Query) ([]lessonplan.Plan, error) {
	if !canRead(actor) {
		return nil, ErrForbidden
	}
	items, err := s.store.ListPlans(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []lessonplan.Plan{}
	for _, item := range items {
		if !item.Can(planActor(actor), lessonplan.CapView) {
			continue
		}
		if query.Status != "" && string(item.Status) != query.Status {
			continue
		}
		if query.Status == "" && item.Status == lessonplan.StatusTrashed {
			continue
		}
		if query.Subject != "" && !strings.EqualFold(item.Info.Subject, query.Subject) {
			continue
		}
		if query.Grade != "" && item.Info.Grade != query.Grade {
			continue
		}
		if query.Favorite && !item.Favorite {
			continue
		}
		if query.Shared && !item.Shared {
			continue
		}
		if query.Text != "" && !strings.Contains(strings.ToLower(item.Info.Title+" "+item.Info.Subject), strings.ToLower(query.Text)) {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

// Get devolve o plano se o ator puder vê-lo.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (lessonplan.Plan, error) {
	plan, err := s.store.FindPlan(ctx, actor.TenantID, id)
	if err != nil || !plan.Can(planActor(actor), lessonplan.CapView) {
		return lessonplan.Plan{}, ErrNotFound
	}
	return plan, nil
}

// Update edita o plano.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, info lessonplan.Info, content lessonplan.Content) (lessonplan.Plan, error) {
	plan, err := s.owned(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	if err := plan.Apply(info, content, s.clock.Now()); err != nil {
		return lessonplan.Plan{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdatePlan(ctx, plan); err != nil {
		return lessonplan.Plan{}, err
	}
	if err := s.snapshot(ctx, plan); err != nil {
		return lessonplan.Plan{}, err
	}
	_ = s.index(ctx, plan)
	return plan, nil
}

// Submit envia para aprovação.
func (s *Service) Submit(ctx context.Context, actor campus.Actor, id string) error {
	plan, err := s.owned(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return err
	}
	if err := plan.Submit(s.clock.Now()); err != nil {
		return errors.Join(ErrConflict, err)
	}
	return s.store.UpdatePlan(ctx, plan)
}

// Approve publica o plano.
func (s *Service) Approve(ctx context.Context, actor campus.Actor, id, comment string) error {
	plan, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	if !plan.Can(planActor(actor), lessonplan.CapApprove) {
		return ErrForbidden
	}
	if err := plan.Approve(actor.UserID, comment, s.clock.Now()); err != nil {
		return errors.Join(ErrConflict, err)
	}
	if err := s.store.UpdatePlan(ctx, plan); err != nil {
		return err
	}
	_ = s.index(ctx, plan)
	return nil
}

// ReturnPlan devolve o plano.
func (s *Service) ReturnPlan(ctx context.Context, actor campus.Actor, id, comment string) error {
	plan, err := s.Get(ctx, actor, id)
	if err != nil {
		return err
	}
	if !plan.Can(planActor(actor), lessonplan.CapApprove) {
		return ErrForbidden
	}
	if err := plan.Return(actor.UserID, comment, s.clock.Now()); err != nil {
		return errors.Join(ErrConflict, err)
	}
	return s.store.UpdatePlan(ctx, plan)
}

// Duplicate copia o plano.
func (s *Service) Duplicate(ctx context.Context, actor campus.Actor, id string) (lessonplan.Plan, error) {
	src, err := s.Get(ctx, actor, id)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	if !canWrite(actor) {
		return lessonplan.Plan{}, ErrForbidden
	}
	info := src.Info
	info.Title = src.Info.Title + " (cópia)"
	plan, err := lessonplan.New(sys.NewID(), actor.TenantID, actor.UserID, lessonplan.OriginDuplicate, info, src.Content, s.clock.Now())
	if err != nil {
		return lessonplan.Plan{}, err
	}
	if err := s.store.InsertPlan(ctx, *plan); err != nil {
		return lessonplan.Plan{}, err
	}
	_ = s.snapshot(ctx, *plan)
	_ = s.index(ctx, *plan)
	return *plan, nil
}

// Archive arquiva o plano.
func (s *Service) Archive(ctx context.Context, actor campus.Actor, id string) error {
	return s.mutate(ctx, actor, id, func(plan *lessonplan.Plan) error { return plan.Archive(s.clock.Now()) })
}

// Unarchive desarquiva o plano.
func (s *Service) Unarchive(ctx context.Context, actor campus.Actor, id string) error {
	return s.mutate(ctx, actor, id, func(plan *lessonplan.Plan) error { return plan.Unarchive(s.clock.Now()) })
}

// Trash manda para a lixeira.
func (s *Service) Trash(ctx context.Context, actor campus.Actor, id string) error {
	return s.mutate(ctx, actor, id, func(plan *lessonplan.Plan) error { return plan.Trash(s.clock.Now()) })
}

// Restore tira da lixeira.
func (s *Service) Restore(ctx context.Context, actor campus.Actor, id string) error {
	plan, err := s.store.FindPlan(ctx, actor.TenantID, id)
	if err != nil || plan.OwnerID != actor.UserID && roleOf(actor) != lessonplan.RoleAdmin && roleOf(actor) != lessonplan.RoleCoordinator {
		return ErrNotFound
	}
	if err := plan.Restore(s.clock.Now()); err != nil {
		return errors.Join(ErrConflict, err)
	}
	return s.store.UpdatePlan(ctx, plan)
}

// Purge apaga de vez.
func (s *Service) Purge(ctx context.Context, actor campus.Actor, id string) error {
	plan, err := s.store.FindPlan(ctx, actor.TenantID, id)
	if err != nil || (plan.OwnerID != actor.UserID && roleOf(actor) != lessonplan.RoleAdmin && roleOf(actor) != lessonplan.RoleCoordinator) {
		return ErrNotFound
	}
	if plan.Status != lessonplan.StatusTrashed {
		return ErrConflict
	}
	return s.store.DeletePlan(ctx, actor.TenantID, id)
}

// Favorite marca ou desmarca o favorito.
func (s *Service) Favorite(ctx context.Context, actor campus.Actor, id string, on bool) error {
	return s.mutate(ctx, actor, id, func(plan *lessonplan.Plan) error {
		plan.Favorite = on
		plan.UpdatedAt = s.clock.Now()
		return nil
	})
}

// ShareSchool compartilha ou retira o plano da escola.
func (s *Service) ShareSchool(ctx context.Context, actor campus.Actor, id string, on bool) error {
	return s.mutate(ctx, actor, id, func(plan *lessonplan.Plan) error {
		plan.Shared = on
		plan.UpdatedAt = s.clock.Now()
		return nil
	})
}

// Versions lista o histórico.
func (s *Service) Versions(ctx context.Context, actor campus.Actor, id string) ([]lessonplan.Version, error) {
	if _, err := s.Get(ctx, actor, id); err != nil {
		return nil, err
	}
	return s.store.ListVersions(ctx, actor.TenantID, id)
}

// Version devolve um retrato.
func (s *Service) Version(ctx context.Context, actor campus.Actor, id string, number int) (lessonplan.Version, error) {
	if _, err := s.Get(ctx, actor, id); err != nil {
		return lessonplan.Version{}, err
	}
	item, err := s.store.FindVersion(ctx, actor.TenantID, id, number)
	if err != nil {
		return lessonplan.Version{}, ErrNotFound
	}
	return item, nil
}

// DiffVersions devolve dois retratos para comparação.
func (s *Service) DiffVersions(ctx context.Context, actor campus.Actor, id string, from, to int) (lessonplan.Version, lessonplan.Version, error) {
	left, err := s.Version(ctx, actor, id, from)
	if err != nil {
		return lessonplan.Version{}, lessonplan.Version{}, err
	}
	right, err := s.Version(ctx, actor, id, to)
	if err != nil {
		return lessonplan.Version{}, lessonplan.Version{}, err
	}
	return left, right, nil
}

// RestoreVersion volta o plano a um retrato.
func (s *Service) RestoreVersion(ctx context.Context, actor campus.Actor, id string, number int) (lessonplan.Plan, error) {
	version, err := s.Version(ctx, actor, id, number)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	return s.Update(ctx, actor, id, version.Info, version.Content)
}

// Schedule agenda a aula.
func (s *Service) Schedule(ctx context.Context, actor campus.Actor, planID, classID, date string) (lessonplan.Lesson, error) {
	if roleOf(actor) != lessonplan.RoleProfessor && roleOf(actor) != lessonplan.RoleAdmin {
		return lessonplan.Lesson{}, ErrForbidden
	}
	if _, err := s.Get(ctx, actor, planID); err != nil {
		return lessonplan.Lesson{}, err
	}
	if strings.TrimSpace(classID) == "" || strings.TrimSpace(date) == "" {
		return lessonplan.Lesson{}, ErrValidation
	}
	item := lessonplan.Lesson{ID: sys.NewID(), TenantID: actor.TenantID, PlanID: planID, ClassID: classID, Date: date, CreatedAt: s.clock.Now()}
	if err := s.store.InsertLesson(ctx, item); err != nil {
		return lessonplan.Lesson{}, err
	}
	return item, nil
}

// RecordLesson registra a aula dada.
func (s *Service) RecordLesson(ctx context.Context, actor campus.Actor, planID, lessonID, record string) error {
	if roleOf(actor) != lessonplan.RoleProfessor && roleOf(actor) != lessonplan.RoleAdmin {
		return ErrForbidden
	}
	if _, err := s.Get(ctx, actor, planID); err != nil {
		return err
	}
	item, err := s.store.FindLesson(ctx, actor.TenantID, lessonID)
	if err != nil || item.PlanID != planID {
		return ErrNotFound
	}
	item.Record = strings.TrimSpace(record)
	item.Done = true
	return s.store.UpdateLesson(ctx, item)
}

// Unschedule desmarca a aula.
func (s *Service) Unschedule(ctx context.Context, actor campus.Actor, planID, lessonID string) error {
	if roleOf(actor) != lessonplan.RoleProfessor && roleOf(actor) != lessonplan.RoleAdmin {
		return ErrForbidden
	}
	if _, err := s.Get(ctx, actor, planID); err != nil {
		return err
	}
	item, err := s.store.FindLesson(ctx, actor.TenantID, lessonID)
	if err != nil || item.PlanID != planID {
		return ErrNotFound
	}
	return s.store.DeleteLesson(ctx, actor.TenantID, lessonID)
}

// Lessons lista as aulas do plano.
func (s *Service) Lessons(ctx context.Context, actor campus.Actor, planID string) ([]lessonplan.Lesson, error) {
	if _, err := s.Get(ctx, actor, planID); err != nil {
		return nil, err
	}
	return s.store.ListLessons(ctx, actor.TenantID, planID)
}

// SearchBNCC busca habilidades.
func (s *Service) SearchBNCC(ctx context.Context, actor campus.Actor, q, subject, grade string) ([]bncc.Skill, error) {
	if !canWrite(actor) {
		return nil, ErrForbidden
	}
	if s.catalog == nil {
		return []bncc.Skill{}, nil
	}
	return s.catalog.Search(q, subject, grade, 20), nil
}

// Clarify devolve perguntas do wizard.
func (s *Service) Clarify(ctx context.Context, actor campus.Actor, in WizardInput) ([]string, error) {
	if !canWrite(actor) {
		return nil, ErrForbidden
	}
	return s.ai.Clarify(ctx, ai.Input{Subject: in.Subject, Grade: in.Grade, Theme: in.Theme, Duration: in.Duration, Methodology: in.Methodology, Answers: in.Answers})
}

// Generate cria o plano com IA.
func (s *Service) Generate(ctx context.Context, actor campus.Actor, in WizardInput) (lessonplan.Plan, error) {
	if !canWrite(actor) {
		return lessonplan.Plan{}, ErrForbidden
	}
	if strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Grade) == "" || strings.TrimSpace(in.Theme) == "" {
		return lessonplan.Plan{}, ErrValidation
	}
	out, err := s.ai.Generate(ctx, ai.Input{Subject: in.Subject, Grade: in.Grade, Theme: in.Theme, Duration: in.Duration, Methodology: in.Methodology, Answers: in.Answers})
	if err != nil {
		return lessonplan.Plan{}, err
	}
	info := lessonplan.Info{Title: out.Title, Subject: in.Subject, Grade: in.Grade, DurationMinutes: in.Duration}
	content := lessonplan.Content{Objectives: out.Objectives, Skills: out.Skills, Syllabus: out.Syllabus, Methodology: out.Methodology, Stages: out.Stages, Resources: out.Resources, Assessment: out.Assessment, Activities: out.Activities, Homework: out.Homework}
	plan, err := lessonplan.New(sys.NewID(), actor.TenantID, actor.UserID, lessonplan.OriginAI, info, content, s.clock.Now())
	if err != nil {
		return lessonplan.Plan{}, err
	}
	if err := s.store.InsertPlan(ctx, *plan); err != nil {
		return lessonplan.Plan{}, err
	}
	_ = s.snapshot(ctx, *plan)
	_ = s.index(ctx, *plan)
	return *plan, nil
}

// ApplyAI transforma o plano.
func (s *Service) ApplyAI(ctx context.Context, actor campus.Actor, id, action string) (lessonplan.Plan, error) {
	plan, err := s.owned(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	content, err := s.ai.Transform(ctx, plan, action)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	return s.Update(ctx, actor, id, plan.Info, content)
}

// Complete preenche o que falta no plano.
func (s *Service) Complete(ctx context.Context, actor campus.Actor, id string) (lessonplan.Plan, error) {
	return s.ApplyAI(ctx, actor, id, "complete")
}

// Adapt cria uma cópia adaptada.
func (s *Service) Adapt(ctx context.Context, actor campus.Actor, id, kind string) (lessonplan.Plan, error) {
	if !canWrite(actor) {
		return lessonplan.Plan{}, ErrForbidden
	}
	src, err := s.Get(ctx, actor, id)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	content, err := s.ai.Transform(ctx, src, "adapt_"+kind)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	info := src.Info
	info.Title = src.Info.Title + " (adaptado)"
	plan, err := lessonplan.New(sys.NewID(), actor.TenantID, actor.UserID, lessonplan.OriginAI, info, content, s.clock.Now())
	if err != nil {
		return lessonplan.Plan{}, err
	}
	if err := s.store.InsertPlan(ctx, *plan); err != nil {
		return lessonplan.Plan{}, err
	}
	_ = s.snapshot(ctx, *plan)
	return *plan, nil
}

// Sequence gera aulas seguintes.
func (s *Service) Sequence(ctx context.Context, actor campus.Actor, id string, count int) ([]lessonplan.Plan, error) {
	if !canWrite(actor) {
		return nil, ErrForbidden
	}
	src, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 2
	}
	out := []lessonplan.Plan{}
	for i := 1; i <= count; i++ {
		info := src.Info
		info.Title = fmt.Sprintf("%s — aula %d", src.Info.Title, i+1)
		plan, err := lessonplan.New(sys.NewID(), actor.TenantID, actor.UserID, lessonplan.OriginAI, info, src.Content, s.clock.Now())
		if err != nil {
			return nil, err
		}
		if err := s.store.InsertPlan(ctx, *plan); err != nil {
			return nil, err
		}
		_ = s.snapshot(ctx, *plan)
		out = append(out, *plan)
	}
	return out, nil
}

// Export devolve o plano em texto.
func (s *Service) Export(ctx context.Context, actor campus.Actor, id, format string) (string, error) {
	plan, err := s.Get(ctx, actor, id)
	if err != nil {
		return "", err
	}
	if !plan.Can(planActor(actor), lessonplan.CapExport) {
		return "", ErrForbidden
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s · %s\n\n", plan.Info.Title, plan.Info.Subject, plan.Info.Grade)
	for _, item := range plan.Content.Objectives {
		fmt.Fprintf(&b, "- %s\n", item)
	}
	if format == "html" {
		return "<article><h1>" + plan.Info.Title + "</h1><pre>" + b.String() + "</pre></article>", nil
	}
	return b.String(), nil
}

// Onboarding informa o primeiro acesso do professor.
func (s *Service) Onboarding(ctx context.Context, actor campus.Actor) (Onboarding, error) {
	if roleOf(actor) != lessonplan.RoleProfessor && roleOf(actor) != lessonplan.RoleAdmin {
		return Onboarding{}, nil
	}
	items, err := s.store.ListPlans(ctx, actor.TenantID)
	if err != nil {
		return Onboarding{}, err
	}
	count := 0
	for _, item := range items {
		if item.OwnerID == actor.UserID && item.Status != lessonplan.StatusTrashed {
			count++
		}
	}
	return Onboarding{FirstAccess: count == 0, OwnedPlanCount: count}, nil
}

// QueueItems devolve rascunhos e pendências para a home.
func (s *Service) QueueItems(ctx context.Context, actor campus.Actor) (drafts, pending []lessonplan.Plan, err error) {
	items, err := s.store.ListPlans(ctx, actor.TenantID)
	if err != nil {
		return nil, nil, err
	}
	for _, item := range items {
		if item.Status == lessonplan.StatusTrashed {
			continue
		}
		if item.OwnerID == actor.UserID && item.Status == lessonplan.StatusDraft && !item.AwaitingReview {
			drafts = append(drafts, item)
		}
		if item.AwaitingReview && item.Can(planActor(actor), lessonplan.CapView) {
			pending = append(pending, item)
		}
	}
	return drafts, pending, nil
}

func (s *Service) owned(ctx context.Context, actor campus.Actor, id string, cap lessonplan.Capability) (lessonplan.Plan, error) {
	plan, err := s.Get(ctx, actor, id)
	if err != nil {
		return lessonplan.Plan{}, err
	}
	if !plan.Can(planActor(actor), cap) {
		return lessonplan.Plan{}, ErrForbidden
	}
	return plan, nil
}

func (s *Service) mutate(ctx context.Context, actor campus.Actor, id string, fn func(*lessonplan.Plan) error) error {
	plan, err := s.owned(ctx, actor, id, lessonplan.CapEdit)
	if err != nil {
		return err
	}
	if err := fn(&plan); err != nil {
		return errors.Join(ErrConflict, err)
	}
	return s.store.UpdatePlan(ctx, plan)
}

func (s *Service) snapshot(ctx context.Context, plan lessonplan.Plan) error {
	return s.store.InsertVersion(ctx, lessonplan.Version{PlanID: plan.ID, Number: plan.Version, Info: plan.Info, Content: plan.Content, CreatedAt: s.clock.Now()})
}

func (s *Service) index(ctx context.Context, plan lessonplan.Plan) error {
	if plan.Status == lessonplan.StatusTrashed {
		return nil
	}
	return s.store.InsertSearchDoc(ctx, search.Doc{ID: plan.ID, TenantID: plan.TenantID, Kind: "plan", Title: plan.Info.Title, Path: "/planos/" + plan.ID})
}
