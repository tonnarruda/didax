// Package httpx escreve respostas JSON, o envelope de erro e lê corpos JSON
// (SPEC-001 §4.1, RF-SH-01, BR-01, BR-03).
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

type routeKey struct{}

// WithRoute grava no contexto a rota casada ("GET /api/v1/auth/invites/{token}").
// O gateway chama; os logs usam LogRoute.
func WithRoute(ctx context.Context, route string) context.Context {
	return context.WithValue(ctx, routeKey{}, route)
}

// LogRoute é o que os logs registram do request: a rota casada, nunca o caminho real,
// porque o caminho pode levar segredo (token de convite, SPEC-002 BR-34). Sem rota
// casada (404), o caminho cru.
func LogRoute(r *http.Request) string {
	if route, _ := r.Context().Value(routeKey{}).(string); route != "" && route != "/" {
		return route
	}
	return redactPath(r.URL.Path)
}

// redactPath esconde trechos longos do caminho de uma rota não casada: um token
// (43 caracteres) num caminho errado não pode ir para o log. IDs (24) continuam.
func redactPath(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if len(p) >= 32 {
			parts[i] = "{redacted}"
		}
	}
	return strings.Join(parts, "/")
}

// MaxBodyBytes é o maior corpo JSON aceito por DecodeJSON.
const MaxBodyBytes = 1 << 20

type mapping struct {
	status  int
	code    string
	message string
}

// Tabela da §4.1. message é o texto padrão quando o erro não traz um próprio.
var table = map[errs.Kind]mapping{
	errs.BadRequest:      {http.StatusBadRequest, "BAD_REQUEST", "requisição mal formada"},
	errs.Invalid:         {http.StatusUnprocessableEntity, "UNPROCESSABLE", "dados inválidos"},
	errs.Unauthenticated: {http.StatusUnauthorized, "UNAUTHENTICATED", "autenticação necessária"},
	errs.Forbidden:       {http.StatusForbidden, "FORBIDDEN", "sem permissão para esta operação"},
	errs.NotFound:        {http.StatusNotFound, "NOT_FOUND", "recurso não encontrado"},
	errs.Conflict:        {http.StatusConflict, "CONFLICT", "conflito com um registro existente"},
	errs.PaymentRequired: {http.StatusPaymentRequired, "PAYMENT_REQUIRED", "pagamento necessário"},
	errs.RateLimited:     {http.StatusTooManyRequests, "RATE_LIMITED", "muitas tentativas; tente novamente mais tarde"},
	errs.BadGateway:      {http.StatusBadGateway, "BAD_GATEWAY", "um serviço externo devolveu uma resposta inválida"},
	errs.Unavailable:     {http.StatusServiceUnavailable, "UNAVAILABLE", "serviço temporariamente indisponível"},
}

var internal = mapping{http.StatusInternalServerError, "INTERNAL", "erro interno"}

func lookup(k errs.Kind) mapping {
	if m, ok := table[k]; ok {
		return m
	}
	return internal
}

// Status devolve o status HTTP do Kind.
func Status(k errs.Kind) int { return lookup(k).status }

// Code devolve o código do envelope de erro para o Kind (§4.1): UNPROCESSABLE,
// CONFLICT etc. Usado quando um erro vai dentro de uma resposta de sucesso
// (ex.: convites que falharam no cadastro da escola, SPEC-003 FR-34).
func Code(k errs.Kind) string { return lookup(k).code }

// ErrorBody é o envelope de erro (BR-01).
type ErrorBody struct {
	Error ErrorPayload `json:"error"`
}

// ErrorPayload é o conteúdo do envelope.
type ErrorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details []errs.FieldError `json:"details,omitempty"`
}

// WriteJSON escreve v como JSON com o status dado.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Cabeçalho já enviado: resta registrar.
		slog.Error("falha ao escrever resposta JSON", "err", err)
	}
}

