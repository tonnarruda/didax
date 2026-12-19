// Package tenant guarda a escola da requisição. Consulta sem tenant falha.
package tenant

import (
	"context"
	"errors"
)

type ctxKey struct{}

// ErrMissing indica leitura ou escrita sem escola.
var ErrMissing = errors.New("consulta sem tenant")

// WithID coloca a escola no contexto.
func WithID(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, ctxKey{}, tenantID)
}

// Require devolve a escola do contexto. Sem tenant, falha.
func Require(ctx context.Context) (string, error) {
	id, _ := ctx.Value(ctxKey{}).(string)
	if id == "" {
		return "", ErrMissing
	}
	return id, nil
}
