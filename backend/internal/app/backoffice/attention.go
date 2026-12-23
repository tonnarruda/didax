package backoffice

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tonnarruda/didax/backend/internal/domain/school"
)

// Painel "Precisa de atenção" e billing (SPEC-024 PO-01, BL-06, EX-03).

// Tipos de item de atenção, na ordem em que aparecem.
const (
	AttentionOverdue  = "cobranca_vencida"
	AttentionNegative = "margem_negativa"
	// AttentionAIExceptional: custo de IA acima de 20% do contrato por 2
	// meses seguidos: a Didax conversa com a coordenação (DIDAX-COM-001 §8.4).
	AttentionAIExceptional = "ia_uso_excepcional"
	// AttentionAIShare: custo de IA do mês acima de 15% do contrato (§8.3).
	AttentionAIShare = "ia_acima_do_limite"
	// AttentionAIBudget: franquia mensal de IA da escola esgotada (a IA está
	// parada) ou acima de 80% (DIDAX-COM-003 §6).
	AttentionAIBudget = "ia_franquia"
	// AttentionLiteracyPack: Letramento ligado sem pacote de correções
	// válido, ou com o pacote acabando ou vencendo.
	AttentionLiteracyPack = "letramento_pacote"
	AttentionExpired      = "contrato_vencido"
	AttentionExpiring     = "contrato_vencendo"
	AttentionOnboarding   = "onboarding_parado"

	// AIShareAlertPct e AIShareExceptionalPct são os limites do §8.
	AIShareAlertPct       = 15
	AIShareExceptionalPct = 20
	// packLowPct e packExpiringDays: pacote acabando (até 10% restante) ou
	// vencendo (até 30 dias).
	packLowPct       = 10
	packExpiringDays = 30
)

var attentionOrder = map[string]int{
	AttentionOverdue: 0, AttentionNegative: 1, AttentionAIBudget: 2, AttentionAIExceptional: 3, AttentionAIShare: 4,
	AttentionLiteracyPack: 5, AttentionExpired: 6, AttentionExpiring: 7, AttentionOnboarding: 8,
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
// convertido pela cotação rate. ok false sem contrato.
func marginCents(b *SchoolBilling, costMonthMicroUSD, rate int64) (int64, bool) {
	if b == nil || b.MonthlyCents == 0 {
		return 0, false
	}
	return b.MonthlyCents - costCents(costMonthMicroUSD, rate), true
}

// costCents converte micro-dólares em centavos de real pela cotação
// (centavos por dólar), arredondando.
func costCents(microUSD, brlPerUSDCents int64) int64 {
	return (microUSD*brlPerUSDCents + 500_000) / 1_000_000
}

// attention monta a lista do painel a partir do que o Dashboard já leu.
func (s *Service) attention(ctx context.Context, d *Dashboard, costMonth map[string]int64) error {
	fxNow, hasFX, err := s.currentFX(ctx)
	if err != nil {
		return err
	}
	if !hasFX {
		fxNow = defaultBRLPerUSDCents
	}
	shares, err := s.contractAICost(ctx)
	if err != nil {
		return err
	}
	for i := range d.PerSchool {
		h := &d.PerSchool[i]
		st := h.SchoolStats
		add := func(kind, detail string) {
			d.Attention = append(d.Attention, AttentionItem{SchoolID: st.School.ID, SchoolName: st.School.Name, Kind: kind, Detail: detail})
		}
		if m, ok := marginCents(st.Billing, costMonth[st.School.ID], fxNow); ok {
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
			if b.MonthlyCents > 0 {
				cur := sharePct(costCents(shares[st.School.ID].current, fxNow), b.MonthlyCents)
				prev := sharePct(costCents(shares[st.School.ID].previous, fxNow), b.MonthlyCents)
				switch {
				case cur > AIShareExceptionalPct && prev > AIShareExceptionalPct:
					add(AttentionAIExceptional, fmt.Sprintf("IA em %d%% do contrato no mês e %d%% no anterior: conversar com a coordenação", cur, prev))
				case cur > AIShareAlertPct:
					add(AttentionAIShare, fmt.Sprintf("IA em %d%% do valor do contrato no mês (limite %d%%)", cur, AIShareAlertPct))
				}
			}
			if b.Expired {
				add(AttentionExpired, "vigência terminou em "+b.EndsOn)
			} else if b.Expiring {
				add(AttentionExpiring, "vence em "+b.EndsOn)
			}
		}
		if s.aiBudget != nil && st.School.Active() {
			if detail, ok, err := s.budgetAttention(ctx, st.School.ID); err != nil {
				return err
			} else if ok {
				add(AttentionAIBudget, detail)
			}
		}
		if s.packs != nil && st.School.Active() && st.School.HasAnyModule(school.ModuleProducaoTextual, school.ModuleRedacaoEnem) {
			if detail, ok, err := s.packAttention(ctx, st.School.ID); err != nil {
				return err
			} else if ok {
				add(AttentionLiteracyPack, detail)
			}
		}
		if st.School.Active() && st.Onboarding != OnboardingInUse && st.StalledDays > OnboardingStallDays {
			add(AttentionOnboarding, fmt.Sprintf("%s há %d dias", onboardingLabel(st.Onboarding), st.StalledDays))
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

type monthCost struct{ current, previous int64 }

// contractAICost é o custo de IA de cada escola no mês corrente e no
// anterior, sem o Letramento (pago pelos pacotes de correções).
func (s *Service) contractAICost(ctx context.Context) (map[string]monthCost, error) {
	out := map[string]monthCost{}
	if s.usage == nil {
		return out, nil
	}
	cur := monthOf(s.clock.Now())
	prev := previousMonth(cur)
	rows, err := s.usage.AIUsageSince(ctx, prev+"-01")
	if err != nil {
		return nil, err
	}
	for _, d := range rows {
		if d.Feature.Literacy() {
			continue
		}
		m := out[d.TenantID]
		switch {
		case strings.HasPrefix(d.Day, cur):
			m.current += d.CostMicroUSD
		case strings.HasPrefix(d.Day, prev):
			m.previous += d.CostMicroUSD
		}
		out[d.TenantID] = m
	}
	return out, nil
}

// packAttention diz se o pacote de correções do Letramento pede ação.
func (s *Service) packAttention(ctx context.Context, schoolID string) (string, bool, error) {
	b, err := s.packs.Balance(ctx, schoolID)
	if err != nil {
		return "", false, err
	}
	if b.Remaining == 0 {
		return "Letramento ligado sem pacote de correções válido: a correção está parada", true, nil
	}
	var total int
	for _, p := range b.Packs {
		if p.Usable(s.clock.Now()) {
			total += p.Corrections
		}
	}
	if total > 0 && b.Remaining*100 <= total*packLowPct {
		return fmt.Sprintf("restam %d correções do Letramento", b.Remaining), true, nil
	}
	if left := b.NextExpiry.Sub(s.clock.Now()); left <= packExpiringDays*24*time.Hour && b.NextExpiryRemaining == b.Remaining {
		return fmt.Sprintf("%d correções do Letramento vencem em %s", b.Remaining, b.NextExpiry.In(statementZone).Format("02/01/2006")), true, nil
	}
	return "", false, nil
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
