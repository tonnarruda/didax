package httpapi

import (
	"context"
	"net/http"

	"github.com/tonnarruda/didax/backend/internal/app/backoffice"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
)

// boViewAs é POST /v1/backoffice/users/{id}/view-as: a sessão do app como a
// pessoa, para admin.didaxedu.app. Não grava cookie de refresh.
func (s *Server) boViewAs(w http.ResponseWriter, r *http.Request) {
	sess, err := s.backoffice.ViewAs(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.toSessionResponse(r, sess))
}

// checkOperatorAs confere o operador por trás da sessão e audita a alteração
// antes de ela acontecer: sem registro, não altera.
func (s *Server) checkOperatorAs(r *http.Request, actor lessonplan.Actor) error {
	if s.backoffice == nil {
		return errUnauthenticated("sessão encerrada")
	}
	ctx, cancel := context.WithTimeout(r.Context(), sessionCheckTimeout)
	defer cancel()
	ref, err := s.backoffice.ActiveOperator(ctx, actor.OperatorID)
	if backoffice.IsOperatorUnauthorized(err) {
		return errUnauthenticated("sessão encerrada")
	}
	if err != nil {
		return errUnavailable("não foi possível verificar a sessão agora; tente de novo em instantes")
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return nil
	}
	ctx = backoffice.WithOrigin(backoffice.WithOperator(ctx, ref), s.clientIP(r))
	if err := s.backoffice.RecordActionAs(ctx, actor, r.Method+" "+r.URL.Path); err != nil {
		return errUnavailable("não foi possível registrar a alteração; nada foi mudado")
	}
	return nil
}
