package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/materials"
	"github.com/tonnarruda/didax/backend/internal/domain/material"
)

func (s *Server) routeMaterials() {
	if s.materials == nil {
		return
	}
	s.mux.HandleFunc("POST /v1/materials/generate", s.generateMaterial)
	s.mux.HandleFunc("POST /v1/materials/from-plan", s.createMaterialFromPlan)
	s.mux.HandleFunc("GET /v1/materials", s.listMaterials)
	s.mux.HandleFunc("POST /v1/materials", s.createMaterial)
	s.mux.HandleFunc("GET /v1/materials/{id}", s.getMaterial)
	s.mux.HandleFunc("PATCH /v1/materials/{id}", s.updateMaterial)
	s.mux.HandleFunc("DELETE /v1/materials/{id}", s.deleteMaterial)
	s.mux.HandleFunc("POST /v1/materials/{id}/publish", s.publishMaterial)
	s.mux.HandleFunc("GET /v1/materials/{id}/export", s.exportMaterial)
}

type materialSlideItemWrite struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

type materialSlideWrite struct {
	Layout  string                   `json:"layout"`
	Kicker  string                   `json:"kicker"`
	Title   string                   `json:"title"`
	Bullets []string                 `json:"bullets"`
	Items   []materialSlideItemWrite `json:"items"`
	Quote   string                   `json:"quote"`
	Source  string                   `json:"source"`
	Answer  int                      `json:"answer"`
	Notes   string                   `json:"notes"`
}

type materialWrite struct {
	Title        string               `json:"title"`
	Type         string               `json:"type"`
	Subject      string               `json:"subject"`
	Grade        string               `json:"grade"`
	ClassIDs     []string             `json:"class_ids"`
	SourcePlanID string               `json:"source_plan_id"`
	Outline      []string             `json:"outline"`
	Body         string               `json:"body"`
	Slides       []materialSlideWrite `json:"slides"`
	Theme        string               `json:"theme"`
}

func (s *Server) listMaterials(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	items, err := s.materials.List(r.Context(), actor, materials.Query{
		Text: r.URL.Query().Get("q"), Status: r.URL.Query().Get("status"), Type: r.URL.Query().Get("type"),
	})
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, materialBody(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) createMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req materialWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.materials.Create(r.Context(), actor, materialInput(req))
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, materialBody(item))
}

func (s *Server) getMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.materials.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, materialBody(item))
}

func (s *Server) updateMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req materialWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	patch := material.Patch{}
	if req.Title != "" {
		patch.Title = &req.Title
	}
	if req.Type != "" {
		kind := material.Type(req.Type)
		patch.Type = &kind
	}
	if req.Subject != "" {
		patch.Subject = &req.Subject
	}
	if req.Grade != "" {
		patch.Grade = &req.Grade
	}
	if req.ClassIDs != nil {
		patch.ClassIDs = &req.ClassIDs
	}
	if req.Outline != nil {
		patch.Outline = &req.Outline
	}
	if req.Body != "" {
		patch.Body = &req.Body
	}
	if req.Slides != nil {
		slides := materialSlides(req.Slides)
		patch.Slides = &slides
	}
	if req.Theme != "" {
		patch.Theme = &req.Theme
	}
	item, err := s.materials.Update(r.Context(), actor, r.PathValue("id"), patch)
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, materialBody(item))
}

func (s *Server) deleteMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if err := s.materials.Delete(r.Context(), actor, r.PathValue("id")); err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) generateMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req materialWrite
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.materials.Generate(r.Context(), actor, materials.GenerateInput{
		Title: req.Title, Type: material.Type(req.Type), Subject: req.Subject, Grade: req.Grade,
		ClassIDs: req.ClassIDs, Outline: req.Outline,
	})
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, materialBody(item))
}

func (s *Server) createMaterialFromPlan(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		PlanID   string   `json:"plan_id"`
		ClassIDs []string `json:"class_ids"`
		Type     string   `json:"type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	item, err := s.materials.CreateFromPlan(r.Context(), actor, req.PlanID, req.ClassIDs, material.Type(req.Type))
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, materialBody(item))
}

func (s *Server) publishMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	item, err := s.materials.Publish(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, materialBody(item))
}

func (s *Server) exportMaterial(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	exported, err := s.materials.Export(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		writeMaterialError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"title": exported.Title, "subject": exported.Subject, "grade": exported.Grade, "html": exported.HTML,
	})
}

func materialInput(req materialWrite) material.Input {
	return material.Input{
		Title: req.Title, Type: material.Type(req.Type), Subject: req.Subject, Grade: req.Grade,
		ClassIDs: req.ClassIDs, SourcePlanID: req.SourcePlanID, Outline: req.Outline, Body: req.Body,
		Slides: materialSlides(req.Slides), Theme: req.Theme,
	}
}

func materialSlides(in []materialSlideWrite) []material.Slide {
	if in == nil {
		return nil
	}
	out := make([]material.Slide, 0, len(in))
	for _, slide := range in {
		items := make([]material.SlideItem, 0, len(slide.Items))
		for _, item := range slide.Items {
			items = append(items, material.SlideItem{Label: item.Label, Text: item.Text})
		}
		out = append(out, material.Slide{
			Layout: slide.Layout, Kicker: slide.Kicker, Title: slide.Title, Bullets: slide.Bullets,
			Items: items, Quote: slide.Quote, Source: slide.Source, Answer: slide.Answer, Notes: slide.Notes,
		})
	}
	return out
}

func materialBody(item material.Material) map[string]any {
	slides := make([]map[string]any, 0, len(item.Slides))
	for _, slide := range item.Slides {
		items := make([]map[string]any, 0, len(slide.Items))
		for _, entry := range slide.Items {
			items = append(items, map[string]any{"label": entry.Label, "text": entry.Text})
		}
		slides = append(slides, map[string]any{
			"layout": slide.Layout, "kicker": slide.Kicker, "title": slide.Title, "bullets": slide.Bullets,
			"items": items, "quote": slide.Quote, "source": slide.Source, "answer": slide.Answer, "notes": slide.Notes,
		})
	}
	theme := item.Theme
	if theme == "" {
		theme = "classico"
	}
	return map[string]any{
		"id": item.ID, "title": item.Title, "type": item.Type, "subject": item.Subject, "grade": item.Grade,
		"class_ids": item.ClassIDs, "status": item.Status, "origin": item.Origin, "source_plan_id": item.SourcePlanID,
		"outline": item.Outline, "body": item.Body, "slides": slides, "theme": theme,
		"created_at": item.CreatedAt.UTC(), "updated_at": item.UpdatedAt.UTC(),
	}
}

func writeMaterialError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, materials.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, materials.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, materials.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Revise os dados do material.")
	case errors.Is(err, materials.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "Este material não aceita essa ação.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
