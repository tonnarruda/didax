/**
 * Tipos do módulo Comercial (DIDAX-BACKOFFICE-001 §3.4). Espelham o JSON de
 * backend/internal/httpapi/backoffice_contracts.go e backoffice_proposals.go.
 * Valores monetários sempre em centavos.
 */

export type ContractStatus = 'vigente' | 'substituido' | 'encerrado' | 'renovado'
export type ContractMode = 'por_professor' | 'valor_fechado'
export type ChargeStatus = 'a_vencer' | 'vencida' | 'paga' | 'isenta' | 'cancelada'
export type FinanceStatus = 'em_dia' | 'em_atraso' | 'sem_contrato'
export type EntryKind = 'pagamento' | 'ajuste' | 'estorno' | 'marco'
export type ProposalStatus = 'rascunho' | 'enviada' | 'aceita' | 'recusada'
export type FixedPeriod = '' | 'mes' | 'ano'

export interface Contract {
  id: string
  school_id: string
  proposal_id: string
  version: number
  status: ContractStatus
  mode: ContractMode
  package: string
  fluency: boolean
  letramento_teachers: number
  teachers: number
  credits_per_teacher: number
  franchise: number
  monthly_cents: number
  /** Duração da vigência em meses. */
  months: number
  /** Custo de IA de referência da franquia (teto na Anthropic), em µUS$: por mês e na vigência. */
  ai_reference_monthly_micro_usd: number
  ai_reference_total_micro_usd: number
  ai_reference_per_credit_micro_usd: number
  annual_cents: number
  brl_per_usd_cents: number
  starts_on: string
  ends_on: string
  billing_day: number
  notes: string
  ended_on: string
  end_reason: string
  renewed_from: string
  created_by: string
  created_at: string
}

/** Mensalidade (SPEC-026). */
export interface Charge {
  id: string
  contract_id: string
  contract_version: number
  period: string
  amount_cents: number
  adjusted_cents: number
  paid_cents: number
  balance_cents: number
  due_on: string
  status: ChargeStatus
  partial: boolean
  moved: boolean
  previous_price: boolean
  cancelled_on: string
  cancel_reason: string
}

/** Mensalidade na lista geral (GET /billing). */
export interface BillingCharge extends Charge {
  school_id: string
  school_name: string
  ledger_version: number
}

export interface BillingTotals {
  due_month_cents: number
  paid_month_cents: number
  overdue_cents: number
  forecast_cents: number
  contracts: number
}

export interface BillingResponse {
  items: BillingCharge[]
  totals: BillingTotals
}

export interface Allocation {
  charge_id: string
  cents: number
}

/** Pagamento, ajuste, estorno ou marco do livro da escola. */
export interface LedgerEntry {
  id: string
  kind: EntryKind
  paid_on: string
  amount_cents: number
  note: string
  charge_id: string
  allocations: Allocation[]
  reversed: boolean
  created_by: string
  created_at: string
}

export interface ContractSummary {
  /** Receita contratada (não é recebimento). */
  contracted_cents: number
  /** Pagamentos registrados. */
  received_cents: number
  to_receive_cents: number
  overdue_cents: number
}

export interface Divergence {
  field: string
  contract: string
  school: string
}

export interface ContractView {
  school_id: string
  current: Contract | null
  versions: Contract[]
  charges: Charge[]
  entries: LedgerEntry[]
  summary: ContractSummary
  ledger_version: number
  can_renew: boolean
  finance: FinanceStatus | string
  expired: boolean
  expiring: boolean
  divergences: Divergence[]
  credits_monthly: number
  credits_monthly_next: number
  credits_next_period: string
  today: string
}

/** Corpo do PUT /schools/{id}/contract: só o que mudou. */
export interface ContractEditBody {
  version: number
  teachers?: number
  credits_per_teacher?: number
  monthly_cents?: number
  ends_on?: string
  billing_day?: number
  notes?: string
  /** AAAA-MM: mês a partir do qual a alteração vale (§3.4: data de vigência). */
  effective_from: string
}

/** Resposta do PUT ?preview=1: meses afetados. */
export interface ContractEditPlan {
  update: string[]
  kept: string[]
  added: string[]
  cancel: string[]
  blocked: string[]
}

export interface RenewBody {
  version: number
  months: number
  teachers?: number
  credits_per_teacher?: number
  monthly_cents?: number
  billing_day?: number
  notes?: string
}

export interface EndBody {
  version: number
  ended_on: string
  reason: string
}

export interface PaymentBody {
  ledger_version: number
  paid_on: string
  amount_cents: number
  note: string
  charge_ids: string[]
}

export interface PaymentPreviewItem {
  charge_id: string
  period: string
  cents: number
  balance_after_cents: number
}

export interface AdjustmentBody {
  ledger_version: number
  amount_cents: number
  reason: string
}

// --- Propostas e tabela de preços --------------------------------------

export interface PriceTable {
  /** Preço por professor/mês por nível (core, gestao). */
  levels: Record<string, number>
  letramento: number
  credits_per_teacher: number
  brl_per_usd_cents: number
  version: number
  updated_at: string | null
}

export interface ProposalCustomer {
  school_id: string
  name: string
  legal_name: string
  cnpj: string
  city: string
  uf: string
  contact_name: string
  contact_email: string
  contact_phone: string
}

export interface ProposalTerms {
  mode: ContractMode
  package: string
  fluency: boolean
  letramento_teachers: number
  teachers: number
  discount_pct: number
  fixed_cents: number
  fixed_period: FixedPeriod
  credits_per_teacher: number
  months: number
  valid_until: string
  notes: string
  level_price_cents?: number
  letramento_price_cents?: number
  brl_per_usd_cents?: number
}

export interface ProposalTotals {
  unit_cents: number
  letramento_cents: number
  gross_cents: number
  discount_cents: number
  monthly_cents: number
  total_cents: number
  annual_cents: number
  monthly_credits: number
  ai_cost_cents: number
  ai_share_pct: number
}

export interface Proposal {
  id: string
  number: number
  status: ProposalStatus
  expired: boolean
  version: number
  created_by: string
  created_at: string
  updated_at: string
  sent_at: string | null
  decided_at: string | null
  contract_id: string
  direct: boolean
  customer: ProposalCustomer
  terms: ProposalTerms
  totals: ProposalTotals
}

export interface ProposalInput {
  customer: ProposalCustomer
  terms: ProposalTerms
}

export interface RegisterContractBody {
  terms: Omit<ProposalTerms, 'discount_pct' | 'valid_until'> & { discount_pct?: number; valid_until?: string }
  starts_on: string
  billing_day: number
}

export interface ApplyProposalBody {
  version: number
  school_id: string
  starts_on: string
  billing_day: number
}

/** Escola resumida para escolher onde aplicar a proposta. */
export interface SchoolOption {
  id: string
  name: string
  contract: unknown | null
}
