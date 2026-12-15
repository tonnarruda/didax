package api

import "context"

// MaxBatchIDs é o maior lote aceito por GetSubscriptions (FR-50).
const MaxBatchIDs = 500

// Subscription são os dados públicos da assinatura de uma escola.
type Subscription struct {
	SchoolID     string
	PlanCode     string
	Status       string
	TeacherSeats int
}

// SubscriptionReader é a parte do BillingClient (FR-50) que lê assinaturas em
// lote. O school-service a usa na listagem do backoffice (FR-36); o
// BillingClient completo entra na T-07.
type SubscriptionReader interface {
	// GetSubscriptions devolve as assinaturas encontradas, por schoolId. Até
	// MaxBatchIDs escolas; escola sem assinatura fica de fora.
	GetSubscriptions(ctx context.Context, schoolIDs []string) (map[string]Subscription, error)
}
