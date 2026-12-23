package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/internal/app/identity"
	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/school"
	"github.com/tonnarruda/didax/backend/internal/pkg/reqid"
)

// errorBody é o envelope de erro do contrato — api.md § Erros.
type errorBody struct {
	Error errorPayload `json:"error"`
}

type errorPayload struct {
	Code      string                  `json:"code"`
	Message   string                  `json:"message"`
	Retryable bool                    `json:"retryable"`
	Details   []lessonplan.FieldError `json:"details,omitempty"`
	// RequestID vai nos erros 5xx: o professor cita, o suporte acha o caso no
	// backoffice (F0-07).
	RequestID string `json:"request_id,omitempty"`
	// Module é o módulo fora do plano da escola (module_disabled, SPEC-022).
	Module string `json:"module,omitempty"`
}

// codeUnauthenticated e codeRateLimited são códigos de transporte, não de domínio.
const codeUnauthenticated = "unauthenticated"
const codeRateLimited = "rate_limited"

type authError struct{ message string }

func (e *authError) Error() string { return codeUnauthenticated + ": " + e.message }

func errUnauthenticated(msg string) error { return &authError{message: msg} }

type rateLimitedError struct {
	message string
	// code e final: o limite semanal de IA (D-21) não é "tente em instantes".
	code  string
	final bool
}

func (e *rateLimitedError) Error() string {
	if e.message != "" {
		return e.message
	}
	return "limite de IA excedido"
}

// errLoginRateLimited é o 429 do login: muitas tentativas com senha errada.
func errLoginRateLimited() error {
	return &rateLimitedError{message: "muitas tentativas de login; aguarde alguns minutos"}
}

func errRateLimited() error { return &rateLimitedError{} }

// codeAIWeeklyLimit: a pessoa usou as ações de IA da semana (D-21).
const codeAIWeeklyLimit = "ai_weekly_limit"

func errAIWeeklyLimit() error {
	return &rateLimitedError{code: codeAIWeeklyLimit, final: true,
		message: "Você atingiu o limite de uso da IA desta semana. Ele renova na segunda-feira."}
}

const codeAIBudgetExhausted = "ai_budget_exhausted"

// errAIBudgetExhausted: a franquia de IA da escola acabou no mês (COM-003 §6).
// resetsOn é AAAA-MM-DD.
func errAIBudgetExhausted(resetsOn string) error {
	// Texto do DIDAX-COM-005 §6.3.
	when := "no próximo mês"
	if t, err := time.Parse(time.DateOnly, resetsOn); err == nil {
		when = "em " + t.Format("02/01")
	}
	return &rateLimitedError{code: codeAIBudgetExhausted, final: true,
		message: "A IA da escola atingiu o limite de utilização deste mês. Entre em contato com a coordenação. O limite será renovado " + when + "."}
}

const codeFeatureDisabled = "feature_disabled"

type featureDisabledError struct{ message string }

func (e *featureDisabledError) Error() string { return e.message }

func errFeatureDisabled(msg string) error { return &featureDisabledError{message: msg} }

// unavailableError é falha de infraestrutura (banco fora do ar) ao verificar
// a sessão: 503, que o cliente pode repetir. Nunca 401: o 401 faz o app e o
// backoffice encerrarem a sessão, e uma instabilidade do banco deslogaria
// todo mundo (F0-07).
type unavailableError struct{ message string }

func (e *unavailableError) Error() string { return e.message }

func errUnavailable(msg string) error { return &unavailableError{message: msg} }

const codeServiceUnavailable = "service_unavailable"

// statusFor mapeia o código de domínio para o status HTTP — spec.md §6.
func statusFor(code lessonplan.Code) int {
	switch code {
	case lessonplan.CodeValidation, lessonplan.CodeUnsupportedExportFormat:
		return http.StatusUnprocessableEntity
	case lessonplan.CodeForbidden, lessonplan.CodeLetramentoNotAllowed, lessonplan.CodeLiteracyWritingDisabled:
		return http.StatusForbidden
	case lessonplan.CodeNotFound:
		return http.StatusNotFound
	case lessonplan.CodeConflict, lessonplan.CodeVersionConflict:
		return http.StatusConflict
	case lessonplan.CodeAIInvalidOutput:
		return http.StatusBadGateway
	case lessonplan.CodeAIUnavailable:
		return http.StatusServiceUnavailable
	case lessonplan.CodeLiteracyNoCorrections:
		return http.StatusPaymentRequired
	}
	return http.StatusInternalServerError
}

