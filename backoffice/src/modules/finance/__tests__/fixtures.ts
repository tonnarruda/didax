import type { AISpend, Billing, CreditsOverview, FairUseReport, FxRates, SpendLine } from '../types'

export const line = (o: Partial<SpendLine> = {}): SpendLine => ({
  calls: 0, errors: 0, input_tokens: 0, output_tokens: 0, cache_read_tokens: 0, cache_write_tokens: 0, cost_micro_usd: 0, cost_cents: 0,
  error_cost_micro_usd: 0, error_cost_cents: 0, unpriced: 0, refunds: 0, refunded_credits: 0, ...o,
})

export const spend: AISpend = {
  period: '2026-12', current: true, periods: ['2026-12', '2026-11'], school_id: '', school_name: '', brl_per_usd_cents: 600,
  total: line({ calls: 120, errors: 4, input_tokens: 500_000, output_tokens: 80_000, cost_micro_usd: 10_000_000, cost_cents: 6000, error_cost_cents: 300, error_cost_micro_usd: 500_000, unpriced: 2 }),
  revenue_cents: 150_000, projection_cents: 10_000, days_elapsed: 18, days_in_month: 31,
  features: [
    { feature: 'plano_gerar', ...line({ calls: 100, cost_cents: 4500, cost_micro_usd: 7_500_000 }) },
    { feature: 'chat', ...line({ calls: 20, cost_cents: 1500, cost_micro_usd: 2_500_000 }) },
  ],
  models: [{ model: 'claude-sonnet-5', ...line({ calls: 120, cost_cents: 6000, cost_micro_usd: 10_000_000 }), cache_saving_cents: 0, cache_saving_micro_usd: 0 }],
  schools: [
    { school_id: 'sch_a', school_name: 'Escola Alfa', ...line({ calls: 100, cost_cents: 5000, cost_micro_usd: 8_000_000 }), revenue_cents: 150_000, brl_per_usd_cents: 620, top_feature: 'plano_gerar' },
    { school_id: 'sch_b', school_name: 'Escola Beta', ...line({ calls: 20, cost_cents: 1000, cost_micro_usd: 2_000_000 }), revenue_cents: 0, brl_per_usd_cents: 600, top_feature: 'chat' },
  ],
  days: [],
}

export const billing: Billing = {
  items: [
    { id: 'c1', contract_id: 'k1', contract_version: 1, period: '2026-12', amount_cents: 150_000, adjusted_cents: 0, paid_cents: 100_000, balance_cents: 50_000, due_on: '2026-12-10', status: 'aberta', partial: true, moved: false, previous_price: false, cancelled_on: '', cancel_reason: '', school_id: 'sch_a', school_name: 'Escola Alfa', ledger_version: 1 },
  ],
  totals: { due_month_cents: 150_000, paid_month_cents: 100_000, overdue_cents: 0, forecast_cents: 300_000, contracts: 1 },
}

export const credits: CreditsOverview = {
  period: '2026-12',
  anthropic: {
    check: null, purchased_after_check: 0, spent_calls: 120, spent_partial: 0, spent_unpriced: 0, topups: [], purchased_micro_usd: 50_000_000,
    spent_micro_usd: 10_000_000, available_micro_usd: 40_000_000, committed_unspent_micro_usd: 5_000_000, below_committed: false, suggested_topup_micro_usd: 0, spent_since: '2026-12-01', micro_usd_per_credit: 9000,
  },
}

export const fairUse: FairUseReport = { period: '2026-12', current: true, periods: ['2026-12'], threshold_micro_usd: 15_000_000, cost_micro_usd: 10_000_000, calls: 120, people: [], schools: [] }

export const fxRates: FxRates = {
  current: { id: 'fx2', brl_per_usd_cents: 585, valid_from: '2026-12-01', created_at: '2026-11-30T12:00:00Z', created_by: 'opr_1' },
  items: [
    { id: 'fx3', brl_per_usd_cents: 590, valid_from: '2099-01-01', created_at: '2026-12-18T12:00:00Z', created_by: 'opr_1', note: 'agendada' },
    { id: 'fx2', brl_per_usd_cents: 585, valid_from: '2026-12-01', created_at: '2026-11-30T12:00:00Z', created_by: 'opr_1' },
    { id: 'fx1', brl_per_usd_cents: 600, valid_from: '2026-11-01', valid_to: '2026-11-30', created_at: '2026-10-30T12:00:00Z', created_by: 'opr_1' },
  ],
}
