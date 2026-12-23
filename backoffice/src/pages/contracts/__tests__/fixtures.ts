import type { ContractRow, ContractTerms, Plan } from '@/api/commercial'
import type { CommercialConditions, Contract, ContractView, Proposal } from '@/api/contractOps'

export const terms = (over: Partial<ContractTerms> = {}): ContractTerms => ({
  plan_id: 'pln_1', plan_version: 1, licensed_students: 100, discount_cents: 0, conditions: '', history: [], ...over,
})

export const plan = (over: Partial<Plan> = {}): Plan => ({
  id: 'pln_1', name: 'Core Escola', description: 'Plano essencial', modules: ['planejamento', 'avaliacoes', 'correcao', 'paineis'], kind: 'principal', package: 'core', addons: [], features: ['Planejamento', 'Avaliações'],
  pricing: 'por_aluno', price_per_student_cents: 1200, minimum_cents: 50000, fixed_cents: 0, periodicity: 'mensal', student_limit: 0,
  status: 'active', version: 1, versions: [{ version: 1, at: '2026-01-01T00:00:00Z', by: 'ops@didax.com.br', pricing: 'por_aluno', price_per_student_cents: 1200, minimum_cents: 50000, fixed_cents: 0, periodicity: 'mensal', student_limit: 0 }],
  created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z', ...over,
})

export const contract = (over: Partial<Contract> = {}): Contract => ({
  id: 'ctr_1', school_id: 'sch_1', proposal_id: 'prp_1', version: 1, status: 'vigente', mode: 'valor_fechado', package: 'core', plan_id: '', plan_version: 0,
  students: 0, student_price_cents: 0, minimum_cents: 0, monthly_cents: 150000, annual_cents: 0, upfront_discount_pct: 0, setup_fee_cents: 0,
  pilot_months: 0, pilot_discount_pct: 0, sales_rep: '', commission_pct: 10, commission_months: 12, discount_approved_by: '', starts_on: '2026-02-01', ends_on: '2027-01-31', months: 12, billing_day: 10, notes: '', ended_on: '',
  end_reason: '', renewed_from: '', created_by: 'ops', created_at: '2026-01-20T00:00:00Z', ...over,
})

export const row = (over: Partial<ContractRow> = {}): ContractRow => ({
  school_id: 'sch_1', school_name: 'Escola Um', school_status: 'active', organization_id: 'org_1', organization_name: 'Rede Alfa', status: 'active',
  contract: contract() as unknown as ContractRow['contract'], terms: terms(), plan_name: 'Core Escola', reference_cents: 120000,
  licensing: { licensed: 100, registered: 120, active: 90, percent: 120, over: true }, ...over,
})

export const view = (over: Partial<ContractView> = {}): ContractView => ({
  school_id: 'sch_1', current: contract(), versions: [contract()], ai_reserve: null,
  charges: [
    { id: 'chg_1', contract_id: 'ctr_1', contract_version: 1, period: '2026-11', amount_cents: 150000, adjusted_cents: 0, paid_cents: 0, balance_cents: 150000, due_on: '2026-11-10', status: 'vencida', partial: false, moved: false, previous_price: false, cancelled_on: '', cancel_reason: '' },
    { id: 'chg_2', contract_id: 'ctr_1', contract_version: 1, period: '2026-12', amount_cents: 150000, adjusted_cents: 0, paid_cents: 0, balance_cents: 150000, due_on: '2026-12-10', status: 'a_vencer', partial: false, moved: false, previous_price: false, cancelled_on: '', cancel_reason: '' },
  ],
  entries: [], summary: { contracted_cents: 300000, received_cents: 0, to_receive_cents: 300000, overdue_cents: 150000 }, ledger_version: 7,
  can_renew: true, finance: 'em_atraso', expired: false, expiring: false, divergences: [], active_students: 90, today: '2026-12-21', ...over,
})

export const proposal = (over: Partial<Proposal> = {}): Proposal => ({
  id: 'prp_9', number: 12, status: 'aceita', expired: false, version: 3, created_by: 'ops', created_at: '2026-11-01T00:00:00Z', updated_at: '2026-11-02T00:00:00Z',
  sent_at: null, decided_at: null, contract_id: '', direct: false,
  customer: { school_id: '', name: 'Colégio Beta', legal_name: '', cnpj: '', city: 'Recife', uf: 'PE', contact_name: '', contact_email: '', contact_phone: '' },
  terms: {
    mode: 'por_aluno', package: 'core', students: 400, upfront: false, pilot: false, fixed_cents: 0, fixed_period: '', months: 12, valid_until: '2026-12-31', notes: '',
    plan_id: 'pln_1', plan_version: 1, student_price_cents: 490, minimum_cents: 99000, setup_fee_cents: 150000, upfront_discount_pct: 0, pilot_months: 0, pilot_discount_pct: 0,
  },
  totals: {
    gross_cents: 196000, minimum_applied: false, monthly_cents: 196000, annual_cents: 0, upfront_discount_cents: 0, pilot_months: 0, pilot_discount_cents: 0,
    setup_fee_cents: 150000, total_cents: 2502000,
  },
  ...over,
})

export const conditions = (over: Partial<CommercialConditions> = {}): CommercialConditions => ({
  setup_fee_cents: 150000, upfront_discount_pct: 8, strategic_discount_pct: 8, pilot_months: 3, pilot_discount_pct: 50, commission_pct: 10, commission_months: 12, version: 4, updated_at: null, ...over,
})

/** Planos da DIDAX-COM-001: Core R$ 4,90 (mín. R$ 990) e Gestão R$ 7,90 (mín. R$ 1.490). */
export const comPlans = (): Plan[] => [
  plan({ id: 'pln_core', name: 'Core', package: 'core', price_per_student_cents: 490, minimum_cents: 99000 }),
  plan({ id: 'pln_gestao', name: 'Gestão', package: 'gestao', price_per_student_cents: 790, minimum_cents: 149000 }),
]
