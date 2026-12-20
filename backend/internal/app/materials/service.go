// Package materials executa o ciclo do material didático.
package materials

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/adapters/ai"
	"github.com/tonnarruda/didax/backend/internal/app/campus"
	"github.com/tonnarruda/didax/backend/internal/app/plans"
	"github.com/tonnarruda/didax/backend/internal/domain/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/domain/search"
	"github.com/tonnarruda/didax/backend/internal/domain/student"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
)

var (
	// ErrForbidden é ação fora do papel ou módulo desligado.
	ErrForbidden = errors.New("sem permissão")
	// ErrNotFound é material inexistente nesta escola.
	ErrNotFound = errors.New("não encontrado")
	// ErrValidation é entrada recusada.
	ErrValidation = errors.New("dados inválidos")
	// ErrConflict é regra de negócio impedindo a ação.
	ErrConflict = errors.New("conflito")
)

// Store persiste materiais e lê a escola, alunos e busca.
type Store interface {
	InsertMaterial(ctx context.Context, value material.Material) error
	UpdateMaterial(ctx context.Context, value material.Material) error
	FindMaterial(ctx context.Context, tenantID, id string) (material.Material, error)
	ListMaterials(ctx context.Context, tenantID string) ([]material.Material, error)
	DeleteMaterial(ctx context.Context, tenantID, id string) error
	FindSchoolByID(ctx context.Context, id string) (school.School, error)
	ListStudents(ctx context.Context, tenantID string) ([]student.Student, error)
	ListEnrollments(ctx context.Context, tenantID string) ([]student.Enrollment, error)
	InsertSearchDoc(ctx context.Context, value search.Doc) error
}

// Query filtra a lista.
type Query struct {
	Text   string
	Status string
	Type   string
}

// GenerateInput é o pedido de geração com IA.
type GenerateInput struct {
	Title    string
	Type     material.Type
	Subject  string
	Grade    string
	ClassIDs []string
	Outline  []string
}

// Service executa as regras da Fase 8.
type Service struct {
	store  Store
	campus *campus.Service
	plans  *plans.Service
	ai     ai.MaterialEngine
	clock  sys.Clock
}

