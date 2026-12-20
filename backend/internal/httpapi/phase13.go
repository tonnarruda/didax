package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/credits"
)

func (s *Server) routePhase13() {
	if s.credits == nil {
		return
	}
	s.mux.HandleFunc("GET /v1/ai/credits", s.getAICredits)
	s.mux.HandleFunc("PUT /v1/ai/credits/teachers/{id}/cap", s.putTeacherCap)
	s.mux.HandleFunc("POST /v1/ai/credits/transfers", s.transferCredits)
}

func (s *Server) getAICredits(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	got, err := s.credits.View(r.Context(), actor)
	if err != nil {
		writePhase13Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, got)
}

func (s *Server) putTeacherCap(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		Cap int `json:"cap"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.credits.SetCap(r.Context(), actor, r.PathValue("id"), req.Cap); err != nil {
		writePhase13Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) transferCredits(w http.ResponseWriter, r *http.Request) {
	actor, err := s.actor(r)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	var req struct {
		From   string `json:"from"`
		To     string `json:"to"`
		Amount int    `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "Não foi possível ler o pedido.")
		return
	}
	if err := s.credits.Transfer(r.Context(), actor, req.From, req.To, req.Amount); err != nil {
		writePhase13Error(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writePhase13Error(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, credits.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "Sem permissão.")
	case errors.Is(err, credits.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Não encontrado.")
	case errors.Is(err, credits.ErrBlocked):
		writeError(w, http.StatusPaymentRequired, "credits_exhausted", "Os créditos de IA acabaram.")
	case errors.Is(err, credits.ErrValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed", "Dados inválidos.")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "Não foi possível concluir.")
	}
}
