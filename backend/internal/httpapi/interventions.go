package httpapi

import (
	"net/http"
	"time"

	appinterventions "github.com/tonnarruda/didax/backend/internal/app/interventions"
	"github.com/tonnarruda/didax/backend/internal/domain/diagnosis"
	"github.com/tonnarruda/didax/backend/internal/domain/intervention"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// Intervenção pedagógica (F2-08).

type interventionJSON struct {
	ID              string                         `json:"id"`
	ClassID         string                         `json:"class_id"`
	ClassName       string                         `json:"class_name"`
	Subject         string                         `json:"subject"`
	Title           string                         `json:"title"`
	SkillCodes      []string                       `json:"skill_codes"`
	Skills          []appinterventions.SkillRef    `json:"skills"`
	Students        []appinterventions.StudentRef  `json:"students"`
	Baseline        *diagnosis.Snapshot            `json:"baseline"`
	Activities      []appinterventions.ActivityRef `json:"activities"`
	Notes           string                         `json:"notes"`
	ResponsibleID   string                         `json:"responsible_id"`
	ResponsibleName string                         `json:"responsible_name"`
	CreatedBy       string                         `json:"created_by"`
	Status          intervention.Status            `json:"status"`
	ClosedAt        *time.Time                     `json:"closed_at,omitempty"`
	CreatedAt       time.Time                      `json:"created_at"`
	UpdatedAt       time.Time                      `json:"updated_at"`
	CanManage       bool                           `json:"can_manage"`
	Plan            *intervention.Plan             `json:"plan,omitempty"`
	// FromSuggestion: o plano partiu de uma sugestão da IA.
	FromSuggestion bool `json:"from_suggestion"`
	// Antes e depois (F2-09).
	Comparison *diagnosis.Comparison `json:"comparison,omitempty"`
	Frozen     bool                  `json:"frozen"`
	ComparedAt *time.Time            `json:"compared_at,omitempty"`
}

func toInterventionJSON(d *appinterventions.Detail) interventionJSON {
	it := d.Intervention
	return interventionJSON{ID: it.ID, ClassID: it.ClassID, ClassName: d.ClassName, Subject: it.Subject, Title: it.Title,
		SkillCodes: emptyStrings(it.SkillCodes), Skills: d.Skills, Students: d.Students, Baseline: d.Baseline, Activities: d.Activities,
		Notes: it.Notes, ResponsibleID: it.ResponsibleID, ResponsibleName: it.ResponsibleName, CreatedBy: it.CreatedBy,
		Status: it.Status, ClosedAt: it.ClosedAt, CreatedAt: it.CreatedAt, UpdatedAt: it.UpdatedAt, CanManage: d.CanManage, Plan: it.Plan, FromSuggestion: it.SuggestionID != "",
		Comparison: d.Comparison, Frozen: d.Frozen, ComparedAt: d.ComparedAt}
}

type interventionCreateRequest struct {
	ClassID       string             `json:"class_id"`
	Subject       string             `json:"subject"`
	Period        string             `json:"period"`
	SkillCodes    []string           `json:"skill_codes"`
	StudentIDs    []string           `json:"student_ids"`
	Title         string             `json:"title"`
	Notes         string             `json:"notes"`
	ResponsibleID string             `json:"responsible_id"`
	Plan          *intervention.Plan `json:"plan"`
	SuggestionID  string             `json:"suggestion_id"`
}

type interventionPatchRequest struct {
	Title        *string              `json:"title"`
	Notes        *string              `json:"notes"`
	Status       *intervention.Status `json:"status"`
	Plan         *intervention.Plan   `json:"plan"`
	SuggestionID string               `json:"suggestion_id"`
}

type interventionActivityRequest struct {
	AssessmentID string `json:"assessment_id"`
}

func (s *Server) requireInterventions(w http.ResponseWriter, r *http.Request) bool {
	if s.interventions == nil {
		s.writeError(w, r, lessonplan.Internal("intervenções indisponíveis", nil))
		return false
	}
	return true
}

func (s *Server) listInterventions(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	q := r.URL.Query()
	list, err := s.interventions.List(r.Context(), actorFrom(r.Context()), appinterventions.Filter{
		ClassID: q.Get("class_id"), Status: intervention.Status(q.Get("status")),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]interventionJSON, 0, len(list))
	for _, d := range list {
		out = append(out, toInterventionJSON(d))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// listPendingInterventions lista os alunos com dificuldade sem intervenção em
// andamento (F-02), no recorte de quem pede.
func (s *Server) listPendingInterventions(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	q := r.URL.Query()
	res, err := s.interventions.Pending(r.Context(), actorFrom(r.Context()), appinterventions.PendingFilter{
		Period: q.Get("period"), ClassID: q.Get("class_id"), Subject: q.Get("subject"),
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, res)
}

// pendingInterventionsTotal devolve só o total (F02-9): é dos Painéis, para a
// escola sem o recurso de intervenções ver o tamanho do problema.
func (s *Server) pendingInterventionsTotal(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	res, err := s.interventions.PendingTotal(r.Context(), actorFrom(r.Context()))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) createIntervention(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	var req interventionCreateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	actor := actorFrom(r.Context())
	it, err := s.interventions.Create(r.Context(), actor, appinterventions.CreateInput{
		BaselineInput: appinterventions.BaselineInput{ClassID: req.ClassID, Subject: req.Subject, Period: req.Period, SkillCodes: req.SkillCodes},
		StudentIDs:    req.StudentIDs, Title: req.Title, Notes: req.Notes, ResponsibleID: req.ResponsibleID, Plan: req.Plan, SuggestionID: req.SuggestionID,
	})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	d, err := s.interventions.Get(r.Context(), actor, it.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toInterventionJSON(d))
}

func (s *Server) getIntervention(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	d, err := s.interventions.Get(r.Context(), actorFrom(r.Context()), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, toInterventionJSON(d))
}

func (s *Server) updateIntervention(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	var req interventionPatchRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	d, err := s.interventions.Update(r.Context(), actorFrom(r.Context()), r.PathValue("id"),
		appinterventions.Patch{Title: req.Title, Notes: req.Notes, Status: req.Status, Plan: req.Plan, SuggestionID: req.SuggestionID})
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toInterventionJSON(d))
}

func (s *Server) linkInterventionActivity(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	var req interventionActivityRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	d, err := s.interventions.LinkActivity(r.Context(), actorFrom(r.Context()), r.PathValue("id"), req.AssessmentID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toInterventionJSON(d))
}

func (s *Server) unlinkInterventionActivity(w http.ResponseWriter, r *http.Request) {
	if !s.requireInterventions(w, r) {
		return
	}
	d, err := s.interventions.UnlinkActivity(r.Context(), actorFrom(r.Context()), r.PathValue("id"), r.PathValue("assessmentId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toInterventionJSON(d))
}
