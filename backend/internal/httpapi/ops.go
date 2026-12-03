package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/ops"
	"github.com/tonnarruda/didax/backend/internal/pkg/reqid"
)

// Observabilidade sem ferramenta externa (F0-07): ID por requisição, falhas
// 5xx e pânicos gravados para o backoffice, healthz que confere o banco.

// requestID dá um ID a cada requisição (ou aproveita o do proxy, se for
// simples) e o devolve no cabeçalho X-Request-ID.
func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(reqid.Header)
		if !reqid.Valid(id) {
			id = reqid.New()
		}
		w.Header().Set(reqid.Header, id)
		next.ServeHTTP(w, r.WithContext(reqid.WithID(r.Context(), id)))
	})
}

// recordFailure manda a falha para o backoffice. Não grava corpo nem
// parâmetros: só rota, código, a mensagem fixa do código e o tipo da causa.
func (s *Server) recordFailure(r *http.Request, status int, code, message string, cause error, stack string) {
	if s.opsRecorder == nil {
		return
	}
	e := ops.ErrorEvent{
		At: time.Now().UTC(), RequestID: reqid.FromContext(r.Context()), Method: r.Method,
		Route: routeOf(r), Status: status, Code: code, Message: message, Stack: stack,
	}
	if cause != nil {
		e.CauseType = causeType(cause)
	}
	if a := actorFrom(r.Context()); a.TenantID != "" {
		e.TenantID, e.Role = a.TenantID, string(a.Role)
	}
	s.opsRecorder.Record(e)
}

// routeOf devolve o padrão da rota ("GET /v1/classes/{id}"), que agrupa as
// falhas sem espalhar IDs. Fora do roteador, o caminho sem números longos.
func routeOf(r *http.Request) string {
	if r.Pattern != "" {
		return r.Pattern
	}
	return r.Method + " " + r.URL.Path
}

// causeType é o tipo Go da causa mais interna, sem a mensagem (que pode
// trazer valores do documento).
func causeType(err error) string {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return fmt.Sprintf("%T", err)
		}
		err = next
	}
}

// panicMessage só usa o texto do pânico quando é erro de runtime (índice fora
// do intervalo, ponteiro nulo), que não carrega dado; senão, só o tipo.
func panicMessage(v any) string {
	if re, ok := v.(runtime.Error); ok {
		return re.Error()
	}
	return fmt.Sprintf("pânico (%T)", v)
}

func trimmedStack() string {
	st := string(debug.Stack())
	if len(st) > 4000 {
		st = st[:4000] + "\n…"
	}
	return st
}

// health responde 200 quando a API e o banco respondem, 503 quando o banco
// não responde. O Render usa esta rota para saber se a instância está viva.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if s.ping == nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.ping(ctx); err != nil {
		s.log.ErrorContext(r.Context(), "healthz: banco não respondeu", "error", err.Error())
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "database": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "ok"})
}

// ------------------------------------------------------ backoffice: saúde --

func (s *Server) registerBackofficeOps(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/backoffice/ops/summary", s.operatorOnly(s.boOpsSummary))
	mux.HandleFunc("GET /v1/backoffice/ops/events", s.operatorOnly(s.boOpsEvents))
}

func opsHours(r *http.Request) int {
	h, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("hours")))
	if err != nil {
		return 24
	}
	return h
}

type boErrorGroupJSON struct {
	Fingerprint   string `json:"fingerprint"`
	Method        string `json:"method"`
	Route         string `json:"route"`
	Status        int    `json:"status"`
	Code          string `json:"code"`
	Message       string `json:"message"`
	Count         int    `json:"count"`
	Schools       int    `json:"schools"`
	FirstAt       string `json:"first_at"`
	LastAt        string `json:"last_at"`
	LastRequestID string `json:"last_request_id"`
}

func (s *Server) boOpsSummary(w http.ResponseWriter, r *http.Request) {
	if s.ops == nil {
		s.writeError(w, r, errFeatureDisabled("observabilidade indisponível"))
		return
	}
	sum, err := s.ops.Summary(r.Context(), opsHours(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	groups := make([]boErrorGroupJSON, 0, len(sum.Groups))
	for _, g := range sum.Groups {
		groups = append(groups, boErrorGroupJSON{Fingerprint: g.Fingerprint, Method: g.Method, Route: g.Route, Status: g.Status,
			Code: g.Code, Message: g.Message, Count: g.Count, Schools: g.Schools, FirstAt: g.FirstAt.Format(time.RFC3339),
			LastAt: g.LastAt.Format(time.RFC3339), LastRequestID: g.LastRequestID})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"now": sum.Now.UTC().Format(time.RFC3339), "started_at": sum.StartedAt.UTC().Format(time.RFC3339),
		"uptime_seconds": int64(sum.Now.Sub(sum.StartedAt).Seconds()), "version": sum.Version,
		"database":     map[string]any{"ok": sum.DatabaseOK, "latency_ms": sum.DatabaseMs, "error": sum.DatabaseErr},
		"window_hours": sum.WindowHours, "errors_total": sum.ErrorsTotal, "groups": groups,
		"dropped_events": sum.DroppedSince,
	})
}

func (s *Server) boOpsEvents(w http.ResponseWriter, r *http.Request) {
	if s.ops == nil {
		s.writeError(w, r, errFeatureDisabled("observabilidade indisponível"))
		return
	}
	events, err := s.ops.Events(r.Context(), r.URL.Query().Get("fingerprint"), opsHours(r))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(events))
	for _, e := range events {
		out = append(out, map[string]any{
			"at": e.At.Format(time.RFC3339), "request_id": e.RequestID, "status": e.Status, "code": e.Code,
			"message": e.Message, "cause_type": e.CauseType, "school_id": e.TenantID, "role": e.Role, "stack": e.Stack,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
