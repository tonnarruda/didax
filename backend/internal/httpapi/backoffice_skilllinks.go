package httpapi

import (
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/skilllinks"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
	"github.com/tonnarruda/didax/backend/internal/domain/skilllink"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Pré-requisitos entre habilidades, no backoffice (Radar 2.2).

type skillLinkJSON struct {
	ID            string           `json:"id"`
	Skill         string           `json:"skill"`
	SkillText     string           `json:"skill_description"`
	Requires      string           `json:"requires"`
	RequiresText  string           `json:"requires_description"`
	Type          skilllink.Type   `json:"type"`
	Justification string           `json:"justification"`
	Status        skilllink.Status `json:"status"`
	Origin        skilllink.Origin `json:"origin"`
	Version       int              `json:"version"`
	ReviewedBy    string           `json:"reviewed_by,omitempty"`
	ReviewedAt    *time.Time       `json:"reviewed_at,omitempty"`
}

func toSkillLinkJSON(i skilllinks.Item) skillLinkJSON {
	return skillLinkJSON{ID: i.ID, Skill: i.Skill, SkillText: i.SkillText, Requires: i.Requires, RequiresText: i.RequiresText, Type: i.Type,
		Justification: i.Justification, Status: i.Status, Origin: i.Origin, Version: i.Version, ReviewedBy: i.ReviewedBy, ReviewedAt: i.ReviewedAt}
}

func (s *Server) registerBackofficeSkillLinks(mux *http.ServeMux) {
	read := func(h http.HandlerFunc) http.HandlerFunc {
		return s.operatorCan(operator.PermPedagogyRead, s.skillLinksHandler(h))
	}
	write := func(h http.HandlerFunc) http.HandlerFunc {
		return s.operatorCan(operator.PermPedagogyWrite, s.skillLinksHandler(h))
	}
	mux.HandleFunc("GET /v1/backoffice/skill-links", read(s.boListSkillLinks))
	mux.HandleFunc("GET /v1/backoffice/skill-links/skills", read(s.boListSkills))
	mux.HandleFunc("POST /v1/backoffice/skill-links", write(s.boCreateSkillLink))
	mux.HandleFunc("POST /v1/backoffice/skill-links/suggest", write(s.boSuggestSkillLinks))
	mux.HandleFunc("POST /v1/backoffice/skill-links/{id}/review", write(s.boReviewSkillLink))
}

func (s *Server) skillLinksHandler(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.skillLinks == nil {
			s.writeError(w, r, lessonplan.Internal("pré-requisitos indisponíveis", nil))
			return
		}
		h(w, r)
	}
}

func (s *Server) boListSkillLinks(w http.ResponseWriter, r *http.Request) {
	list, err := s.skillLinks.List(r.Context(), skilllink.Status(r.URL.Query().Get("status")))
	out := make([]skillLinkJSON, 0, len(list))
	for _, i := range list {
		out = append(out, toSkillLinkJSON(i))
	}
	reply(s, w, r, http.StatusOK, map[string]any{"items": out}, err)
}

// boListSkills lista as habilidades de uma disciplina e série, para escolher.
func (s *Server) boListSkills(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out := []map[string]string{}
	for _, sk := range s.skillLinks.Skills(q.Get("subject"), q.Get("grade"), q.Get("q")) {
		out = append(out, map[string]string{"code": sk.Code, "description": sk.Description})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) boCreateSkillLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Skill         string         `json:"skill"`
		Requires      string         `json:"requires"`
		Type          skilllink.Type `json:"type"`
		Justification string         `json:"justification"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	it, err := s.skillLinks.Create(r.Context(), skilllinks.Input{Skill: req.Skill, Requires: req.Requires, Type: req.Type, Justification: req.Justification})
	if err == nil {
		err = s.backoffice.RecordSkillLink(r.Context(), it.ID, "criada")
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSkillLinkJSON(*it))
}

func (s *Server) boReviewSkillLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status        skilllink.Status `json:"status"`
		Type          skilllink.Type   `json:"type"`
		Justification string           `json:"justification"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	it, err := s.skillLinks.Review(r.Context(), r.PathValue("id"), operatorFrom(r.Context()).ref.Email,
		skilllinks.ReviewInput{Status: req.Status, Type: req.Type, Justification: req.Justification})
	if err == nil {
		detail := "recusada"
		if it.Status == skilllink.StatusApproved {
			detail = "aprovada"
		}
		err = s.backoffice.RecordSkillLink(r.Context(), it.ID, detail)
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toSkillLinkJSON(*it))
}

// boSuggestSkillLinks pede à IA os pré-requisitos de uma habilidade. A chamada é
// da Didax: entra no painel de custos sem escola.
func (s *Server) boSuggestSkillLinks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Skill string `json:"skill"`
	}
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	ctx := usage.WithOrigin(r.Context(), usage.Origin{Feature: usage.FeatureSkillPrerequisite})
	n, err := s.skillLinks.Suggest(ctx, req.Skill)
	if err == nil {
		err = s.backoffice.RecordSkillLink(r.Context(), skilllink.Code(req.Skill), "sugestão da IA pedida")
	}
	reply(s, w, r, http.StatusOK, map[string]int{"added": n}, err)
}
