package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) (ErrorBody, map[string]any) {
	t.Helper()
	var typed ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &typed); err != nil {
		t.Fatalf("corpo não é JSON: %v (%q)", err, rec.Body.String())
	}
	var raw map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &raw)
	return typed, raw
}

// SPEC-001 §4.1: um caso por linha da tabela.
func TestWriteErrorTable(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"Invalid", errs.NewInvalid("code", errs.ReasonInvalid), 422, "UNPROCESSABLE"},
		{"BadRequest", errs.NewBadRequest("JSON mal formado"), 400, "BAD_REQUEST"},
		{"Unauthenticated", errs.NewUnauthenticated(""), 401, "UNAUTHENTICATED"},
		{"Forbidden", errs.NewForbidden(""), 403, "FORBIDDEN"},
		{"NotFound", errs.NewNotFound(""), 404, "NOT_FOUND"},
		{"Conflict", errs.NewConflict(""), 409, "CONFLICT"},
		{"PaymentRequired", errs.NewPaymentRequired(""), 402, "PAYMENT_REQUIRED"},
		{"RateLimited", errs.NewRateLimited("", time.Minute), 429, "RATE_LIMITED"},
		{"BadGateway (SPEC-004)", errs.New(errs.BadGateway, "IA inválida"), 502, "BAD_GATEWAY"},
		{"Unavailable (SPEC-004)", errs.New(errs.Unavailable, "IA fora"), 503, "UNAVAILABLE"},
		{"Internal explícito", errs.New(errs.Internal, "x"), 500, "INTERNAL"},
		{"erro comum", errors.New("qualquer"), 500, "INTERNAL"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteError(rec, httptest.NewRequest(http.MethodGet, "/x", nil), c.err)

			if rec.Code != c.status {
				t.Fatalf("status = %d, quero %d", rec.Code, c.status)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
				t.Fatalf("Content-Type = %q", ct)
			}
			body, _ := decodeBody(t, rec)
			if body.Error.Code != c.code {
				t.Fatalf("code = %q, quero %q", body.Error.Code, c.code)
			}
			if body.Error.Message == "" {
				t.Fatal("message vazia")
			}
			if Status(errs.KindOf(c.err)) != c.status {
				t.Fatalf("Status(%v) = %d", errs.KindOf(c.err), Status(errs.KindOf(c.err)))
			}
			if Code(errs.KindOf(c.err)) != c.code {
				t.Fatalf("Code(%v) = %q", errs.KindOf(c.err), Code(errs.KindOf(c.err)))
			}
		})
	}
}

// BR-01: details aparece com os campos e some quando vazio.
func TestWriteErrorDetails(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, httptest.NewRequest(http.MethodPut, "/x", nil), errs.NewInvalid("code", errs.ReasonNotAllowed))
	body, _ := decodeBody(t, rec)
	if len(body.Error.Details) != 1 || body.Error.Details[0].Field != "code" || body.Error.Details[0].Reason != "not_allowed" {
		t.Fatalf("details = %+v", body.Error.Details)
	}

	rec = httptest.NewRecorder()
	WriteError(rec, httptest.NewRequest(http.MethodGet, "/x", nil), errs.NewNotFound("série não encontrada"))
	body, raw := decodeBody(t, rec)
	if _, has := raw["error"].(map[string]any)["details"]; has {
		t.Fatalf("details deveria ser omitido: %s", rec.Body.String())
	}
	if body.Error.Message != "série não encontrada" {
		t.Fatalf("message = %q", body.Error.Message)
	}
}

// 4xx sem mensagem própria usa o texto padrão da tabela.
func TestWriteErrorDefaultMessage(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, httptest.NewRequest(http.MethodGet, "/x", nil), errs.NewForbidden(""))
	body, _ := decodeBody(t, rec)
	if body.Error.Message != "sem permissão para esta operação" {
		t.Fatalf("message = %q", body.Error.Message)
	}
}

