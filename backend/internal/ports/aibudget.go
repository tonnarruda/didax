package ports

import (
	"context"
	"time"
)

// AIBudget é a franquia mensal de IA de uma escola (DIDAX-COM-003 §6): o valor
// em reais que a Didax libera por mês para toda a IA da escola, exceto o
// Letramento (vendido por pacote). Zero = escola sem franquia (não bloqueia).
type AIBudget struct {
	TenantID     string
	MonthlyCents int64
	UpdatedAt    time.Time
	UpdatedBy    string
}

// AIBudgetMonth é o consumo de uma escola num mês (AAAA-MM, horário de
// Brasília): o custo de IA somado em dólar e o valor extra liberado no mês.
type AIBudgetMonth struct {
	TenantID      string
	Month         string
	SpentMicroUSD int64
	ExtraCents    int64
}

// AIBudgetStore guarda a franquia de cada escola e o consumo por mês.
type AIBudgetStore interface {
	// FindAIBudget devolve a franquia; ok false se nunca configurada.
	FindAIBudget(ctx context.Context, tenantID string) (AIBudget, bool, error)
	PutAIBudget(ctx context.Context, b AIBudget) error
	// ListAIBudgets lista as franquias de todas as escolas (backoffice).
	ListAIBudgets(ctx context.Context) ([]AIBudget, error)
	// AIBudgetMonth devolve o mês; zerado se ainda não houve consumo.
	AIBudgetMonth(ctx context.Context, tenantID, month string) (AIBudgetMonth, error)
	// AddAIBudgetSpend soma custo ao mês (atômico).
	AddAIBudgetSpend(ctx context.Context, tenantID, month string, microUSD int64) error
	// AddAIBudgetExtra soma valor extra liberado no mês (atômico).
	AddAIBudgetExtra(ctx context.Context, tenantID, month string, cents int64) error
}
