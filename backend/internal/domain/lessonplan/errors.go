package lessonplan

import (
	"errors"
	"fmt"
)

// Code é o código de erro do contrato — ver specs/002-plano-aula/spec.md §6.
type Code string

const (
	CodeValidation      Code = "validation_failed"
	CodeForbidden       Code = "forbidden"
	CodeNotFound        Code = "not_found"
	CodeConflict        Code = "conflict"
	CodeVersionConflict Code = "version_conflict"
	CodeAIUnavailable   Code = "ai_unavailable"
	CodeAIInvalidOutput Code = "ai_invalid_output"
	// CodeLiteracyNoCorrections: a escola está sem pacote de correções do
	// Letramento válido (402). Só a correção do Letramento para.
	CodeLiteracyNoCorrections   Code = "literacy_no_corrections"
	CodeUnsupportedExportFormat Code = "unsupported_export_format"
	// CodeLetramentoNotAllowed: o contrato de Letramento cobre só parte dos
	// professores e este não foi escolhido (SPEC-023 LF-04).
	CodeLetramentoNotAllowed Code = "letramento_not_allowed"
	// CodeLiteracyWritingDisabled: a feature flag da Produção Textual está
	// desligada para a escola (SPEC-023 D-07).
	CodeLiteracyWritingDisabled Code = "literacy_writing_disabled"
	CodeInternal                Code = "internal"
)

// FieldError localiza uma falha de validação num campo do payload.
type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Error é o erro de domínio. Carrega o código do contrato, para que a camada
// HTTP não precise inspecionar mensagens.
type Error struct {
	Code      Code
	Message   string
	Retryable bool
	Fields    []FieldError
	cause     error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return string(e.Code) + ": " + e.Message + ": " + e.cause.Error()
	}
	return string(e.Code) + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.cause }

// Invalid indica payload inválido (422).
func Invalid(msg string, fields ...FieldError) *Error {
	return &Error{Code: CodeValidation, Message: msg, Fields: fields}
}

// Forbidden indica ator sem permissão para a ação (403).
func Forbidden(msg string) *Error {
	return &Error{Code: CodeForbidden, Message: msg}
}

// NotFound indica recurso inexistente, purgado ou de outro tenant (404) —
// ver PM-06.
func NotFound(msg string) *Error {
	return &Error{Code: CodeNotFound, Message: msg}
}

// Conflict indica transição de estado inválida (409).
func Conflict(msg string) *Error {
	return &Error{Code: CodeConflict, Message: msg}
}

// VersionConflict indica escrita sobre versão desatualizada (409) — FR-18.
func VersionConflict(expected, current int) *Error {
	return &Error{
		Code: CodeVersionConflict,
		Message: fmt.Sprintf(
			"o plano foi alterado por outra pessoa: versão esperada %d, atual %d",
			expected, current),
	}
}

// AIUnavailable indica falha ou timeout da IA (503, retentável) — FR-34.
func AIUnavailable(cause error) *Error {
	return &Error{
		Code:      CodeAIUnavailable,
		Message:   "a IA está temporariamente indisponível",
		Retryable: true,
		cause:     cause,
	}
}

// AIInvalidOutput indica resposta da IA fora do contrato (502) — BR-03.
func AIInvalidOutput(msg string, cause error) *Error {
	return &Error{
		Code:    CodeAIInvalidOutput,
		Message: "a IA devolveu um resultado inválido: " + msg,
		cause:   cause,
	}
}

// PreserveAIError mantém erros tipados de IA; demais falhas viram indisponibilidade.
func PreserveAIError(err error) error {
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) && (e.Code == CodeAIInvalidOutput || e.Code == CodeAIUnavailable) {
		return e
	}
	return AIUnavailable(err)
}

// UnsupportedExportFormat indica formato de exportação não suportado (422).
func UnsupportedExportFormat(format string) *Error {
	return &Error{
		Code:    CodeUnsupportedExportFormat,
		Message: "formato de exportação não suportado: " + format,
		Fields:  []FieldError{{Field: "format", Reason: "unsupported"}},
	}
}

// Internal envolve uma falha não classificada (500, retentável).
func Internal(msg string, cause error) *Error {
	return &Error{Code: CodeInternal, Message: msg, Retryable: true, cause: cause}
}

// LiteracyNoCorrections: a escola não tem pacote de correções do Letramento
// válido (402). O professor não vê saldo: a mensagem manda à coordenação.
func LiteracyNoCorrections() *Error {
	return &Error{Code: CodeLiteracyNoCorrections, Message: "A correção do Letramento está indisponível para a escola no momento. Fale com a coordenação."}
}

// CodeOf extrai o código de um erro, devolvendo CodeInternal para erros que não
// são de domínio.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return CodeInternal
}

// validation acumula erros de campo para reportá-los todos de uma vez, em vez
// de fazer o cliente descobrir um por requisição.
type validation struct {
	fields []FieldError
}

func (v *validation) require(cond bool, field, reason string) {
	if !cond {
		v.fields = append(v.fields, FieldError{Field: field, Reason: reason})
	}
}

func (v *validation) add(field, reason string) {
	v.fields = append(v.fields, FieldError{Field: field, Reason: reason})
}

// result devolve nil quando não houve falha, ou o *Error consolidado.
func (v *validation) result(msg string) error {
	if len(v.fields) == 0 {
		return nil
	}
	return Invalid(msg, v.fields...)
}
