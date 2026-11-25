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
	repo  ports.MaterialRepository
	ai    ports.MaterialAI
	clock sys.Clock
	ids   sys.IDGen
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
	var body string
	if len(value.Slides) > 0 {
		body = slidesHTML(value)
	} else {
		body = documentHTML(value)
	}
	return &Export{Filename: value.ID + ".html", ContentType: "text/html; charset=utf-8", Body: []byte(body)}, nil
}

// documentHTML preserva as quebras de linha do conteúdo (MAT-G1).
func documentHTML(value *material.Material) string {
	var outline strings.Builder
	for _, item := range value.Outline {
		outline.WriteString("<li>" + html.EscapeString(item) + "</li>")
	}
	title := html.EscapeString(value.Title)
	return fmt.Sprintf(`<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>%s</title>`+
		`<style>body{font-family:Manrope,-apple-system,"Segoe UI",Roboto,sans-serif;color:#2e3552;max-width:760px;margin:32px auto;padding:0 16px;line-height:1.6}`+
		`h1{color:#101738}.body{white-space:pre-wrap}</style></head>`+
		`<body><h1>%s</h1><ul>%s</ul><div class="body">%s</div></body></html>`,
		title, title, outline.String(), html.EscapeString(value.Body))
}

// slidesHTML gera uma página paisagem por slide, sem as notas (MAT-S5).
func slidesHTML(value *material.Material) string {
	var deck strings.Builder
	total := len(value.Slides)
	for i, s := range value.Slides {
		deck.WriteString(`<section class="slide">`)
		if s.Title != "" {
			deck.WriteString("<h2>" + html.EscapeString(s.Title) + "</h2>")
		}
		if len(s.Bullets) > 0 {
			deck.WriteString("<ul>")
			for _, b := range s.Bullets {
				deck.WriteString("<li>" + html.EscapeString(b) + "</li>")
			}
			deck.WriteString("</ul>")
		}
		fmt.Fprintf(&deck, `<footer><span>%s</span><span>%d / %d</span></footer></section>`, html.EscapeString(value.Title), i+1, total)
	}
	return fmt.Sprintf(`<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>%s</title>`+
		`<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Manrope:wght@500;700;800&display=swap"><style>`+
		`@page{size:A4 landscape;margin:0}`+
		`*{box-sizing:border-box}body{margin:0;background:#eceaf4;font-family:Manrope,-apple-system,"Segoe UI",Roboto,sans-serif;color:#2e3552;-webkit-print-color-adjust:exact;print-color-adjust:exact}`+
		`.slide{position:relative;width:min(960px,100vw);aspect-ratio:16/9;margin:24px auto;background:#fff;border-top:10px solid #5138cd;padding:56px 72px 64px;display:flex;flex-direction:column;gap:28px;overflow:hidden}`+
		`.slide h2{margin:0;color:#101738;font-size:40px;line-height:1.15}`+
		`.slide ul{margin:0;padding-left:1.2em;display:grid;gap:14px;font-size:26px;line-height:1.35}`+
		`.slide li::marker{color:#7560dd}`+
		`.slide footer{position:absolute;left:72px;right:72px;bottom:24px;display:flex;justify-content:space-between;font-size:14px;color:#59617d}`+
		`@media print{body{background:#fff}.slide{width:100vw;height:100vh;aspect-ratio:auto;margin:0;break-after:page;padding:72px 88px 80px;gap:40px}`+
		`.slide h2{font-size:56px}.slide ul{font-size:34px;gap:22px}.slide footer{left:88px;right:88px;bottom:32px;font-size:16px}}`+
		`</style></head><body>%s</body></html>`,
		html.EscapeString(value.Title), deck.String())
}
