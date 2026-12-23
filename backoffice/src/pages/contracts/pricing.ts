import type { Plan } from '@/api/commercial'
import type { CommercialConditions, ProposalTerms, ProposalTotals } from '@/api/contractOps'

/**
 * Conta da proposta no navegador, para a prévia enquanto se edita. Espelha
 * proposal.Terms.Compute (backend/internal/domain/proposal): o servidor
 * recalcula ao salvar e é quem vale.
 */

/** Preço copiado do plano e das condições comerciais. */
export type PriceInputs = Pick<
  ProposalTerms,
  'mode' | 'students' | 'upfront' | 'pilot' | 'fixed_cents' | 'fixed_period' | 'months' | 'student_price_cents' | 'minimum_cents' | 'setup_fee_cents' | 'upfront_discount_pct' | 'pilot_months' | 'pilot_discount_pct' | 'addon_fixed_cents' | 'no_setup_fee'
>

/** Divisão inteira arredondada, como (a + b/2) / b no Go para positivos. */
const roundDiv = (a: number, b: number) => Math.floor((a + Math.floor(b / 2)) / b)

export const pilotDiscount = (monthlyCents: number, pct: number) => roundDiv(monthlyCents * pct, 100)

export function computeTotals(t: PriceInputs): ProposalTotals {
  const out: ProposalTotals = {
    gross_cents: 0, minimum_applied: false, monthly_cents: 0, annual_cents: 0, upfront_discount_cents: 0,
    pilot_months: 0, pilot_discount_cents: 0, setup_fee_cents: 0, total_cents: 0,
  }
  if (t.mode === 'valor_fechado') {
    if (t.fixed_period === 'ano') {
      out.annual_cents = t.fixed_cents
      out.monthly_cents = roundDiv(t.fixed_cents, 12)
    } else {
      out.monthly_cents = t.fixed_cents
    }
  } else {
    out.gross_cents = t.students * t.student_price_cents
    out.monthly_cents = out.gross_cents
    if (out.monthly_cents < t.minimum_cents) {
      out.monthly_cents = t.minimum_cents
      out.minimum_applied = true
    }
    // Planos de valor fixo somam ao mensal por aluno.
    out.monthly_cents += t.addon_fixed_cents ?? 0
    if (t.upfront) {
      const year = out.monthly_cents * 12
      out.upfront_discount_cents = roundDiv(year * t.upfront_discount_pct, 100)
      out.annual_cents = year - out.upfront_discount_cents
    }
  }
  if (out.annual_cents > 0) {
    out.total_cents = roundDiv(out.annual_cents * t.months, 12)
  } else {
    out.total_cents = out.monthly_cents * t.months
    if (t.pilot) {
      out.pilot_months = Math.min(t.pilot_months, t.months)
      out.pilot_discount_cents = pilotDiscount(out.monthly_cents, t.pilot_discount_pct) * out.pilot_months
      out.total_cents -= out.pilot_discount_cents
    }
  }
  if (!t.pilot && !t.no_setup_fee) out.setup_fee_cents = t.setup_fee_cents
  out.total_cents += out.setup_fee_cents
  return out
}

/** Plano comercial ativo e por aluno do nível (o que o backend copia para a proposta). */
export function perStudentPlan(plans: Plan[] | null | undefined, pkg: string): Plan | undefined {
  return (plans ?? []).find((p) => p.package === pkg && p.status === 'active' && p.pricing === 'por_aluno')
}

/** Os planos escolhidos na proposta; sem IDs (proposta antiga), o do nível. */
export function chosenPlans(plans: Plan[] | null | undefined, planIds: string[], pkg: string): Plan[] {
  if (planIds.length) return planIds.map((id) => (plans ?? []).find((p) => p.id === id)).filter((p): p is Plan => !!p)
  const legacy = perStudentPlan(plans, pkg)
  return legacy ? [legacy] : []
}

/** Plano principal (no máximo um por proposta). Plano sem tipo é principal. */
export const isPrincipal = (p: Plan) => p.kind !== 'adicional'

/**
 * Preço vigente para a prévia: soma dos planos (por aluno e mínimo dos planos
 * por aluno; valor fixo dos demais) + condições comerciais. Espelha
 * proposal.ApplyPrices.
 */
export function currentPrices(plans: Plan[], c: CommercialConditions | null | undefined, corrections: Record<string, number> = {}) {
  const perStudent = plans.filter((p) => p.pricing === 'por_aluno')
  // Plano por correção: correções do mês × preço, como valor fixo do mês.
  const correctionCents = plans
    .filter((p) => p.pricing === 'por_correcao')
    .reduce((s, p) => s + (corrections[p.id] ?? p.min_corrections ?? 0) * (p.price_per_correction_cents ?? 0), 0)
  return {
    student_price_cents: perStudent.reduce((s, p) => s + p.price_per_student_cents, 0),
    minimum_cents: perStudent.reduce((s, p) => s + p.minimum_cents, 0),
    addon_fixed_cents: plans.filter((p) => p.pricing === 'fixo').reduce((s, p) => s + p.fixed_cents, 0) + correctionCents,
    setup_fee_cents: c?.setup_fee_cents ?? 0,
    upfront_discount_pct: c?.upfront_discount_pct ?? 0,
    pilot_months: c?.pilot_months ?? 0,
    pilot_discount_pct: c?.pilot_discount_pct ?? 0,
  }
}
