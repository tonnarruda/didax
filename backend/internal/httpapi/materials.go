package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/access"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

type slideDTO struct {
	Layout  material.Layout `json:"layout"`
	Kicker  string          `json:"kicker"`
	Title   string          `json:"title"`
	Bullets []string        `json:"bullets"`
	Items   []slideItemDTO  `json:"items"`
	Quote   string          `json:"quote"`
	Source  string          `json:"source"`
	Answer  int             `json:"answer"`
	Notes   string          `json:"notes"`
}

type slideItemDTO struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

func toSlides(in []slideDTO) []material.Slide {
	if in == nil {
		return nil
	}
	out := make([]material.Slide, 0, len(in))
	for _, s := range in {
		slide := material.Slide{Layout: s.Layout, Kicker: s.Kicker, Title: s.Title, Bullets: s.Bullets, Quote: s.Quote, Source: s.Source, Answer: s.Answer, Notes: s.Notes}
		for _, item := range s.Items {
			slide.Items = append(slide.Items, material.SlideItem{Label: item.Label, Text: item.Text})
		}
		out = append(out, slide)
	}
	return out
}

func slidesResponse(in []material.Slide) []slideDTO {
	out := make([]slideDTO, 0, len(in))
	for _, s := range in {
		items := make([]slideItemDTO, 0, len(s.Items))
		for _, item := range s.Items {
			items = append(items, slideItemDTO{Label: item.Label, Text: item.Text})
		}
		out = append(out, slideDTO{Layout: s.Layout, Kicker: s.Kicker, Title: s.Title, Bullets: emptyStrings(s.Bullets), Items: items, Quote: s.Quote, Source: s.Source, Answer: s.Answer, Notes: s.Notes})
	}
	return out
}

type materialRequest struct {
	Title    string        `json:"title"`
	Type     material.Type `json:"type"`
	Subject  string        `json:"subject"`
	Grade    string        `json:"grade"`
	ClassIDs []string      `json:"class_ids"`
	// StudentIDs direciona o material a alguns alunos (F2-06).
	StudentIDs []string       `json:"student_ids"`
	Outline    []string       `json:"outline"`
	Body       string         `json:"body"`
	Slides     []slideDTO     `json:"slides"`
	Theme      material.Theme `json:"theme"`
	// SourcePlanID associa o material novo a um plano de aula.
	SourcePlanID string `json:"source_plan_id"`
}
type materialPatchRequest struct {
	Title      *string          `json:"title"`
	Type       *material.Type   `json:"type"`
	Subject    *string          `json:"subject"`
	Grade      *string          `json:"grade"`
	ClassIDs   *[]string        `json:"class_ids"`
	StudentIDs *[]string        `json:"student_ids"`
	Status     *material.Status `json:"status"`
	Outline    *[]string        `json:"outline"`
	Body       *string          `json:"body"`
	Slides     *[]slideDTO      `json:"slides"`
	Theme      *material.Theme  `json:"theme"`
	// SourcePlanID associa o material a um plano de aula; "" desfaz.
	SourcePlanID *string `json:"source_plan_id"`
}

func (r materialPatchRequest) slides() *[]material.Slide {
	if r.Slides == nil {
		return nil
	}
	out := toSlides(*r.Slides)
	return &out
}

type materialHandoffRequest struct {
	SourcePlanID   string        `json:"source_plan_id"`
	Title          string        `json:"title"`
	Type           material.Type `json:"type"`
	Subject        string        `json:"subject"`
	Grade          string        `json:"grade"`
	ClassIDs       []string      `json:"class_ids"`
	Outline        []string      `json:"outline"`
	Body           string        `json:"body"`
	IdempotencyKey string        `json:"idempotency_key"`
}

func materialResponse(v *material.Material) map[string]any {
	return map[string]any{"id": v.ID, "title": v.Title, "type": v.Type, "subject": v.Subject, "grade": v.Grade, "class_ids": emptyStrings(v.ClassIDs), "student_ids": emptyStrings(v.StudentIDs), "status": v.Status, "origin": v.Origin, "source_plan_id": v.SourcePlanID, "outline": emptyStrings(v.Outline), "body": v.Body, "slides": slidesResponse(v.Slides), "theme": themeResponse(v.Theme), "created_at": v.CreatedAt.UTC().Format(timeRFC3339), "updated_at": v.UpdatedAt.UTC().Format(timeRFC3339)}
}
func materialInput(r materialRequest) material.Input {
	return material.Input{Title: r.Title, Type: r.Type, Subject: r.Subject, Grade: r.Grade, ClassIDs: r.ClassIDs, StudentIDs: r.StudentIDs, Outline: r.Outline, Body: r.Body, Slides: toSlides(r.Slides), Theme: r.Theme, SourcePlanID: r.SourcePlanID}
}