// writeError traduz o erro para o envelope do contrato.
func (s *Server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	// Ação de IA que terminou em erro não conta no limite semanal: o
	// professor não recebeu o que pediu (D-21).
	s.undoWeekly(r)
	markIdempotentFailure(r)
	if identity.IsUnauthorized(err) {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorPayload{
			Code: codeUnauthenticated, Message: err.Error(),
		}})
		return
	}

	// Senha certa, conta ou escola desativada: 403 com o motivo (US-04, SC-03).
	if reason, ok := identity.AccessDeniedReason(err); ok {
		msg := "Sua conta está desativada. Procure a escola."
		switch reason {
		case identity.ReasonSchoolSuspended:
			msg = "O acesso da sua escola está desativado no momento. Procure a escola."
		case identity.ReasonGuardianPortalOff:
			msg = "O portal dos responsáveis não está disponível para esta escola. Procure a escola."
		}
		writeJSON(w, http.StatusForbidden, errorBody{Error: errorPayload{Code: reason, Message: msg}})
		return
	}

	var authErr *authError
	if errors.As(err, &authErr) {
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: errorPayload{
			Code: codeUnauthenticated, Message: authErr.message,
		}})
		return
	}

	var rateErr *rateLimitedError
	if errors.As(err, &rateErr) {
		code := codeRateLimited
		if rateErr.code != "" {
			code = rateErr.code
		}
		writeJSON(w, http.StatusTooManyRequests, errorBody{Error: errorPayload{
			Code: code, Message: rateErr.Error(), Retryable: !rateErr.final,
		}})
		return
	}

	var unavailErr *unavailableError
	if errors.As(err, &unavailErr) {
		s.log.ErrorContext(r.Context(), "serviço indisponível", slog.String("path", r.URL.Path), slog.String("detail", unavailErr.message))
		writeJSON(w, http.StatusServiceUnavailable, errorBody{Error: errorPayload{
			Code: codeServiceUnavailable, Message: unavailErr.message, Retryable: true,
			RequestID: reqid.FromContext(r.Context()),
		}})
		return
	}

	if _, ok := school.IsTeacherLimit(err); ok {
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: errorPayload{
			Code: codeTeacherLimitReached, Message: err.Error(),
		}})
		return
	}
	if module, ok := school.DisabledModule(err); ok {
		writeJSON(w, http.StatusForbidden, errorBody{Error: errorPayload{
			Code: codeModuleDisabled, Message: msgModuleDisabled, Module: string(module),
		}})
		return
	}

	var disabledErr *featureDisabledError
	if errors.As(err, &disabledErr) {
		writeJSON(w, http.StatusServiceUnavailable, errorBody{Error: errorPayload{
			Code: codeFeatureDisabled, Message: disabledErr.message, Retryable: false,
		}})
		return
	}

	var domainErr *lessonplan.Error
	if errors.As(err, &domainErr) {
		status := statusFor(domainErr.Code)
		// 5xx merece log: é falha nossa, não do cliente. Sem a mensagem de
		// domínio — ela pode carregar PII (nome de aluno, trecho de prova).
		if status >= http.StatusInternalServerError {
			attrs := []any{
				slog.String("code", string(domainErr.Code)),
				slog.String("path", r.URL.Path),
			}
			// A saída inválida da IA leva o motivo: as mensagens desse código são
			// fixas ou "campo (motivo)", sem texto do usuário, e sem elas não dá
			// para saber o que o modelo errou.
			if domainErr.Code == lessonplan.CodeAIInvalidOutput {
				attrs = append(attrs, slog.String("detail", domainErr.Message))
			}
			s.log.ErrorContext(r.Context(), "falha ao atender requisição", attrs...)
			s.recordFailure(r, status, string(domainErr.Code), domainErr.Message, errors.Unwrap(domainErr), "")
		}
		payload := errorPayload{
			Code:      string(domainErr.Code),
			Message:   domainErr.Message,
			Retryable: domainErr.Retryable,
			Details:   domainErr.Fields,
		}
		if status >= http.StatusInternalServerError {
			payload.RequestID = reqid.FromContext(r.Context())
		}
		writeJSON(w, status, errorBody{Error: payload})
		return
	}

	s.log.ErrorContext(r.Context(), "erro não classificado",
		slog.String("path", r.URL.Path))
	s.recordFailure(r, http.StatusInternalServerError, string(lessonplan.CodeInternal), "erro não classificado", err, "")
	writeJSON(w, http.StatusInternalServerError, errorBody{Error: errorPayload{
		Code:      string(lessonplan.CodeInternal),
		Message:   "erro interno",
		Retryable: true,
		RequestID: reqid.FromContext(r.Context()),
	}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	// O erro de escrita aqui significa cliente desconectado; não há resposta
	// alternativa a enviar.
	_ = json.NewEncoder(w).Encode(body)
}

// decodeJSON lê o corpo da requisição, rejeitando campos desconhecidos para que
// um cliente com typo no nome do campo receba erro em vez de silêncio.
func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return lessonplan.Invalid("corpo da requisição inválido: " + err.Error())
	}
	return nil
}

func decodeJSONIfPresent(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	if err != nil {
		return lessonplan.Invalid("corpo da requisição inválido: " + err.Error())
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return lessonplan.Invalid("corpo da requisição inválido: " + err.Error())
	}
	return nil
}

// maxBodyBytes limita o corpo aceito. Um plano de aula completo fica bem abaixo
// disso; o limite existe para conter abuso.
const maxBodyBytes = 2 << 20 // 2 MiB
