// Package materials orquestra materiais didáticos.
package materials

import (
	"context"
	"fmt"
	"html"
	"strings"

	"github.com/tonnarruda/didax/backend/internal/domain/access"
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
	plans   ports.Repository
}
type ListFilter = ports.MaterialFilter

// GenerateInput contém o briefing para geração.
type GenerateInput struct {
	Title             string
	Type              material.Type
	Subject, Grade    string
	ClassIDs, Outline []string
	Theme             material.Theme
	SourcePlanID      string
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

// WithClasses liga as turmas ao serviço para o aluno ler os materiais
// publicados nas turmas em que está matriculado. Sem turmas, aluno não lê
// nenhum material.
func (s *Service) WithClasses(classes ports.ClassRepository) *Service {
	s.classes = classes
	return s
}

// WithPlans liga os planos de aula ao serviço para conferir o plano a que o
// professor associa um material. Sem planos, a associação é recusada.
func (s *Service) WithPlans(plans ports.Repository) *Service {
	s.plans = plans
	return s
}

// checkPlan confere que o plano existe, é um plano de aula e é visível ao
// ator. Plano de outro professor responde como inexistente (PM-06).
func (s *Service) checkPlan(ctx context.Context, actor lessonplan.Actor, planID string) error {
	notFound := lessonplan.Invalid("plano de aula não encontrado",
		lessonplan.FieldError{Field: "source_plan_id", Reason: "not_found"})
	if s.plans == nil {
		return notFound
	}
	plan, err := s.plans.FindByID(ctx, actor.TenantID, planID)
	if err != nil {
		if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
			return notFound
		}
		return err
	}
	if plan.Kind == lessonplan.KindAnnual || plan.Status == lessonplan.StatusTrashed || !plan.Can(actor, lessonplan.CapView) {
		return notFound
	}
	return nil
}

// Create cria um material manual. Com SourcePlanID, nasce associado ao plano.
func (s *Service) Create(ctx context.Context, actor lessonplan.Actor, in material.Input) (*material.Material, error) {
	if err := s.checkNewPlanLink(ctx, actor, in.SourcePlanID); err != nil {
		return nil, err
	}
	return s.create(ctx, actor, in, material.OriginManual)
}

// checkNewPlanLink confere o plano de um material novo. O handoff não passa
// por aqui: o plano de origem vem do próprio servidor (FR-33).
func (s *Service) checkNewPlanLink(ctx context.Context, actor lessonplan.Actor, planID string) error {
	planID = strings.TrimSpace(planID)
	if planID == "" {
		return nil
	}
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Material, access.Manage) {
		return lessonplan.Forbidden("apenas professores podem criar materiais")
	}
	return s.checkPlan(ctx, actor, planID)
}

func (s *Service) create(ctx context.Context, actor lessonplan.Actor, in material.Input, origin material.Origin) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Material, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem criar materiais")
	}
	value, err := material.New(s.ids.NewID("mat"), actor.TenantID, actor.UserID, in, origin, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if err := s.checkTargets(ctx, actor.TenantID, value.ClassIDs, value.StudentIDs); err != nil {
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
		// Material direcionado (F2-06): quem não está na lista não o vê.
		if value.Status != material.StatusPublished || !overlaps(value.ClassIDs, classIDs) || !value.VisibleTo(actor.UserID) {
			return nil, lessonplan.NotFound("material não encontrado")
		}
		return forStudent(value, classIDs), nil
	}
	if !access.AllowsOn(actor, access.Material, access.View, value.OwnerID) {
		return nil, lessonplan.NotFound("material não encontrado")
	}
	return value, nil
}

// List lista materiais visíveis ao ator.
func (s *Service) List(ctx context.Context, actor lessonplan.Actor, filter ListFilter) ([]*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	// Aluno vê os materiais publicados das turmas em que está matriculado,
	// na mesma versão da leitura: sem notas nem gabarito.
	if lessonplan.IsStudent(actor) {
		classIDs, err := s.studentClassIDs(ctx, actor)
		if err != nil {
			return nil, err
		}
		filter.Status = material.StatusPublished
		all, err := s.repo.ListMaterials(ctx, actor.TenantID, "", filter)
		if err != nil {
			return nil, err
		}
		out := make([]*material.Material, 0, len(all))
		for _, item := range all {
			if item.Status == material.StatusPublished && overlaps(item.ClassIDs, classIDs) && item.VisibleTo(actor.UserID) {
				out = append(out, forStudent(item, classIDs))
			}
		}
		return out, nil
	}
	list, err := s.repo.ListMaterials(ctx, actor.TenantID, access.ListOwner(actor, access.Material), filter)
	if err != nil {
		return nil, err
	}
	return access.InScope(actor, list, func(a lessonplan.Actor, v *material.Material) bool { return a.SeesOwner(v.OwnerID) }), nil
}

