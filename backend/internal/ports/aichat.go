package ports

import (
	"context"

	"github.com/tonnarruda/didax/backend/internal/domain/aichat"
)

// ChatTurn é uma mensagem do histórico enviado ao modelo.
type ChatTurn struct {
	Role    string
	Content string
}

// ChatInput é o histórico da conversa com o Tuco.
type ChatInput struct {
	Messages []ChatTurn
}

// ChatAI é o mesmo provedor dos planos, usado no assistente conversacional.
type ChatAI interface {
	Chat(context.Context, ChatInput) (string, error)
}

// AIChatRepository persiste a conversa atual por tenant+usuário.
type AIChatRepository interface {
	FindAIChatThread(ctx context.Context, tenantID, ownerID string) (*aichat.Thread, error)
	UpsertAIChatThread(context.Context, *aichat.Thread) error
}
