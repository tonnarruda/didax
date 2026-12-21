import { download, http, request } from '@/services/http'
import type { ItemList } from '@/types/api'

/**
 * Operação de contratos e financeiro (RF-005, RF-006): contrato por escola
 * (SPEC-024/026), mensalidades e livro de pagamentos, propostas, tabela de
 * preços, câmbio e aportes da Anthropic. Espelha o JSON de
 * backend/internal/httpapi/backoffice_{contracts,proposals,fx,credits}.go.
 * Dinheiro sempre em centavos inteiros (US$ da Anthropic em micro-dólares).
 */

export type ContractVersionStatus = 'vigente' | 'substituido' | 'encerrado' | 'renovado'
export type ContractMode = 'por_professor' | 'valor_fechado'
export type ChargeStatus = 'a_vencer' | 'vencida' | 'paga' | 'isenta' | 'cancelada'
export type EntryKind = 'pagamento' | 'ajuste' | 'estorno' | 'marco'
export type ProposalStatus = 'rascunho' | 'enviada' | 'aceita' | 'recusada'
export type FixedPeriod = '' | 'mes' | 'ano'

/** Versão do contrato da escola (SPEC-024). */
export interface Contract {
  id: string
  school_id: string
  proposal_id: string
  version: number
  status: ContractVersionStatus
  mode: ContractMode
  package: string
  fluency: boolean
  letramento_teachers: number
  teachers: number
  credits_per_teacher: number
  franchise: number
  monthly_cents: number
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
  months: number
  ai_reference_monthly_micro_usd: number
  ai_reference_total_micro_usd: number
  ai_reference_per_credit_micro_usd: number
}

/** Mensalidade (SPEC-026). */
export interface Charge {
  id: string
  contract_id: string
  contract_version: number
  period: string
  amount_cents: number
  /** Descontos e isenções somados. */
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
  contracted_cents: number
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
  finance: string
  expired: boolean
  expiring: boolean
  divergences: Divergence[]
  credits_monthly: number
  credits_monthly_next: number
  credits_next_period: string
  today: string
}

/** PUT /schools/{id}/contract: só o que mudou. */
export interface ContractEditBody {
  version: number
  teachers?: number
  credits_per_teacher?: number
  monthly_cents?: number
  ends_on?: string
  billing_day?: number
  notes?: string
  /** AAAA-MM. */
  effective_from: string
}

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

// --- Propostas e tabela de preços ---------------------------------------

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

// --- Câmbio e conta da Anthropic -------------------------------------------

export interface FxRate {
  id: string
  brl_per_usd_cents: number
  valid_from: string
  valid_to?: string
  superseded?: boolean
  note?: string
  created_at: string
  created_by: string
}

export interface FxRates {
  current: FxRate | null
  items: FxRate[]
}

export interface Topup {
  id: string
  kind: 'aporte' | 'conferencia'
  amount_micro_usd: number
  at: string
  note: string
  operator_id: string
}

export interface AnthropicAccount {
  check: Topup | null
  purchased_after_check: number
  spent_calls: number
  spent_partial: number
  spent_unpriced: number
  topups: Topup[]
  purchased_micro_usd: number
  spent_micro_usd: number
  available_micro_usd: number
  committed_unspent_micro_usd: number
  below_committed: boolean
  suggested_topup_micro_usd: number
  spent_since: string
  micro_usd_per_credit: number
}

export interface CreditsOverview {
  period: string
  anthropic: AnthropicAccount
}

const enc = encodeURIComponent
const school = (id: string) => `/schools/${enc(id)}`
const proposal = (id: string) => `/proposals/${enc(id)}`

export const contractOpsApi = {
  // Contrato da escola
  contract: (schoolId: string) => http.get<ContractView>(`${school(schoolId)}/contract`),
  registerContract: (schoolId: string, body: RegisterContractBody) => http.post<ContractView>(`${school(schoolId)}/contract`, body),
  previewEdit: (schoolId: string, body: ContractEditBody) =>
    request<ContractEditPlan>(`${school(schoolId)}/contract`, { method: 'PUT', body, query: { preview: 1 } }),
  updateContract: (schoolId: string, body: ContractEditBody) => http.put<ContractView>(`${school(schoolId)}/contract`, body),
  renewContract: (schoolId: string, body: RenewBody) => http.post<ContractView>(`${school(schoolId)}/contract/renew`, body),
  endContract: (schoolId: string, body: EndBody) => http.post<ContractView>(`${school(schoolId)}/contract/end`, body),

  // Mensalidades e livro
  billing: () => http.get<BillingResponse>('/billing'),
  previewPayment: (schoolId: string, body: PaymentBody) => http.post<ItemList<PaymentPreviewItem>>(`${school(schoolId)}/payments/preview`, body),
  registerPayment: (schoolId: string, body: PaymentBody) => http.post<ContractView>(`${school(schoolId)}/payments`, body),
  reversePayment: (schoolId: string, entryId: string, ledgerVersion: number) =>
    http.post<ContractView>(`${school(schoolId)}/payments/${enc(entryId)}/reverse`, { ledger_version: ledgerVersion }),
  addAdjustment: (schoolId: string, chargeId: string, body: AdjustmentBody) =>
    http.post<ContractView>(`${school(schoolId)}/charges/${enc(chargeId)}/adjustments`, body),
  reverseAdjustment: (schoolId: string, entryId: string, ledgerVersion: number) =>
    http.post<ContractView>(`${school(schoolId)}/adjustments/${enc(entryId)}/reverse`, { ledger_version: ledgerVersion }),

  // Propostas e tabela de preços
  priceTable: () => http.get<PriceTable>('/proposals/prices'),
  savePriceTable: (body: Omit<PriceTable, 'updated_at'>) => http.put<PriceTable>('/proposals/prices', body),
  proposals: () => http.get<{ proposals: Proposal[] }>('/proposals').then((d) => d.proposals ?? []),
  proposal: (id: string) => http.get<Proposal>(proposal(id)),
  createProposal: (body: ProposalInput) => http.post<Proposal>('/proposals', body),
  updateProposal: (id: string, version: number, body: ProposalInput) => http.put<Proposal>(proposal(id), { ...body, version }),
  setProposalStatus: (id: string, version: number, status: ProposalStatus) => http.post<Proposal>(`${proposal(id)}/status`, { version, status }),
  duplicateProposal: (id: string) => http.post<Proposal>(`${proposal(id)}/duplicate`),
  deleteProposal: (id: string) => http.del<null>(proposal(id)),
  downloadProposalPDF: (id: string, number: number) => download(`${proposal(id)}/pdf`, `proposta-didax-${String(number).padStart(4, '0')}.pdf`),
  applyProposal: (id: string, body: ApplyProposalBody) => http.post<ContractView>(`${proposal(id)}/apply`, body),

  // Câmbio
  fxRates: () => http.get<FxRates>('/fx-rates'),
  addFxRate: (body: { brl_per_usd_cents: number; valid_from: string; note: string }) => http.post<FxRate>('/fx-rates', body),

  // Conta da Anthropic (aportes e conferências)
  credits: () => http.get<CreditsOverview>('/credits'),
  addTopup: (amountUSD: number, note: string) => http.post<Topup>('/credits/topups', { amount_usd: amountUSD, note }),
  addBalanceCheck: (balanceUSD: number, note: string) => http.post<Topup>('/credits/balance-checks', { balance_usd: balanceUSD, note }),
}
