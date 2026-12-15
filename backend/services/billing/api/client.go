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

// SubscriptionReader é a parte do BillingClient que lê assinaturas em lote. O
// school-service a usa na listagem do backoffice (FR-36).
type SubscriptionReader interface {
	// GetSubscriptions devolve as assinaturas encontradas, por schoolId. Até
	// MaxBatchIDs escolas; escola sem assinatura fica de fora.
	GetSubscriptions(ctx context.Context, schoolIDs []string) (map[string]Subscription, error)
}

// TeacherSeats são as vagas contratadas e o status da assinatura (FR-50).
type TeacherSeats struct {
	Total  int
	Status string
}

// BillingClient é o que outros serviços podem pedir ao billing (SPEC-003 FR-50).
//
// Erros seguem shared/errs: escola sem assinatura é errs.NotFound em
// TeacherSeats; lote acima de MaxBatchIDs é errs.Invalid.
type BillingClient interface {
	SubscriptionReader
	// TeacherSeats devolve as vagas contratadas e o status.
	TeacherSeats(ctx context.Context, schoolID string) (TeacherSeats, error)
	// CanConsumeAi diz se a escola pode usar a IA: assinatura ACTIVE. Sem
	// assinatura → false. A SPEC-004 acrescenta os créditos.
	CanConsumeAi(ctx context.Context, schoolID string) (bool, error)
}