// WriteError traduz err no status e no envelope da §4.1.
//
// Erro 500 sai com mensagem genérica (BR-03); 502 e 503, com a mensagem do
// serviço; nenhum 5xx leva detalhes nem causa. O erro
// completo vai para o log com o request id. Erro 4xx usa a Message do *Error,
// que é escrita pelo próprio serviço, nunca a da causa.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		err = errors.New("WriteError chamado com erro nil")
	}
	e, _ := errs.As(err)
	kind := errs.KindOf(err)
	m := lookup(kind)

	body := ErrorBody{Error: ErrorPayload{Code: m.code, Message: m.message}}
	// 502 e 503 levam a mensagem escrita pelo serviço (SPEC-004 BR-49, BR-51:
	// "Seus créditos não foram debitados."), nunca a causa nem detalhes.
	if (kind == errs.BadGateway || kind == errs.Unavailable) && e != nil && e.Message != "" {
		body.Error.Message = e.Message
	}
	if m.status < 500 && e != nil {
		if e.Message != "" {
			body.Error.Message = e.Message
		}
		body.Error.Details = e.Details
		if e.RetryAfter > 0 {
			w.Header().Set("Retry-After", retryAfterSeconds(e.RetryAfter))
		}
	}

	ctx := r.Context()
	rc, _ := reqctx.From(ctx)
	if m.status >= 500 {
		slog.ErrorContext(ctx, "erro interno", "err", err, "request_id", rc.RequestID,
			"method", r.Method, "route", LogRoute(r))
	} else {
		slog.DebugContext(ctx, "erro de cliente", "err", err, "status", m.status, "request_id", rc.RequestID)
	}

	WriteJSON(w, m.status, body)
}

// retryAfterSeconds arredonda para cima, com mínimo de 1 segundo: o cliente
// nunca é convidado a tentar antes do fim do prazo (SPEC-002 BR-23).
func retryAfterSeconds(d time.Duration) string {
	secs := int64(d / time.Second)
	if d%time.Second != 0 {
		secs++
	}
	if secs < 1 {
		secs = 1
	}
	return strconv.FormatInt(secs, 10)
}

// DecodeJSON lê o corpo de r em dst.
//
//   - corpo vazio, JSON mal formado, mais de um valor ou acima de MaxBodyBytes → BadRequest (400);
//   - campo desconhecido → Invalid com reason unknown_field (422);
//   - tipo errado num campo → Invalid com reason invalid_type (422).
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errs.NewBadRequest("corpo da requisição ausente")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxBodyBytes+1))
	if err != nil {
		return errs.Wrap(errs.BadRequest, "não foi possível ler o corpo da requisição", err)
	}
	if len(body) > MaxBodyBytes {
		return errs.NewBadRequest(fmt.Sprintf("corpo da requisição acima de %d bytes", MaxBodyBytes))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return errs.NewBadRequest("corpo da requisição ausente")
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return translateDecodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return errs.NewBadRequest("o corpo deve conter um único objeto JSON")
	}
	return nil
}

func translateDecodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := typeErr.Field
		if field == "" {
			// Tipo errado na raiz (ex.: array onde se espera objeto).
			return errs.Wrap(errs.BadRequest, "o corpo deve ser um objeto JSON", err)
		}
		e := errs.NewInvalid(field, errs.ReasonInvalidType)
		e.Cause = err
		return e
	}
	// encoding/json não exporta tipo para campo desconhecido: a mensagem é
	// `json: unknown field "nome"`.
	const unknownPrefix = "json: unknown field "
	if msg := err.Error(); strings.HasPrefix(msg, unknownPrefix) {
		field := strings.Trim(strings.TrimPrefix(msg, unknownPrefix), `"`)
		e := errs.NewInvalid(field, errs.ReasonUnknownField)
		e.Cause = err
		return e
	}
	return errs.Wrap(errs.BadRequest, "JSON mal formado", err)
}