// themeResponse devolve o tema com o padrão explícito, para o front não
// precisar saber que vazio é clássico.
func themeResponse(t material.Theme) material.Theme {
	if t == "" {
		return material.ThemeClassic
	}
	return t
}
func (s *Server) requireMaterials(w http.ResponseWriter, r *http.Request) bool {
	if s.materials == nil {
		s.writeError(w, r, lessonplan.Internal("módulo de materiais indisponível", nil))
		return false
	}
	return true
}
func (s *Server) createMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	var req materialRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.materials.Create(r.Context(), actorFrom(r.Context()), materialInput(req))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, materialResponse(v))
}
func (s *Server) listMaterials(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	v, err := s.materials.List(r.Context(), actorFrom(r.Context()), materials.ListFilter{Text: r.URL.Query().Get("q"), Subject: r.URL.Query().Get("subject"), Grade: r.URL.Query().Get("grade"), ClassID: r.URL.Query().Get("class_id"), SourcePlanID: r.URL.Query().Get("source_plan_id"), Type: material.Type(r.URL.Query().Get("type")), Status: material.Status(r.URL.Query().Get("status"))})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]map[string]any, 0, len(v))
	for _, x := range v {
		items = append(items, materialResponse(x))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
func (s *Server) getMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	v, err := s.materials.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, materialResponse(v))
}
func (s *Server) updateMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	var req materialPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.materials.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), material.Patch{Title: req.Title, Type: req.Type, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, StudentIDs: req.StudentIDs, Status: req.Status, Outline: req.Outline, Body: req.Body, Slides: req.slides(), Theme: req.Theme, SourcePlanID: req.SourcePlanID})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, materialResponse(v))
}
func (s *Server) deleteMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	if err := s.materials.Delete(r.Context(), actorFrom(r.Context()), r.PathValue("id")); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (s *Server) publishMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	v, err := s.materials.Publish(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, materialResponse(v))
}
func (s *Server) generateMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	var req materialRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	v, err := s.materials.Generate(r.Context(), actorFrom(r.Context()), materials.GenerateInput{Title: req.Title, Type: req.Type, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, Outline: req.Outline, Theme: req.Theme, SourcePlanID: req.SourcePlanID})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, materialResponse(v))
}
func (s *Server) materialFromHandoff(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	var req materialHandoffRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	// Handoff de slides gera com IA: passa pela mesma cota e pela mesma marca
	// de uso da geração na tela de materiais.
	if s.materials.HandoffUsesAI(req.Type) {
		actor := actorFrom(r.Context())
		if !access.Allows(actor, access.Material, access.Manage) {
			s.writeError(w, r, lessonplan.Forbidden("apenas professores podem criar materiais"))
			return
		}
		if !s.debitAI(w, r, actor, s.schoolLimiter) {
			return
		}
		r = withAIOrigin(r, actor, usage.FeatureMaterial)
		var ok bool
		if r, ok = s.chargeAI(w, r, actor, usage.FeatureMaterial, 1); !ok {
			return
		}
	}
	v, err := s.materials.CreateFromHandoff(r.Context(), actorFrom(r.Context()), materials.HandoffSeed{SourcePlanID: req.SourcePlanID, Title: req.Title, Type: req.Type, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, Outline: req.Outline, Body: req.Body, IdempotencyKey: req.IdempotencyKey})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, materialResponse(v))
}
func (s *Server) exportMaterial(w http.ResponseWriter, r *http.Request) {
	if !s.requireMaterials(w, r) {
		return
	}
	export := s.materials.ExportHTML
	switch r.URL.Query().Get("format") {
	case "", "html":
	case "pdf":
		export = s.materials.ExportPDF
	default:
		s.writeError(w, r, lessonplan.UnsupportedExportFormat(r.URL.Query().Get("format")))
		return
	}
	v, err := export(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", v.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+v.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(v.Body)
}
