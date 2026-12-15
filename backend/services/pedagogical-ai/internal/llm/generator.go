// Package llm é o único lugar do pedagogical-ai que conhece o SDK da Anthropic
// (SPEC-004 AR-11). Define a porta Generator, usada pelos casos de uso, e o
// adaptador Claude, que chama a API de Mensagens com streaming e saída
// estruturada por ferramenta estrita (como a main).
package llm

import (
	"context"
	"time"

	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/domain"
	"github.com/tonnarruda/didax/backend/services/pedagogical-ai/internal/prompts"
)

// Call é o registro de uma chamada ao modelo, para ai_calls (BR-47). Vem
// preenchido também quando a chamada falha: falha também custa.
type Call struct {
	Model            string
	OK               bool
	Partial          bool   // cortada no meio: a saída foi estimada (3 bytes por token)
	ErrorKind        string // vazio quando OK
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	CostMicroUSD     int64
	Priced           bool // false: modelo fora da tabela de preços (custo desconhecido, não zero)
	Duration         time.Duration
}

// Progress recebe o nome de cada campo de nível superior do resultado, na ordem
// em que o modelo começa a escrevê-lo (FR-69). Pode ser nil.
type Progress func(section string)

// Generator é a porta da IA. Toda chamada devolve o Call, com ou sem erro.
// Erros: errs.Unavailable (rede, prazo, erro da API) e errs.BadGateway (recusa,
// corte por max_tokens, saída que não é o JSON pedido).
type Generator interface {
	Generate(ctx context.Context, m prompts.Message, kind domain.Kind, progress Progress) (domain.Generated, Call, error)
	Clarify(ctx context.Context, m prompts.Message) ([]domain.ClarifyQuestion, Call, error)
	Transform(ctx context.Context, m prompts.Message, kind domain.Kind) (domain.Transformed, Call, error)
}
