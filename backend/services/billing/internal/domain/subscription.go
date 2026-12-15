// Package domain contém as regras do billing-service (SPEC-003 §6.5, §6.6):
// assinatura, status e vagas de professor. Não conhece banco, HTTP nem os
// outros serviços; quem conta as vagas ocupadas é o identity.
package domain

import (
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/services/billing/api"
	"github.com/tonnarruda/didax/backend/shared/errs"
)

// Limites da FR-35, FR-49 e FR-50.
const (
	MaxPlanCodeLength    = 40
	MaxSubscriptionBatch = api.MaxBatchIDs // GetSubscriptions
)

// ValidStatus diz se s é um status de assinatura conhecido. Sem TRIALING (D-18).
func ValidStatus(s string) bool {
	switch s {
	case api.StatusActive, api.StatusPastDue, api.StatusSuspended, api.StatusCanceled:
		return true
	}
	return false
}

// Subscription é uma assinatura de bill_subscriptions. Uma por escola (BR-37).
type Subscription struct {
	ID                 string
	SchoolID           string
	PlanCode           string
	Status             string
	TeacherSeats       int
	AIMonthlyCredits   int // cota mensal de IA negociada (SPEC-004 FR-62)
	CurrentPeriodStart time.Time
	CurrentPeriodEnd   time.Time // zero = sem fim definido
	UpdatedBy          string
	UpdatedAt          time.Time
}

func checkPlanCode(f *errs.Fields, raw string) string {
	p := strings.TrimSpace(raw)
	switch {
	case p == "":
		f.Add("planCode", errs.ReasonRequired)
	case len(p) > MaxPlanCodeLength:
		f.Add("planCode", errs.ReasonTooLong)
	}
	return p
}

func checkSeats(f *errs.Fields, n int) {
	f.Check(n >= 0 && n <= api.MaxTeacherSeats, "teacherSeats", errs.ReasonOutOfRange)
}

func checkAICredits(f *errs.Fields, n int) {
	f.Check(n >= 0 && n <= api.MaxAIMonthlyCredits, "aiMonthlyCredits", errs.ReasonOutOfRange)
}

// NewSubscription cria a assinatura ao receber o SchoolCreated (FR-48): ACTIVE,
// com as vagas e o plano do evento (padrão PADRAO) e o período começando agora.
// updatedBy é quem criou a escola.
func NewSubscription(id string, ev SchoolCreatedData, now time.Time) (Subscription, error) {
	var f errs.Fields
	if strings.TrimSpace(ev.PlanCode) == "" {
		ev.PlanCode = api.DefaultPlanCode
	}
	plan := checkPlanCode(&f, ev.PlanCode)
	checkSeats(&f, ev.TeacherSeats)
	checkAICredits(&f, ev.AIMonthlyCredits)
	f.Check(ev.SchoolID != "", "schoolId", errs.ReasonRequired)
	if err := f.Err(); err != nil {
		return Subscription{}, err
	}
	return Subscription{
		ID: id, SchoolID: ev.SchoolID, PlanCode: plan, Status: api.StatusActive, TeacherSeats: ev.TeacherSeats,
		AIMonthlyCredits: ev.AIMonthlyCredits, CurrentPeriodStart: now, UpdatedBy: ev.CreatedByUserID, UpdatedAt: now,
	}, nil
}

// SchoolCreatedData são os campos do SchoolCreated que o billing usa. O caso de
// uso copia do evento; o domínio não depende do tipo do school-service.
type SchoolCreatedData struct {
	SchoolID         string
	CreatedByUserID  string
	TeacherSeats     int
	AIMonthlyCredits int
	PlanCode         string
}

// SubscriptionChange é o PATCH do backoffice (FR-49). Campos nil não mudam.
// ClearPeriodEnd apaga o fim do período; não vai junto com CurrentPeriodEnd.
type SubscriptionChange struct {
	PlanCode         *string
	Status           *string
	TeacherSeats     *int
	AIMonthlyCredits *int
	CurrentPeriodEnd *time.Time
	ClearPeriodEnd   bool
}

// Apply valida e aplica a alteração. Qualquer status pode ir para qualquer
// outro: é o backoffice corrigindo à mão, sem cobrança real nesta spec.
// Reduzir as vagas abaixo das ocupadas é permitido e não suspende ninguém
// (FR-53). changed diz se algo mudou: sem mudança, não há o que publicar.
func (s *Subscription) Apply(ch SubscriptionChange, by string, now time.Time) (changed bool, err error) {
	if ch.PlanCode == nil && ch.Status == nil && ch.TeacherSeats == nil && ch.AIMonthlyCredits == nil && ch.CurrentPeriodEnd == nil && !ch.ClearPeriodEnd {
		return false, errs.NewInvalid("body", errs.ReasonRequired)
	}
	var f errs.Fields
	next := *s
	if ch.PlanCode != nil {
		next.PlanCode = checkPlanCode(&f, *ch.PlanCode)
	}
	if ch.Status != nil {
		next.Status = *ch.Status
		f.Check(ValidStatus(next.Status), "status", errs.ReasonNotAllowed)
	}
	if ch.TeacherSeats != nil {
		next.TeacherSeats = *ch.TeacherSeats
		checkSeats(&f, next.TeacherSeats)
	}
	if ch.AIMonthlyCredits != nil {
		next.AIMonthlyCredits = *ch.AIMonthlyCredits
		checkAICredits(&f, next.AIMonthlyCredits)
	}
	switch {
	case ch.ClearPeriodEnd && ch.CurrentPeriodEnd != nil:
		f.Add("currentPeriodEnd", errs.ReasonInvalid)
	case ch.ClearPeriodEnd:
		next.CurrentPeriodEnd = time.Time{}
	case ch.CurrentPeriodEnd != nil:
		next.CurrentPeriodEnd = ch.CurrentPeriodEnd.UTC()
		f.Check(next.CurrentPeriodEnd.After(next.CurrentPeriodStart), "currentPeriodEnd", errs.ReasonOutOfRange)
	}
	if err := f.Err(); err != nil {
		return false, err
	}
	changed = next.PlanCode != s.PlanCode || next.Status != s.Status || next.TeacherSeats != s.TeacherSeats ||
		next.AIMonthlyCredits != s.AIMonthlyCredits ||
		!next.CurrentPeriodEnd.Equal(s.CurrentPeriodEnd)
	if !changed {
		return false, nil
	}
	next.UpdatedBy, next.UpdatedAt = by, now
	*s = next
	return true, nil
}

// Blocked diz se a assinatura está no corte suave (FR-54, D-20): SUSPENDED ou
// CANCELED bloqueiam convites, reativações e IA; o resto continua.
func Blocked(status string) bool {
	return status == api.StatusSuspended || status == api.StatusCanceled
}

// CanConsumeAi é a regra do BillingClient.CanConsumeAi nesta spec (FR-50): só
// assinatura ACTIVE. A SPEC-004 acrescenta os créditos.
func CanConsumeAi(status string) bool { return status == api.StatusActive }
