// Package httpapi expõe a assinatura por HTTP ao backoffice (SPEC-003 FR-49).
// O gateway exige platform admin em /api/v1/backoffice (BR-12).
package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/tonnarruda/didax/backend/gateway"
	"github.com/tonnarruda/didax/backend/services/billing/internal/domain"
	"github.com/tonnarruda/didax/backend/shared/errs"
	"github.com/tonnarruda/didax/backend/shared/httpx"
	"github.com/tonnarruda/didax/backend/shared/reqctx"
)

// Service é o que os handlers precisam dos casos de uso.
type Service interface {
	GetSubscription(ctx context.Context, schoolID string) (domain.Subscription, error)
	UpdateSubscription(ctx context.Context, actorUserID, schoolID string, ch domain.SubscriptionChange) (domain.Subscription, error)
}

// Rotas (FR-49).
const (
	RouteGet   = "GET /api/v1/backoffice/schools/{schoolId}/subscription"
	RoutePatch = "PATCH /api/v1/backoffice/schools/{schoolId}/subscription"
)

// Handlers é o conjunto de handlers HTTP do billing.
type Handlers struct {
	svc Service
}

// New cria os handlers.
func New(svc Service) *Handlers { return &Handlers{svc: svc} }

// Mount registra as rotas no roteador do gateway.
func (h *Handlers) Mount(r *gateway.Router) {
	r.HandleFunc(RouteGet, h.get)
	r.HandleFunc(RoutePatch, h.patch)
}

// SubscriptionJSON é a assinatura na API. currentPeriodEnd é null sem fim definido.
type SubscriptionJSON struct {
	SchoolID           string     `json:"schoolId"`
	PlanCode           string     `json:"planCode"`
	Status             string     `json:"status"`
	TeacherSeats       int        `json:"teacherSeats"`
	AIMonthlyCredits   int        `json:"aiMonthlyCredits"`
	CurrentPeriodStart time.Time  `json:"currentPeriodStart"`
	CurrentPeriodEnd   *time.Time `json:"currentPeriodEnd"`
	UpdatedBy          string     `json:"updatedBy"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

func subscriptionJSON(s domain.Subscription) SubscriptionJSON {
	out := SubscriptionJSON{
		SchoolID: s.SchoolID, PlanCode: s.PlanCode, Status: s.Status, TeacherSeats: s.TeacherSeats,
		AIMonthlyCredits: s.AIMonthlyCredits, CurrentPeriodStart: s.CurrentPeriodStart, UpdatedBy: s.UpdatedBy, UpdatedAt: s.UpdatedAt,
	}
	if !s.CurrentPeriodEnd.IsZero() {
		end := s.CurrentPeriodEnd
		out.CurrentPeriodEnd = &end
	}
	return out
}

func (h *Handlers) get(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.GetSubscription(r.Context(), r.PathValue("schoolId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, subscriptionJSON(s))
}

// patchBody: campo ausente não muda; currentPeriodEnd null apaga o fim do período.
type patchBody struct {
	PlanCode         *string         `json:"planCode"`
	Status           *string         `json:"status"`
	TeacherSeats     *int            `json:"teacherSeats"`
	AIMonthlyCredits *int            `json:"aiMonthlyCredits"`
	CurrentPeriodEnd json.RawMessage `json:"currentPeriodEnd"`
}

func (h *Handlers) patch(w http.ResponseWriter, r *http.Request) {
	var b patchBody
	if err := httpx.DecodeJSON(r, &b); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ch := domain.SubscriptionChange{PlanCode: b.PlanCode, Status: b.Status, TeacherSeats: b.TeacherSeats, AIMonthlyCredits: b.AIMonthlyCredits}
	switch {
	case b.CurrentPeriodEnd == nil:
	case bytes.Equal(bytes.TrimSpace(b.CurrentPeriodEnd), []byte("null")):
		ch.ClearPeriodEnd = true
	default:
		var end time.Time
		if err := json.Unmarshal(b.CurrentPeriodEnd, &end); err != nil {
			httpx.WriteError(w, r, errs.NewInvalid("currentPeriodEnd", errs.ReasonInvalidType))
			return
		}
		ch.CurrentPeriodEnd = &end
	}
	rc, _ := reqctx.From(r.Context())
	s, err := h.svc.UpdateSubscription(r.Context(), rc.UserID, r.PathValue("schoolId"), ch)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, subscriptionJSON(s))
}
