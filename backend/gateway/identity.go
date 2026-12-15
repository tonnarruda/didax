package gateway

import "context"

// identityHolder deixa o log de acesso, que roda por fora, saber o usuário que
// a autenticação, que roda por dentro, identificou.
type identityHolder struct {
	userID string
}

type identityHolderKey struct{}

func withIdentityHolder(ctx context.Context, h *identityHolder) context.Context {
	return context.WithValue(ctx, identityHolderKey{}, h)
}

func identityHolderFrom(ctx context.Context) *identityHolder {
	h, _ := ctx.Value(identityHolderKey{}).(*identityHolder)
	return h
}