// BR-03: 500 nunca expõe mensagem do driver, causa, detalhes nem nome de collection.
func TestWriteErrorInternalHidesEverything(t *testing.T) {
	secret := "connection refused at mongodb://user:pw@host curr_bncc_skills"
	cases := []error{
		errors.New(secret),
		fmt.Errorf("store: %w", errors.New(secret)),
		&errs.Error{Kind: errs.Internal, Message: secret, Details: []errs.FieldError{{Field: "curr_subjects", Reason: "x"}}, Cause: errors.New(secret)},
	}
	for _, err := range cases {
		var logs bytes.Buffer
		restore := captureLogs(&logs)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/x", nil)
		req = req.WithContext(reqctx.With(req.Context(), reqctx.RequestContext{RequestID: "req-42"}))
		WriteError(rec, req, err)
		restore()

		if strings.Contains(rec.Body.String(), "mongodb") || strings.Contains(rec.Body.String(), "curr_") {
			t.Fatalf("500 vazou dado interno: %s", rec.Body.String())
		}
		body, raw := decodeBody(t, rec)
		if body.Error.Message != "erro interno" {
			t.Fatalf("message = %q", body.Error.Message)
		}
		if _, has := raw["error"].(map[string]any)["details"]; has {
			t.Fatal("500 não deve ter details")
		}
		if !strings.Contains(logs.String(), "req-42") || !strings.Contains(logs.String(), "connection refused") {
			t.Fatalf("log do 500 sem request id ou sem causa: %s", logs.String())
		}
	}
}

// 4xx com causa: a resposta usa a Message do *Error, nunca o texto da causa.
func TestWriteErrorClientErrorHidesCause(t *testing.T) {
	rec := httptest.NewRecorder()
	err := errs.Wrap(errs.Conflict, "código já existe", errors.New("E11000 duplicate key curr_subjects"))
	WriteError(rec, httptest.NewRequest(http.MethodPut, "/x", nil), err)
	if strings.Contains(rec.Body.String(), "E11000") {
		t.Fatalf("409 vazou a causa: %s", rec.Body.String())
	}
}

func TestWriteErrorNil(t *testing.T) {
	rec := httptest.NewRecorder()
	restore := captureLogs(&bytes.Buffer{})
	WriteError(rec, httptest.NewRequest(http.MethodGet, "/x", nil), nil)
	restore()
	if rec.Code != 500 {
		t.Fatalf("status = %d, quero 500", rec.Code)
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"id": "1"})
	if rec.Code != 201 || strings.TrimSpace(rec.Body.String()) != `{"id":"1"}` {
		t.Fatalf("WriteJSON = %d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("sem nosniff")
	}

	rec = httptest.NewRecorder()
	WriteJSON(rec, http.StatusNoContent, nil)
	if rec.Code != 204 || rec.Body.Len() != 0 {
		t.Fatalf("WriteJSON(nil) = %d %q", rec.Code, rec.Body.String())
	}
}

type payload struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	IsActive  bool   `json:"isActive"`
}

func TestDecodeJSON(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		kind   errs.Kind
		ok     bool
		field  string
		reason string
	}{
		{name: "válido", body: `{"name":"6º ano","sortOrder":6,"isActive":true}`, ok: true},
		{name: "válido com espaços", body: "  {\"name\":\"x\"}\n", ok: true},
		{name: "vazio", body: "", kind: errs.BadRequest},
		{name: "só espaços", body: "  \n ", kind: errs.BadRequest},
		{name: "mal formado", body: `{"name":`, kind: errs.BadRequest},
		{name: "dois objetos", body: `{"name":"a"}{"name":"b"}`, kind: errs.BadRequest},
		{name: "lixo depois", body: `{"name":"a"} x`, kind: errs.BadRequest},
		{name: "array na raiz", body: `[1,2]`, kind: errs.BadRequest},
		{name: "campo desconhecido", body: `{"name":"a","code":"MAT"}`, kind: errs.Invalid, field: "code", reason: "unknown_field"},
		{name: "tipo errado", body: `{"sortOrder":"seis"}`, kind: errs.Invalid, field: "sortOrder", reason: "invalid_type"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var dst payload
			req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(c.body))
			err := DecodeJSON(req, &dst)
			if c.ok {
				if err != nil {
					t.Fatalf("erro inesperado: %v", err)
				}
				return
			}
			if !errs.Is(err, c.kind) {
				t.Fatalf("erro = %v, quero Kind %v", err, c.kind)
			}
			if c.field != "" {
				e, _ := errs.As(err)
				if len(e.Details) != 1 || e.Details[0].Field != c.field || e.Details[0].Reason != c.reason {
					t.Fatalf("details = %+v, quero %s/%s", e.Details, c.field, c.reason)
				}
			}
		})
	}
}

func TestDecodeJSONNilBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/x", nil)
	req.Body = nil
	if err := DecodeJSON(req, &payload{}); !errs.Is(err, errs.BadRequest) {
		t.Fatalf("erro = %v, quero BadRequest", err)
	}
}

