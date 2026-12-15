// Package api é a interface pública do billing-service (SPEC-003): o BillingClient e os
// eventos que o serviço publica. Só usa a biblioteca padrão e shared/ (AR-04).
package api

import "github.com/tonnarruda/didax/backend/shared/events"

// Status da assinatura (SPEC-003 §5). Sem TRIALING: não há período de teste (D-18).
const (
	StatusActive    = "ACTIVE"
	StatusPastDue   = "PAST_DUE"
	StatusSuspended = "SUSPENDED"
	StatusCanceled  = "CANCELED"
)

// SubscriptionUpdated é publicado a cada alteração da assinatura (SPEC-003 BR-39).
type SubscriptionUpdated struct {
	SchoolID     string `json:"schoolId"`
	PlanCode     string `json:"planCode"`
	Status       string `json:"status"`
	TeacherSeats int    `json:"teacherSeats"`
	// AIMonthlyCredits é a cota mensal de créditos de IA negociada (SPEC-004 FR-62, D-30).
	AIMonthlyCredits int `json:"aiMonthlyCredits"`
}

// TopicSubscriptionUpdated é o tópico do SubscriptionUpdated.
var TopicSubscriptionUpdated = events.Topic[SubscriptionUpdated]{Name: "SubscriptionUpdated"}
