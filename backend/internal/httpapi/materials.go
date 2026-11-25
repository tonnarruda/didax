package httpapi

import (
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

type slideDTO struct {
	Title   string   `json:"title"`
	Bullets []string `json:"bullets"`
	Notes   string   `json:"notes"`
}

func toSlides(in []slideDTO) []material.Slide {
	if in == nil {
		return nil
	}
	out := make([]material.Slide, 0, len(in))
	for _, s := range in {
		out = append(out, material.Slide{Title: s.Title, Bullets: s.Bullets, Notes: s.Notes})
	}
	return out
}

func slidesResponse(in []material.Slide) []slideDTO {
	out := make([]slideDTO, 0, len(in))
	for _, s := range in {
		out = append(out, slideDTO{Title: s.Title, Bullets: emptyStrings(s.Bullets), Notes: s.Notes})
	}
	return out
}

type materialRequest struct {
	Title    string        `json:"title"`
	Type     material.Type `json:"type"`
	Subject  string        `json:"subject"`
	Grade    string        `json:"grade"`
	ClassIDs []string      `json:"class_ids"`
	Outline  []string      `json:"outline"`
	Body     string        `json:"body"`
	Slides   []slideDTO    `json:"slides"`
}
type materialPatchRequest struct {
	Title    *string          `json:"title"`
	Type     *material.Type   `json:"type"`
	Subject  *string          `json:"subject"`
	Grade    *string          `json:"grade"`
	ClassIDs *[]string        `json:"class_ids"`
	Status   *material.Status `json:"status"`
	Outline  *[]string        `json:"outline"`
	Body     *string          `json:"body"`
	Slides   *[]slideDTO      `json:"slides"`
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
	return map[string]any{"id": v.ID, "title": v.Title, "type": v.Type, "subject": v.Subject, "grade": v.Grade, "class_ids": emptyStrings(v.ClassIDs), "status": v.Status, "origin": v.Origin, "source_plan_id": v.SourcePlanID, "outline": emptyStrings(v.Outline), "body": v.Body, "slides": slidesResponse(v.Slides), "created_at": v.CreatedAt.UTC().Format(timeRFC3339), "updated_at": v.UpdatedAt.UTC().Format(timeRFC3339)}
}
func materialInput(r materialRequest) material.Input {
	return material.Input{Title: r.Title, Type: r.Type, Subject: r.Subject, Grade: r.Grade, ClassIDs: r.ClassIDs, Outline: r.Outline, Body: r.Body, Slides: toSlides(r.Slides)}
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
	v, err := s.materials.List(r.Context(), actorFrom(r.Context()), materials.ListFilter{Text: r.URL.Query().Get("q"), Subject: r.URL.Query().Get("subject"), Grade: r.URL.Query().Get("grade"), ClassID: r.URL.Query().Get("class_id"), Type: material.Type(r.URL.Query().Get("type")), Status: material.Status(r.URL.Query().Get("status"))})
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
	v, err := s.materials.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"), material.Patch{Title: req.Title, Type: req.Type, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, Status: req.Status, Outline: req.Outline, Body: req.Body, Slides: req.slides()})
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
	v, err := s.materials.Generate(r.Context(), actorFrom(r.Context()), materials.GenerateInput{Title: req.Title, Type: req.Type, Subject: req.Subject, Grade: req.Grade, ClassIDs: req.ClassIDs, Outline: req.Outline})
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
	v, err := s.materials.ExportHTML(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", v.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+v.Filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(v.Body)
}
