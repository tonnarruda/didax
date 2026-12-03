// Package ops guarda o que a operação da Didax acompanha no backoffice
// (F0-07): os erros 5xx e os pânicos da API, agrupados por causa.
package ops

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrorEvent é uma falha da API ao atender uma requisição. Não guarda corpo,
// parâmetros nem a mensagem de validação, que podem carregar dado pessoal
// (nome de aluno, trecho de prova): só a mensagem fixa escrita no código.
type ErrorEvent struct {
	At        time.Time
	RequestID string
	Method    string
	// Route é o padrão da rota ("GET /v1/classes/{id}"), não o caminho com IDs.
	Route  string
	Status int
	// Code é o código de domínio (internal, ai_unavailable…) ou "panic".
	Code    string
	Message string
	// CauseType é o tipo Go da causa (ex.: mongo.CommandError).
	CauseType string
	// CauseDetail é a mensagem completa da causa, já mascarada (ScrubDetail):
	// e-mail e sequência longa de dígitos não passam.
	CauseDetail string
	TenantID    string
	Role        string
	// Stack só nos pânicos, já cortado.
	Stack string
	// SchoolName é o nome da escola, preenchido na leitura para o backoffice
	// (não é gravado: o nome pode mudar).
	SchoolName string
}

// Fingerprint agrupa eventos da mesma causa: mesma rota, status, código e
// mensagem.
func (e ErrorEvent) Fingerprint() string {
	return strings.Join([]string{e.Method, e.Route, strconv.Itoa(e.Status), e.Code, e.Message}, "|")
}

// ErrorGroup são os eventos de uma mesma causa numa janela de tempo.
type ErrorGroup struct {
	Fingerprint   string
	Method        string
	Route         string
	Status        int
	Code          string
	Message       string
	Count         int
	Schools       int
	FirstAt       time.Time
	LastAt        time.Time
	LastRequestID string
}

var (
	emailRe  = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	digitsRe = regexp.MustCompile(`\(?\d[\d.\-/() ]{8,}\d`)
)

// maxDetail limita a causa gravada.
const maxDetail = 600

// ScrubDetail prepara a mensagem da causa para o backoffice: mascara e-mail
// (chave duplicada do Mongo mostra o valor do campo) e sequência longa de
// dígitos (CPF, telefone), e corta em maxDetail caracteres.
func ScrubDetail(s string) string {
	s = emailRe.ReplaceAllString(s, "[e-mail]")
	s = digitsRe.ReplaceAllString(s, "[número]")
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxDetail {
		s = string(r[:maxDetail]) + "…"
	}
	return s
}