// Update altera um material.
func (s *Service) Update(ctx context.Context, actor lessonplan.Actor, id string, patch material.Patch) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Material, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem alterar materiais")
	}
	value, err := s.Get(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if patch.SourcePlanID != nil {
		planID := strings.TrimSpace(*patch.SourcePlanID)
		if planID != "" && planID != value.SourcePlanID {
			if err := s.checkPlan(ctx, actor, planID); err != nil {
				return nil, err
			}
		}
	}
	if err := value.Update(patch, s.clock.Now()); err != nil {
		return nil, err
	}
	if patch.StudentIDs != nil || patch.ClassIDs != nil {
		if err := s.checkTargets(ctx, actor.TenantID, value.ClassIDs, value.StudentIDs); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateMaterial(ctx, value); err != nil {
		return nil, err
	}
	return value, nil
}

// checkTargets confere que cada aluno do material direcionado (F2-06) está
// matriculado em alguma das turmas escolhidas.
func (s *Service) checkTargets(ctx context.Context, tenantID string, classIDs, studentIDs []string) error {
	if len(studentIDs) == 0 || s.classes == nil {
		return nil
	}
	enrolled := map[string]bool{}
	for _, id := range classIDs {
		c, err := s.classes.FindClassByID(ctx, tenantID, id)
		if err != nil {
			if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
				continue
			}
			return err
		}
		for _, st := range c.Students {
			enrolled[st.ID] = true
		}
	}
	for _, id := range studentIDs {
		if !enrolled[id] {
			return lessonplan.Invalid("há aluno escolhido que não está na turma do material",
				lessonplan.FieldError{Field: "student_ids", Reason: "not_enrolled"})
		}
	}
	return nil
}

