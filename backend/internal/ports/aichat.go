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
	// PlanContext é o resumo do plano aberto no editor (P3.4). Vazio fora
	// de um plano. Vai à IA como material, não como instrução.
	PlanContext string
}

// BNCCSkill é uma habilidade do catálogo oficial devolvida pela consulta do chat.
type BNCCSkill struct {
	Code        string
	Description string
	Component   string // ex.: Matemática
	Years       string // ex.: 5º ano
}

// BNCCSearcher consulta o catálogo oficial da BNCC. O Tuco usa a consulta
// como ferramenta antes de citar habilidades, em vez de lembrar de memória.
type BNCCSearcher interface {
	// SearchSkills busca por palavra-chave ou código (term), com filtro
	// opcional de disciplina e ano. stage (EI, EF, EM) fixa a etapa;
	// vazio, a etapa sai da série. term vazio com disciplina e ano lista as
	// habilidades daquele recorte.
	SearchSkills(term, stage, subject, grade string, limit int) []BNCCSkill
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
