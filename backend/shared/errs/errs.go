// Package errs define os erros de domínio da plataforma (SPEC-001 §4.1, RF-SH-01).
//
// Serviços devolvem *Error com um Kind; o gateway (via shared/httpx) traduz o Kind
// em status HTTP. Nenhum handler escolhe status de erro à mão.
package errs

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Kind classifica um erro para a tradução em HTTP.
type Kind int

// Kinds da tabela da §4.1. O valor zero é Internal: um erro sem classificação
// explícita nunca vira 4xx por acidente.
const (
	Internal Kind = iota
	BadRequest
	Invalid
	Unauthenticated
	Forbidden
	NotFound
	Conflict
	PaymentRequired
	RateLimited
	// BadGateway: um serviço externo (a IA) devolveu resposta inválida (SPEC-004 BR-49).
	BadGateway
	// Unavailable: um serviço externo (a IA) está fora do ar ou estourou o prazo (SPEC-004 BR-51).
	Unavailable
)

var kindNames = map[Kind]string{
	Internal:        "Internal",
	BadRequest:      "BadRequest",
	Invalid:         "Invalid",
	Unauthenticated: "Unauthenticated",
	Forbidden:       "Forbidden",
	NotFound:        "NotFound",
	Conflict:        "Conflict",
	PaymentRequired: "PaymentRequired",
	RateLimited:     "RateLimited",
	BadGateway:      "BadGateway",
	Unavailable:     "Unavailable",
}

func (k Kind) String() string {
	if n, ok := kindNames[k]; ok {
		return n
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// FieldError aponta o campo que causou um erro de validação.
type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Motivos padronizados para FieldError.Reason. Serviços podem usar outros,
// em snake_case, quando nenhum destes servir.
const (
	ReasonRequired     = "required"
	ReasonInvalid      = "invalid"
	ReasonInvalidType  = "invalid_type"
	ReasonUnknownField = "unknown_field"
	ReasonTooLong      = "too_long"
	ReasonOutOfRange   = "out_of_range"
	ReasonNotAllowed   = "not_allowed"
	ReasonNotFound     = "not_found"
)

// Error é o erro de domínio. Message vai para o cliente em erros 4xx, então
// nunca deve conter dado interno; Cause só vai para o log.
type Error struct {
	Kind    Kind
	Message string
	Details []FieldError
	Cause   error
	// RetryAfter, quando positivo, diz em quanto tempo o cliente pode tentar de
	// novo. O httpx o envia no cabeçalho Retry-After (SPEC-002 BR-23).
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString(e.Kind.String())
	if e.Message != "" {
		b.WriteString(": ")
		b.WriteString(e.Message)
	}
	for _, d := range e.Details {
		fmt.Fprintf(&b, " [%s: %s]", d.Field, d.Reason)
	}
	if e.Cause != nil {
		b.WriteString(": ")
		b.WriteString(e.Cause.Error())
	}
	return b.String()
}

// Unwrap expõe a causa para errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.Cause }

// New cria um erro do Kind dado.
func New(k Kind, message string) *Error {
	return &Error{Kind: k, Message: message}
}

// Wrap cria um erro do Kind dado guardando a causa (só para log).
func Wrap(k Kind, message string, cause error) *Error {
	return &Error{Kind: k, Message: message, Cause: cause}
}

// NewBadRequest: corpo ausente ou JSON mal formado (400).
func NewBadRequest(message string) *Error { return New(BadRequest, message) }

// NewInvalid: um campo falhou na validação (422).
func NewInvalid(field, reason string) *Error {
	return &Error{Kind: Invalid, Details: []FieldError{{Field: field, Reason: reason}}}
}

// NewUnauthenticated: sem credencial ou credencial inválida (401).
func NewUnauthenticated(message string) *Error { return New(Unauthenticated, message) }

// NewForbidden: papel sem permissão (403).
func NewForbidden(message string) *Error { return New(Forbidden, message) }

// NewNotFound: inexistente ou de outro tenant (404).
func NewNotFound(message string) *Error { return New(NotFound, message) }

// NewConflict: violação de unicidade (409).
func NewConflict(message string) *Error { return New(Conflict, message) }

// NewPaymentRequired: assinatura ou saldo impedem a operação (402).
func NewPaymentRequired(message string) *Error { return New(PaymentRequired, message) }

// NewRateLimited: tentativas demais; o cliente pode tentar de novo depois de
// retryAfter (429 com Retry-After). retryAfter <= 0 omite o cabeçalho.
func NewRateLimited(message string, retryAfter time.Duration) *Error {
	return &Error{Kind: RateLimited, Message: message, RetryAfter: retryAfter}
}

// As devolve o *Error dentro de err, se houver.
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// KindOf devolve o Kind de err. Erro que não é *Error (nem embrulha um) é Internal.
func KindOf(err error) Kind {
	if e, ok := As(err); ok {
		return e.Kind
	}
	return Internal
}

// Is diz se err é um *Error do Kind dado.
func Is(err error, k Kind) bool {
	if err == nil {
		return false
	}
	return KindOf(err) == k
}

// Fields acumula erros de validação para devolver todos de uma vez.
// O valor zero está pronto para uso.
type Fields struct {
	list []FieldError
}

// Add registra um erro no campo.
func (f *Fields) Add(field, reason string) {
	f.list = append(f.list, FieldError{Field: field, Reason: reason})
}

// Check registra o erro quando ok é false. Devolve ok, para encadear validações.
func (f *Fields) Check(ok bool, field, reason string) bool {
	if !ok {
		f.Add(field, reason)
	}
	return ok
}

// Empty diz se nenhum erro foi registrado.
func (f *Fields) Empty() bool { return len(f.list) == 0 }

// Err devolve nil sem erros registrados; senão um Invalid com todos, na ordem em que entraram.
func (f *Fields) Err() error {
	if f.Empty() {
		return nil
	}
	details := make([]FieldError, len(f.list))
	copy(details, f.list)
	return &Error{Kind: Invalid, Details: details}
}
