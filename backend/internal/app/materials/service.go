// Package materials orquestra materiais didáticos.
package materials

import (
	"context"
	"fmt"
	"html"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/pkg/sys"
	"github.com/tonnarruda/didax/backend/internal/ports"
)

// Service gerencia materiais do professor.
type Service struct {
	repo    ports.MaterialRepository
	ai      ports.MaterialAI
	clock   sys.Clock
	ids     sys.IDGen
	classes ports.ClassRepository
}

// SetClasses liga as turmas: o aluno lê material publicado das turmas em que
// está matriculado (BACKLOG P0-3).
func (s *Service) SetClasses(classes ports.ClassRepository) *Service {
	s.classes = classes
	return s
}

// studentClassIDs: turmas em que o aluno está matriculado.
func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) (map[string]bool, error) {
	out := map[string]bool{}
	if s.classes == nil {
		return out, nil
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	for _, c := range all {
		if c.HasStudent(actor.UserID) {
			out[c.ID] = true
		}
	}
	return out, nil
}

func visibleToStudent(m *material.Material, classIDs map[string]bool) bool {
	if m.Status != material.StatusPublished {
		return false
	}
	for _, id := range m.ClassIDs {
		if classIDs[id] {
			return true
		}
	}
	return false
}

type ListFilter = ports.MaterialFilter

// GenerateInput contém o briefing para geração.
type GenerateInput struct {
	Title             string
	Type              material.Type
	Subject, Grade    string
	ClassIDs, Outline []string
}

// HandoffSeed contém os dados recebidos de um plano.
type HandoffSeed struct {
	SourcePlanID, Title, Subject, Grade, IdempotencyKey string
	ClassIDs, Outline                                   []string
	Body                                                string
	Type                                                material.Type
}

// Export contém o arquivo HTML exportado.
type Export struct {
	Filename, ContentType string
	Body                  []byte
}

// New monta o serviço de materiais.
func New(repo ports.MaterialRepository, ai ports.MaterialAI, clock sys.Clock, ids sys.IDGen) *Service {
	return &Service{repo: repo, ai: ai, clock: clock, ids: ids}
}

// Create cria um material manual.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in material.Input) (*material.Material, error) {
	return s.create(ctx, actor, in, material.OriginManual)
}

func (s *Service) create(ctx context.Context, actor lessonplan.Actor, in material.Input, origin material.Origin) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem criar materiais")
	}
	value, err := material.New(s.ids.NewID("mat"), actor.TenantID, actor.UserID, in, origin, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.repo.InsertMaterial(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Get busca um material visível ao ator.
func (s *Service) Get(ctx context.Context, actor lessonplan.Actor, id string) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	value, err := s.repo.FindMaterialByID(ctx, actor.TenantID, id)
	if err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		if !visibleToStudent(value, classIDs) {
			return nil, lessonplan.NotFound("material não encontrado")
		}
		return value, nil
	}
	if value.OwnerID != actor.UserID && !lessonplan.CanViewTenant(actor) {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	return value, nil
}

// List lista materiais visíveis ao ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if lessonplan.IsStudent(actor) {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		all, err := s.repo.ListMaterials(ctx, actor.TenantID, "", filter)
		if err != nil {
			return nil, err
		}
		out := make([]*material.Material, 0, len(all))
		for _, m := range all {
			if visibleToStudent(m, classIDs) {
				out = append(out, m)
			}
		}
		return out, nil
	}
	return s.repo.ListMaterials(ctx, actor.TenantID, lessonplan.ReadOwnerFilter(actor), filter)
}

// Update altera um material.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, patch material.Patch) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar materiais")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := value.Update(patch, s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateMaterial(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Delete remove um material.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !lessonplan.CanCreate(actor) {
		return lessonplan.Forbidden("apenas professores podem remover materiais")
	}
	if _, err := s.Get(ctx, actor, id); err != nil {
		return err
	}
	return s.repo.DeleteMaterial(ctx, actor.TenantID, id)
}

// Publish publica um material.
func (s *Service) Publish(ctx context.Context, actor lessonplan.Actor, id string) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem publicar materiais")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := value.Publish(s.clock.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateMaterial(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// Generate gera e persiste um material.
func (s *Service) Generate(ctx context.Context, actor lessonplan.Actor, in GenerateInput) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem gerar materiais")
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	generated, err := s.ai.GenerateMaterials(ctx, ports.MaterialGeneration{Title: in.Title, Type: string(in.Type), Subject: in.Subject, Grade: in.Grade, Outline: in.Outline})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	generated.ClassIDs = in.ClassIDs
	return s.create(ctx, actor, generated, material.OriginAI)
}

// CreateFromHandoff cria um material a partir de um plano.
// Com IdempotencyKey, retries da mesma tentativa devolvem o mesmo recurso.
func (s *Service) CreateFromHandoff(ctx context.Context, actor lessonplan.Actor, seed HandoffSeed) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !lessonplan.CanCreate(actor) {
		return nil, lessonplan.Forbidden("apenas professores podem criar materiais")
	}
	kind := seed.Type
	if kind == "" {
		kind = material.TypeSlides
	}
	key := strings.TrimSpace(seed.IdempotencyKey)
	if key != "" {
		existing, err := s.repo.FindMaterialByIdempotencyKey(ctx, actor.TenantID, actor.UserID, key)
		if err == nil {
			return existing, nil
		}
		if lessonplan.CodeOf(err) != lessonplan.CodeNotFound {
			return nil, err
		}
	}
	value, err := s.create(ctx, actor, material.Input{
		Title: seed.Title, Type: kind, Subject: seed.Subject, Grade: seed.Grade,
		ClassIDs: seed.ClassIDs, SourcePlanID: seed.SourcePlanID, Outline: seed.Outline,
		Body: seed.Body, IdempotencyKey: key,
	}, material.OriginAI)
	if err != nil && key != "" && lessonplan.CodeOf(err) == lessonplan.CodeConflict {
		existing, findErr := s.repo.FindMaterialByIdempotencyKey(ctx, actor.TenantID, actor.UserID, key)
		if findErr == nil {
			return existing, nil
		}
	}
	return value, err
}

// ExportHTML exporta o material como HTML.
func (s *Service) ExportHTML(ctx context.Context, actor lessonplan.Actor, id string) (*Export, error) {
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	var outline strings.Builder
	for _, item := range value.Outline {
		outline.WriteString("<li>" + html.EscapeString(item) + "</li>")
	}
	body := fmt.Sprintf("<!doctype html><html><head><meta charset=\"utf-8\"><title>%s</title></head><body><h1>%s</h1><ul>%s</ul><div>%s</div></body></html>", html.EscapeString(value.Title), html.EscapeString(value.Title), outline.String(), html.EscapeString(value.Body))
	return &Export{Filename: value.ID + ".html", ContentType: "text/html; charset=utf-8", Body: []byte(body)}, nil
}