func TestDecodeJSONTooLarge(t *testing.T) {
	big := `{"name":"` + strings.Repeat("a", MaxBodyBytes) + `"}`
	req := httptest.NewRequest(http.MethodPut, "/x", strings.NewReader(big))
	if err := DecodeJSON(req, &payload{}); !errs.Is(err, errs.BadRequest) {
		t.Fatalf("erro = %v, quero BadRequest", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("conexão caiu") }

func TestDecodeJSONReadError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/x", failingReader{})
	if err := DecodeJSON(req, &payload{}); !errs.Is(err, errs.BadRequest) {
		t.Fatalf("erro = %v, quero BadRequest", err)
	}
}

func captureLogs(buf *bytes.Buffer) (restore func()) {
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	return func() { slog.SetDefault(prev) }
}

// SPEC-002 BR-23: Retry-After em segundos inteiros, arredondado para cima, mínimo 1.
func TestRetryAfterHeader(t *testing.T) {
	cases := []struct {
		after time.Duration
		want  string
	}{
		{15 * time.Minute, "900"},
		{90*time.Second + 200*time.Millisecond, "91"},
		{500 * time.Millisecond, "1"},
		{time.Nanosecond, "1"},
		{0, ""},
		{-time.Second, ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		WriteError(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil), errs.NewRateLimited("bloqueado", c.after))
		if rec.Code != 429 {
			t.Fatalf("%v: status %d", c.after, rec.Code)
		}
		if got := rec.Header().Get("Retry-After"); got != c.want {
			t.Errorf("%v: Retry-After = %q, quero %q", c.after, got, c.want)
		}
	}
}

// Retry-After só sai em erro de cliente: um 500 nunca anuncia prazo.
func TestRetryAfterNeverOnInternal(t *testing.T) {
	logs := &bytes.Buffer{}
	restore := captureLogs(logs)
	defer restore()
	rec := httptest.NewRecorder()
	err := &errs.Error{Kind: errs.Internal, RetryAfter: time.Minute}
	WriteError(rec, httptest.NewRequest(http.MethodGet, "/x", nil), err)
	if rec.Code != 500 || rec.Header().Get("Retry-After") != "" {
		t.Fatalf("500 com Retry-After: %d %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

// SPEC-002 BR-34: o log registra a rota casada; sem rota, o caminho com trechos longos escondidos.
func TestLogRoute(t *testing.T) {
	tok := strings.Repeat("a", 43)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/auth/invites/"+tok, nil)
	if got := LogRoute(r.WithContext(WithRoute(r.Context(), "GET /api/v1/auth/invites/{token}"))); got != "GET /api/v1/auth/invites/{token}" {
		t.Errorf("com rota: %q", got)
	}
	if got := LogRoute(r.WithContext(WithRoute(r.Context(), "/"))); got != "/api/v1/auth/invites/{redacted}" {
		t.Errorf("rota de fallback: %q", got)
	}
	id := "507f1f77bcf86cd799439011"
	r2 := httptest.NewRequest(http.MethodGet, "/api/v1/x/"+id+"/"+tok+"/y", nil)
	if got := LogRoute(r2); got != "/api/v1/x/"+id+"/{redacted}/y" {
		t.Errorf("sem rota: %q", got)
	}
}

// SPEC-004 BR-49, BR-51: 502 e 503 levam a mensagem do serviço ("Seus créditos
// não foram debitados."), mas nunca a causa nem detalhes.
func TestWriteErrorGatewayKeepsServiceMessage(t *testing.T) {
	for _, k := range []errs.Kind{errs.BadGateway, errs.Unavailable} {
		rec := httptest.NewRecorder()
		restore := captureLogs(&bytes.Buffer{})
		err := &errs.Error{Kind: k, Message: "A IA está indisponível.", Details: []errs.FieldError{{Field: "content", Reason: "x"}},
			Cause: errors.New("api.anthropic.com: 529 overloaded")}
		WriteError(rec, httptest.NewRequest(http.MethodPost, "/x", nil), err)
		restore()
		body, raw := decodeBody(t, rec)
		if body.Error.Message != "A IA está indisponível." || strings.Contains(rec.Body.String(), "anthropic") {
			t.Fatalf("%v: %s", k, rec.Body.String())
		}
		if _, has := raw["error"].(map[string]any)["details"]; has {
			t.Fatalf("%v com details", k)
		}
		rec = httptest.NewRecorder()
		restore = captureLogs(&bytes.Buffer{})
		WriteError(rec, httptest.NewRequest(http.MethodPost, "/x", nil), errs.Wrap(k, "", errors.New("segredo")))
		restore()
		if body, _ := decodeBody(t, rec); body.Error.Message != lookup(k).message {
			t.Fatalf("%v sem mensagem: %q", k, body.Error.Message)
		}
	}
}
