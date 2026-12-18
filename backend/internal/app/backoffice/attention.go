package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/tonnarruda/didax/backend/internal/domain/lessonplan"
	"github.com/tonnarruda/didax/backend/internal/domain/usage"
)

// Painel "Precisa de atenção" e billing (SPEC-024 PO-01, BL-06, EX-03).

// Tipos de item de atenção, na ordem em que aparecem.
const (
	AttentionOverdue    = "cobranca_vencida"
	AttentionNegative   = "margem_negativa"
	AttentionCredits    = "franquia_acabando"
	AttentionExpired    = "contrato_vencido"
	AttentionExpiring   = "contrato_vencendo"
	AttentionOnboarding = "onboarding_parado"
	creditsAlertDay     = 20 // "acima de 80% antes do dia 20"
	creditsAlertPercent = alertPercent
)

var attentionOrder = map[string]int{
	AttentionOverdue: 0, AttentionNegative: 1, AttentionCredits: 2, AttentionExpired: 3, AttentionExpiring: 4, AttentionOnboarding: 5,
}

// AttentionItem é uma escola que pede ação da operação.
type AttentionItem struct {
	SchoolID   string
	SchoolName string
	Kind       string
	Detail     string
}

// BillingTotals somam as mensalidades de todas as escolas (SPEC-026 TL-06, TL-07).
type BillingTotals struct {
	DueMonthCents  int64 // devido nas mensalidades do mês corrente
	PaidMonthCents int64 // pagamentos com data no mês corrente
	OverdueCents   int64 // saldo vencido, de qualquer mês
	ForecastCents  int64 // saldo dos 3 meses seguintes
	Contracts      int   // escolas com contrato vigente
}

func (t *BillingTotals) add(b SchoolBilling) {
	if b.MonthlyCents > 0 || b.EndsOn != "" {
		t.Contracts++
	}
	t.DueMonthCents += b.DueThisMonth
	t.PaidMonthCents += b.PaidThisMonth
	t.OverdueCents += b.OverdueCents
	t.ForecastCents += b.ForecastCents
}

// marginCents é a receita mensal do contrato menos o custo de IA do mês
// convertido pelo câmbio do cadastro (ou do contrato, sem cadastro). ok false sem contrato.
func marginCents(b *SchoolBilling, costMonthMicroUSD int64) (int64, bool) {
	if b == nil || b.MonthlyCents == 0 {
		return 0, false
	}
	return b.MonthlyCents - costCents(costMonthMicroUSD, b.BRLPerUSDCents), true
}

// costCents converte micro-dólares em centavos de real pelo câmbio do
// contrato (centavos por dólar), arredondando.
func costCents(microUSD, brlPerUSDCents int64) int64 {
	return (microUSD*brlPerUSDCents + 500_000) / 1_000_000
}

// SchoolMargin é a margem da IA de uma escola no mês corrente (EX-03): valor
// mensal do contrato menos o custo de IA, no câmbio do contrato. É indicador,
// não cobrança.
type SchoolMargin struct {
	RevenueCents   int64
	CostMicroUSD   int64
	CostCents      int64
	MarginCents    int64
	BRLPerUSDCents int64
}

// schoolMargin calcula a margem do mês para a aba IA da escola. Sem contrato
// vigente (ou sem valor), nil.
func (s *Service) schoolMargin(ctx context.Context, schoolID string) (*SchoolMargin, error) {
	if s.contracts == nil {
		return nil, nil
	}
	c, err := s.contracts.CurrentContract(ctx, schoolID)
	if lessonplan.CodeOf(err) == lessonplan.CodeNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if c.MonthlyCents == 0 {
		return nil, nil
	}
	sched, err := s.fxSchedule(ctx)
	if err != nil {
		return nil, err
	}
	var cost, costBRL int64
	if s.usage != nil {
		days, err := s.usage.AIUsageSince(ctx, usage.Day(s.clock.Now())[:8]+"01")
		if err != nil {
			return nil, err
		}
		for _, d := range days {
			if d.TenantID == schoolID {
				cost += d.CostMicroUSD
				costBRL += costCents(d.CostMicroUSD, rateOn(sched, d.Day, c.BRLPerUSDCents))
			}
		}
	}
	m := &SchoolMargin{RevenueCents: c.MonthlyCents, CostMicroUSD: cost,
		BRLPerUSDCents: rateOn(sched, s.today(), c.BRLPerUSDCents), CostCents: costBRL}
	m.MarginCents = m.RevenueCents - m.CostCents
	return m, nil
}

// attention monta a lista do painel a partir do que o Dashboard já leu.
func (s *Service) attention(ctx context.Context, d *Dashboard, costMonth map[string]int64) error {
	day, _ := strconv.Atoi(s.today()[8:10])
	// Câmbio do cadastro (§3.6), quando houver; senão o do contrato.
	fxNow, hasFX, err := s.currentFX(ctx)
	if err != nil {
		return err
	}
	for i := range d.PerSchool {
		h := &d.PerSchool[i]
		st := h.SchoolStats
		add := func(kind, detail string) {
			d.Attention = append(d.Attention, AttentionItem{SchoolID: st.School.ID, SchoolName: st.School.Name, Kind: kind, Detail: detail})
		}
		bill := st.Billing
		if bill != nil && hasFX {
			cp := *bill
			cp.BRLPerUSDCents = fxNow
			bill = &cp
		}
		if m, ok := marginCents(bill, costMonth[st.School.ID]); ok {
			h.MarginMonthCents = &m
			if m < 0 {
				add(AttentionNegative, "custo de IA do mês acima do valor do contrato: "+brl(m))
			}
		}
		h.CostMonth = costMonth[st.School.ID]
		if b := st.Billing; b != nil {
			if b.OverdueCents > 0 {
				add(AttentionOverdue, brl(b.OverdueCents)+" vencido em aberto")
			}
			if b.Expired {
				add(AttentionExpired, "vigência terminou em "+b.EndsOn)
			} else if b.Expiring {
				add(AttentionExpiring, "vence em "+b.EndsOn)
			}
		}
		if st.School.Active() && st.Onboarding != OnboardingInUse && st.StalledDays > OnboardingStallDays {
			add(AttentionOnboarding, fmt.Sprintf("%s há %d dias", onboardingLabel(st.Onboarding), st.StalledDays))
		}
		if s.credits != nil && day < creditsAlertDay {
			bal, err := s.credits.Balance(ctx, st.School.ID)
			if err != nil {
				return err
			}
			if bal.Allowance > 0 && bal.Used*100 >= bal.Allowance*creditsAlertPercent {
				add(AttentionCredits, fmt.Sprintf("%d de %d créditos da franquia usados antes do dia %d", bal.Used, bal.Allowance, creditsAlertDay))
			}
		}
		if b := st.Billing; b != nil {
			d.Billing.add(*b)
		}
	}
	sort.SliceStable(d.Attention, func(i, j int) bool {
		a, b := d.Attention[i], d.Attention[j]
		if attentionOrder[a.Kind] != attentionOrder[b.Kind] {
			return attentionOrder[a.Kind] < attentionOrder[b.Kind]
		}
		return a.SchoolName < b.SchoolName
	})
	return nil
}

func onboardingLabel(stage string) string {
	switch stage {
	case OnboardingDirection:
		return "aguardando a direção"
	case OnboardingStructure:
		return "sem turma com professor"
	case OnboardingAI:
		return "sem plano gerado com IA"
	}
	return "em uso"
}
