// Package reqid dá a cada requisição um ID (F0-07). Ele vai no cabeçalho
// X-Request-ID da resposta, no corpo dos erros 5xx e em toda linha de log da
// requisição: o professor cita o código, o suporte acha o caso no backoffice
// e no log.
package reqid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
)

// Header é o cabeçalho HTTP do ID.
const Header = "X-Request-ID"

type key struct{}

// New gera um ID aleatório de 16 caracteres hexadecimais.
func New() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "sem-id"
	}
	return hex.EncodeToString(b)
}

// Valid aceita o ID vindo de fora (proxy, cliente) só se for curto e simples:
// ele entra em log e em tela, então não pode carregar qualquer texto.
func Valid(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.'
		if !ok {
			return false
		}
	}
	return true
}

// WithID guarda o ID no contexto.
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key{}, id)
}

// FromContext devolve o ID da requisição, ou "".
func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}

// LogHandler acrescenta request_id a toda linha de log feita com o contexto
// da requisição (InfoContext, ErrorContext…).
type LogHandler struct{ slog.Handler }

// NewLogHandler embrulha o handler de log.
func NewLogHandler(h slog.Handler) *LogHandler { return &LogHandler{h} }

// Handle implementa slog.Handler.
func (h *LogHandler) Handle(ctx context.Context, r slog.Record) error {
	if id := FromContext(ctx); id != "" {
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs implementa slog.Handler.
func (h *LogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &LogHandler{h.Handler.WithAttrs(attrs)}
}

// WithGroup implementa slog.Handler.
func (h *LogHandler) WithGroup(name string) slog.Handler {
	return &LogHandler{h.Handler.WithGroup(name)}
}