// Delete remove um material.
func (s *Service) Delete(ctx context.Context, actor lessonplan.Actor, id string) error {
	if err := actor.Validate(); err != nil {
		return err
	}
	if !access.Allows(actor, access.Material, access.Manage) {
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
	if !access.Allows(actor, access.Material, access.Manage) {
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
	if !access.Allows(actor, access.Material, access.Manage) {
		return nil, lessonplan.Forbidden("apenas professores podem gerar materiais")
	}
	if s.ai == nil {
		return nil, lessonplan.AIUnavailable(nil)
	}
	// Confere o plano antes de gastar a chamada de IA.
	if err := s.checkNewPlanLink(ctx, actor, in.SourcePlanID); err != nil {
		return nil, err
	}
	generated, err := s.ai.GenerateMaterials(ctx, ports.MaterialGeneration{Title: in.Title, Type: string(in.Type), Subject: in.Subject, Grade: in.Grade, Outline: in.Outline})
	if err != nil {
		return nil, lessonplan.PreserveAIError(err)
	}
	generated.ClassIDs, generated.Theme, generated.SourcePlanID = in.ClassIDs, in.Theme, in.SourcePlanID
	return s.create(ctx, actor, generated, material.OriginAI)
}

// HandoffUsesAI diz se o handoff desse tipo chama a IA: só slides, e só com
// IA configurada. A camada HTTP usa para aplicar a cota de IA.
func (s *Service) HandoffUsesAI(kind material.Type) bool {
	return s.ai != nil && (kind == "" || kind == material.TypeSlides)
}

// CreateFromHandoff cria um material a partir de um plano.
// Com IdempotencyKey, retries da mesma tentativa devolvem o mesmo recurso.
func (s *Service) CreateFromHandoff(ctx context.Context, actor lessonplan.Actor, seed HandoffSeed) (*material.Material, error) {
	if err := actor.Validate(); err != nil {
		return nil, err
	}
	if !access.Allows(actor, access.Material, access.Manage) {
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
	in := material.Input{
		Title: seed.Title, Type: kind, Subject: seed.Subject, Grade: seed.Grade,
		ClassIDs: seed.ClassIDs, SourcePlanID: seed.SourcePlanID, Outline: seed.Outline,
		Body: seed.Body, IdempotencyKey: key,
	}
	// Slides vindos do plano são gerados pela IA com o plano como base, para
	// nascerem com layouts. Sem IA configurada, o material fica em texto e o
	// professor converte no editor, como antes.
	if kind == material.TypeSlides && s.ai != nil {
		generated, err := s.ai.GenerateMaterials(ctx, ports.MaterialGeneration{
			Title: seed.Title, Type: string(kind), Subject: seed.Subject, Grade: seed.Grade,
			Outline: seed.Outline, Context: seed.Body,
		})
		if err != nil {
			return nil, lessonplan.PreserveAIError(err)
		}
		in.Slides = generated.Slides
		if len(in.Outline) == 0 {
			in.Outline = generated.Outline
		}
	}
	value, err := s.create(ctx, actor, in, material.OriginAI)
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

// themeCSS são as cores de cada tema, as mesmas do front (Slides.css).
var themeCSS = map[material.Theme]string{
	material.ThemeClassic: "--bg:#ffffff;--ink:#2e3552;--strong:#101738;--accent:#5138cd;--soft:#efecfb",
	material.ThemeDark:    "--bg:#14182b;--ink:#d7dbeb;--strong:#ffffff;--accent:#a79bff;--soft:#232842",
	material.ThemeSky:     "--bg:#eef5ff;--ink:#23405e;--strong:#0d2a4a;--accent:#2f7de1;--soft:#dbe9fb",
	material.ThemeNature:  "--bg:#f3f7ef;--ink:#2f4a35;--strong:#183321;--accent:#2e7d4f;--soft:#e1eedb",
}

// slideBodyHTML desenha o conteúdo de um slide conforme o layout. O quiz sai
// sem o gabarito: a impressão serve para a turma.
func slideBodyHTML(s material.Slide) string {
	var b strings.Builder
	esc := html.EscapeString
	if s.Kicker != "" {
		b.WriteString(`<p class="kicker">` + esc(s.Kicker) + `</p>`)
	}
	switch s.Layout {
	case material.LayoutCover:
		b.WriteString(`<h1>` + esc(s.Title) + `</h1>`)
		for _, line := range s.Bullets {
			b.WriteString(`<p class="sub">` + esc(line) + `</p>`)
		}
		return b.String()
	case material.LayoutQuote:
		if s.Title != "" {
			b.WriteString(`<h2>` + esc(s.Title) + `</h2>`)
		}
		b.WriteString(`<blockquote>` + esc(s.Quote) + `</blockquote>`)
		if s.Source != "" {
			b.WriteString(`<p class="source">— ` + esc(s.Source) + `</p>`)
		}
		return b.String()
	}
	if s.Title != "" {
		b.WriteString("<h2>" + esc(s.Title) + "</h2>")
	}
	switch s.Layout {
	case material.LayoutCards, material.LayoutCompare:
		class := "cards"
		if s.Layout == material.LayoutCompare {
			class = "compare"
		}
		b.WriteString(`<div class="` + class + `">`)
		for i, item := range s.Items {
			b.WriteString(`<div class="card">`)
			if s.Layout == material.LayoutCards {
				fmt.Fprintf(&b, `<span class="num">%d</span>`, i+1)
			}
			b.WriteString(`<strong>` + esc(item.Label) + `</strong><p>` + esc(item.Text) + `</p></div>`)
		}
		b.WriteString(`</div>`)
	case material.LayoutQuiz:
		b.WriteString(`<ol class="quiz">`)
		for _, choice := range s.Bullets {
			b.WriteString("<li>" + esc(choice) + "</li>")
		}
		b.WriteString("</ol>")
	default:
		if len(s.Bullets) > 0 {
			b.WriteString("<ul>")
			for _, item := range s.Bullets {
				b.WriteString("<li>" + esc(item) + "</li>")
			}
			b.WriteString("</ul>")
		}
	}
	return b.String()
}

// slidesHTML gera uma página paisagem por slide, sem as notas (MAT-S5).
func slidesHTML(value *material.Material) string {
	var deck strings.Builder
	total := len(value.Slides)
	for i, s := range value.Slides {
		deck.WriteString(`<section class="slide" data-layout="` + html.EscapeString(string(s.Layout)) + `">` + slideBodyHTML(s))
		fmt.Fprintf(&deck, `<footer><span>%s</span><span>%d / %d</span></footer></section>`, html.EscapeString(value.Title), i+1, total)
	}
	vars, ok := themeCSS[value.Theme]
	if !ok {
		vars = themeCSS[material.ThemeClassic]
	}
	return fmt.Sprintf(`<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>%s</title>`+
		`<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Manrope:wght@500;700;800&display=swap"><style>`+
		`@page{size:A4 landscape;margin:0}`+
		`:root{%s}`+
		`*{box-sizing:border-box}body{margin:0;background:#eceaf4;font-family:Manrope,-apple-system,"Segoe UI",Roboto,sans-serif;color:var(--ink);-webkit-print-color-adjust:exact;print-color-adjust:exact}`+
		`.slide{position:relative;width:min(960px,100vw);aspect-ratio:16/9;margin:24px auto;background:var(--bg);border-top:10px solid var(--accent);padding:56px 72px 64px;display:flex;flex-direction:column;gap:24px;overflow:hidden}`+
		`.slide[data-layout=cover]{justify-content:center}`+
		`.kicker{margin:0 0 -12px;color:var(--accent);font-size:15px;font-weight:800;letter-spacing:.08em;text-transform:uppercase}`+
		`.slide h1{margin:0;color:var(--strong);font-size:52px;line-height:1.1}.sub{margin:0;font-size:24px}`+
		`.slide h2{margin:0;color:var(--strong);font-size:38px;line-height:1.15}`+
		`.slide ul,.quiz{margin:0;padding-left:1.2em;display:grid;gap:14px;font-size:24px;line-height:1.35}`+
		`.slide li::marker{color:var(--accent)}.quiz{list-style:upper-alpha;padding-left:1.6em}.quiz li::marker{font-weight:800}`+
		`.cards,.compare{display:grid;grid-template-columns:repeat(auto-fit,minmax(0,1fr));gap:16px}`+
		`.card{background:var(--soft);border-radius:12px;padding:18px;display:grid;gap:6px;align-content:start}`+
		`.card strong{color:var(--strong);font-size:20px}.card p{margin:0;font-size:18px;line-height:1.4}`+
		`.num{display:grid;place-items:center;width:32px;height:32px;border-radius:50%%;background:var(--accent);color:var(--bg);font-weight:800}`+
		`blockquote{margin:0;padding-left:24px;border-left:6px solid var(--accent);color:var(--strong);font-size:32px;line-height:1.35;font-style:italic}`+
		`.source{margin:0;font-size:18px}`+
		`.slide footer{position:absolute;left:72px;right:72px;bottom:24px;display:flex;justify-content:space-between;font-size:14px;opacity:.75}`+
		`@media print{body{background:#fff}.slide{width:100vw;height:100vh;aspect-ratio:auto;margin:0;break-after:page;padding:72px 88px 80px;gap:32px}`+
		`.slide h2{font-size:52px}.slide ul,.quiz{font-size:32px;gap:20px}.slide footer{left:88px;right:88px;bottom:32px;font-size:16px}}`+
		`</style></head><body>%s</body></html>`,
		html.EscapeString(value.Title), vars, deck.String())
}

// studentClassIDs são as turmas em que o aluno está matriculado.
func (s *Service) studentClassIDs(ctx context.Context, actor lessonplan.Actor) ([]string, error) {
	if s.classes == nil {
		return nil, nil
	}
	all, err := s.classes.ListClasses(ctx, actor.TenantID, "")
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for _, c := range all {
		if c.HasStudent(actor.UserID) {
			ids = append(ids, c.ID)
		}
	}
	return ids, nil
}

func overlaps(a, b []string) bool {
	set := make(map[string]struct{}, len(b))
	for _, id := range b {
		set[id] = struct{}{}
	}
	for _, id := range a {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}

// forStudent devolve uma cópia sem o que é só do professor: as notas de fala
// e o gabarito do quiz. Das turmas, ficam só as do aluno (a aba Recursos da
// turma filtra por elas); o plano de origem não vai. A cópia evita alterar o
// objeto que o repositório possa manter em memória.
func forStudent(value *material.Material, studentClassIDs []string) *material.Material {
	out := *value
	out.SourcePlanID, out.IdempotencyKey, out.Outline = "", "", nil
	// O aluno não vê quem mais recebeu o material direcionado (F2-06).
	out.StudentIDs = nil
	out.ClassIDs = make([]string, 0, 1)
	for _, id := range value.ClassIDs {
		if overlaps([]string{id}, studentClassIDs) {
			out.ClassIDs = append(out.ClassIDs, id)
		}
	}
	out.Slides = make([]material.Slide, len(value.Slides))
	for i, slide := range value.Slides {
		slide.Notes, slide.Answer = "", 0
		slide.Bullets = append([]string(nil), slide.Bullets...)
		slide.Items = append([]material.SlideItem(nil), slide.Items...)
		out.Slides[i] = slide
	}
	return &out
}
