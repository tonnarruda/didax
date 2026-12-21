package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tonnarruda/didax/backend/internal/domain/operator"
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
		Route: s.routeOf(r), Status: status, Code: code, Message: message, Stack: stack,
	}
	if cause != nil {
		e.CauseType = causeType(cause)
		e.CauseDetail = ops.ScrubDetail(cause.Error())
	}
	if a := actorFrom(r.Context()); a.TenantID != "" {
		e.TenantID, e.Role = a.TenantID, string(a.Role)
	}
	s.opsRecorder.Record(e)
}

// reqTrace é o que a contagem de 4xx precisa saber de dentro da requisição:
// a escola de quem pediu (o ator fica num contexto mais interno).
type reqTrace struct{ tenant string }

type reqTraceKey struct{}

func noteTenant(ctx context.Context, tenant string) {
	if tr, ok := ctx.Value(reqTraceKey{}).(*reqTrace); ok {
		tr.tenant = tenant
	}
}

// maxErrorHead é quanto do corpo de um 4xx basta para ler o código.
const maxErrorHead = 2048

// countClientError soma o 4xx na contagem do backoffice. Só rota, status,
// código e escola: nada do corpo nem do caminho.
func (s *Server) countClientError(r *http.Request, rec *statusRecorder, tr *reqTrace) {
	if s.opsRecorder == nil {
		return
	}
	route := s.routeOf(r)
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(rec.head, &body)
	s.opsRecorder.CountClientError(ops.ClientError{At: time.Now().UTC(), Method: r.Method, Route: route,
		Status: rec.status, Code: body.Error.Code, TenantID: tr.tenant})
}

// routeOf devolve o padrão da rota ("GET /v1/classes/{id}"), que agrupa as
// falhas sem espalhar IDs. Fora de um handler (middleware), pergunta aos
// roteadores; sem rota, UnknownRoute, sem o caminho (que traz IDs e não tem
// limite de variedade).
func (s *Server) routeOf(r *http.Request) string {
	if r.Pattern != "" && r.Pattern != "/" {
		return r.Pattern
	}
	for _, mux := range []*http.ServeMux{s.rootMux, s.authedMux} {
		if mux == nil {
			continue
		}
		if _, p := mux.Handler(r); p != "" && p != "/" {
			return p
		}
	}
	return ops.UnknownRoute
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
	mux.HandleFunc("GET /v1/backoffice/ops/summary", s.operatorCan(operator.PermMonitoringRead, s.boOpsSummary))
	mux.HandleFunc("GET /v1/backoffice/ops/events", s.operatorCan(operator.PermMonitoringRead, s.boOpsEvents))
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
		"client_errors":  clientErrorsJSON(sum.ClientErrors), "client_errors_total": sum.ClientErrorsTotal,
	})
}

// clientErrorsJSON devolve null quando o repositório não conta 4xx, para a
// tela distinguir "nenhum 4xx" de "não contado".
func clientErrorsJSON(groups []ops.ClientErrorGroup) any {
	if groups == nil {
		return nil
	}
	out := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		out = append(out, map[string]any{"method": g.Method, "route": g.Route, "status": g.Status, "code": g.Code,
			"count": g.Count, "schools": g.Schools, "last_at": g.LastAt.Format(time.RFC3339)})
	}
	return out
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
			"message": e.Message, "cause_type": e.CauseType, "cause_detail": e.CauseDetail, "school_id": e.TenantID, "school_name": e.SchoolName, "role": e.Role, "stack": e.Stack,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