// New monta o serviço.
func New(store Store, campusSvc *campus.Service, planSvc *plans.Service, engine ai.MaterialEngine, clock sys.Clock) *Service {
	if engine == nil {
		engine = ai.Fake{}
	}
	return &Service{store: store, campus: campusSvc, plans: planSvc, ai: engine, clock: clock}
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

// Create grava o rascunho.
func (s *Service) Create(ctx context.Context, actor campus.Actor, in material.Input) (material.Material, error) {
	if err := s.ready(ctx, actor); err != nil {
		return material.Material{}, err
	}
	if !canManage(actor) {
		return material.Material{}, ErrForbidden
	}
	return s.insert(ctx, actor, in, material.OriginManual)
}

// List lista os materiais visíveis.
func (s *Service) List(ctx context.Context, actor campus.Actor, query Query) ([]material.Material, error) {
	if err := s.ready(ctx, actor); err != nil {
		return nil, err
	}
	if !canManage(actor) && roleOf(actor) != identity.RoleStudent {
		return nil, ErrForbidden
	}
	items, err := s.store.ListMaterials(ctx, actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := []material.Material{}
	for _, item := range items {
		ok, err := s.visible(ctx, actor, item)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if query.Status != "" && string(item.Status) != query.Status {
			continue
		}
		if query.Type != "" && string(item.Type) != query.Type {
			continue
		}
		if query.Text != "" && !strings.Contains(strings.ToLower(item.Title+" "+item.Subject), strings.ToLower(query.Text)) {
			continue
		}
		if roleOf(actor) == identity.RoleStudent {
			item = item.StudentView()
		}
		out = append(out, item)
	}
	return out, nil
}

// Get devolve o material se o ator puder vê-lo.
func (s *Service) Get(ctx context.Context, actor campus.Actor, id string) (material.Material, error) {
	if err := s.ready(ctx, actor); err != nil {
		return material.Material{}, err
	}
	item, err := s.store.FindMaterial(ctx, actor.TenantID, id)
	if err != nil {
		return material.Material{}, ErrNotFound
	}
	ok, err := s.visible(ctx, actor, item)
	if err != nil {
		return material.Material{}, err
	}
	if !ok {
		return material.Material{}, ErrNotFound
	}
	if roleOf(actor) == identity.RoleStudent {
		return item.StudentView(), nil
	}
	return item, nil
}

// Update edita o material.
func (s *Service) Update(ctx context.Context, actor campus.Actor, id string, patch material.Patch) (material.Material, error) {
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return material.Material{}, err
	}
	if err := item.Update(patch, s.clock.Now()); err != nil {
		return material.Material{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateMaterial(ctx, item); err != nil {
		return material.Material{}, err
	}
	_ = s.index(ctx, item)
	return item, nil
}

// Delete apaga o material.
func (s *Service) Delete(ctx context.Context, actor campus.Actor, id string) error {
	if _, err := s.owned(ctx, actor, id); err != nil {
		return err
	}
	return s.store.DeleteMaterial(ctx, actor.TenantID, id)
}

// Generate cria o material com IA, inclusive slides.
func (s *Service) Generate(ctx context.Context, actor campus.Actor, in GenerateInput) (material.Material, error) {
	if err := s.ready(ctx, actor); err != nil {
		return material.Material{}, err
	}
	if !canManage(actor) {
		return material.Material{}, ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Grade) == "" {
		return material.Material{}, ErrValidation
	}
	generated, err := s.ai.GenerateMaterials(ctx, ai.MaterialInput{
		Title: in.Title, Type: string(in.Type), Subject: in.Subject, Grade: in.Grade, Outline: in.Outline,
	})
	if err != nil {
		return material.Material{}, err
	}
	generated.ClassIDs = in.ClassIDs
	return s.insert(ctx, actor, generated, material.OriginAI)
}

// CreateFromPlan monta o material a partir do plano.
func (s *Service) CreateFromPlan(ctx context.Context, actor campus.Actor, planID string, classIDs []string, kind material.Type) (material.Material, error) {
	if err := s.ready(ctx, actor); err != nil {
		return material.Material{}, err
	}
	if !canManage(actor) {
		return material.Material{}, ErrForbidden
	}
	if s.plans == nil {
		return material.Material{}, ErrValidation
	}
	plan, err := s.plans.Get(ctx, actor, planID)
	if err != nil {
		return material.Material{}, ErrNotFound
	}
	if kind == "" {
		kind = material.TypeSlides
	}
	outline := append([]string(nil), plan.Content.Objectives...)
	contextText := strings.Join(plan.Content.Objectives, "\n")
	generated, err := s.ai.GenerateMaterials(ctx, ai.MaterialInput{
		Title: plan.Info.Title, Type: string(kind), Subject: plan.Info.Subject, Grade: plan.Info.Grade,
		Outline: outline, Context: contextText,
	})
	if err != nil {
		return material.Material{}, err
	}
	generated.ClassIDs = classIDs
	generated.SourcePlanID = plan.ID
	generated.Title = plan.Info.Title
	generated.Subject = plan.Info.Subject
	generated.Grade = plan.Info.Grade
	return s.insert(ctx, actor, generated, material.OriginPlan)
}

// Publish libera o material para a turma.
func (s *Service) Publish(ctx context.Context, actor campus.Actor, id string) (material.Material, error) {
	item, err := s.owned(ctx, actor, id)
	if err != nil {
		return material.Material{}, err
	}
	if err := item.Publish(s.clock.Now()); err != nil {
		return material.Material{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.UpdateMaterial(ctx, item); err != nil {
		return material.Material{}, err
	}
	_ = s.index(ctx, item)
	return item, nil
}

// Export devolve o material em HTML.
func (s *Service) Export(ctx context.Context, actor campus.Actor, id string) (material.Export, error) {
	if err := s.ready(ctx, actor); err != nil {
		return material.Export{}, err
	}
	if !canManage(actor) {
		return material.Export{}, ErrForbidden
	}
	item, err := s.Get(ctx, actor, id)
	if err != nil {
		return material.Export{}, err
	}
	return material.Export{Title: item.Title, Subject: item.Subject, Grade: item.Grade, HTML: exportHTML(item)}, nil
}

func (s *Service) insert(ctx context.Context, actor campus.Actor, in material.Input, origin material.Origin) (material.Material, error) {
	item, err := material.New(sys.NewID(), actor.TenantID, actor.UserID, in, origin, s.clock.Now())
	if err != nil {
		return material.Material{}, errors.Join(ErrValidation, err)
	}
	if err := s.store.InsertMaterial(ctx, *item); err != nil {
		return material.Material{}, err
	}
	_ = s.index(ctx, *item)
	return *item, nil
}

func (s *Service) owned(ctx context.Context, actor campus.Actor, id string) (material.Material, error) {
	if err := s.ready(ctx, actor); err != nil {
		return material.Material{}, err
	}
	if !canManage(actor) {
		return material.Material{}, ErrForbidden
	}
	return s.Get(ctx, actor, id)
}

func (s *Service) visible(ctx context.Context, actor campus.Actor, item material.Material) (bool, error) {
	if item.TenantID != actor.TenantID {
		return false, nil
	}
	switch roleOf(actor) {
	case identity.RoleStudent:
		if item.Status != material.StatusPublished {
			return false, nil
		}
		return s.studentSees(ctx, actor, item)
	case identity.RoleProfessor:
		return item.OwnerID == actor.UserID, nil
	case identity.RoleCoordinator, identity.RoleAdmin:
		return canSeeAll(actor), nil
	default:
		return false, nil
	}
}

func (s *Service) studentSees(ctx context.Context, actor campus.Actor, item material.Material) (bool, error) {
	st, err := s.studentOf(ctx, actor)
	if err != nil {
		return false, nil
	}
	enrollments, err := s.store.ListEnrollments(ctx, actor.TenantID)
	if err != nil {
		return false, err
	}
	classes := map[string]bool{}
	for _, classID := range item.ClassIDs {
		classes[classID] = true
	}
	for _, enrollment := range enrollments {
		if enrollment.StudentID == st.ID && enrollment.Status == student.EnrollmentActive && classes[enrollment.ClassID] {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) studentOf(ctx context.Context, actor campus.Actor) (student.Student, error) {
	students, err := s.store.ListStudents(ctx, actor.TenantID)
	if err != nil {
		return student.Student{}, err
	}
	for _, item := range students {
		if item.UserID == actor.UserID {
			return item, nil
		}
	}
	return student.Student{}, ErrNotFound
}

func (s *Service) ready(ctx context.Context, actor campus.Actor) error {
	if actor.TenantID == "" {
		return ErrForbidden
	}
	sch, err := s.store.FindSchoolByID(ctx, actor.TenantID)
	if err != nil {
		return ErrNotFound
	}
	if !sch.HasModule(school.ModuleGestao) {
		return ErrForbidden
	}
	return nil
}

func (s *Service) index(ctx context.Context, item material.Material) error {
	return s.store.InsertSearchDoc(ctx, search.Doc{
		ID: item.ID, TenantID: item.TenantID, Kind: "material", Title: item.Title, Path: "/materiais/" + item.ID,
	})
}

func exportHTML(item material.Material) string {
	var body strings.Builder
	title := html.EscapeString(item.Title)
	body.WriteString(`<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>` + title + `</title></head><body>`)
	body.WriteString("<h1>" + title + "</h1>")
	if item.Subject != "" || item.Grade != "" {
		body.WriteString("<p>" + html.EscapeString(strings.TrimSpace(item.Subject+" · "+item.Grade)) + "</p>")
	}
	if len(item.Slides) > 0 {
		for i, slide := range item.Slides {
			fmt.Fprintf(&body, "<section><h2>%d. %s</h2>", i+1, html.EscapeString(slide.Title))
			if len(slide.Bullets) > 0 {
				body.WriteString("<ul>")
				for _, bullet := range slide.Bullets {
					body.WriteString("<li>" + html.EscapeString(bullet) + "</li>")
				}
				body.WriteString("</ul>")
			}
			body.WriteString("</section>")
		}
	} else {
		body.WriteString(`<div>` + html.EscapeString(item.Body) + `</div>`)
	}
	body.WriteString("</body></html>")
	return body.String()
}
