import type { SchoolProfileInput } from './schools'
import { download, http, request } from '@/services/http'
import type { ItemList } from '@/types/api'

/**
 * Operação de contratos e financeiro (RF-005, RF-006): contrato por escola
 * (SPEC-024/026), mensalidades e livro de pagamentos, propostas, condições
 * comerciais e câmbio. Espelha o JSON de
 * backend/internal/httpapi/backoffice_{contracts,proposals,fx}.go.
 * Dinheiro sempre em centavos inteiros. Cobrança por aluno (DIDAX-COM-001).
 */

export type ContractVersionStatus = 'vigente' | 'substituido' | 'encerrado' | 'renovado'
export type ContractMode = 'por_aluno' | 'valor_fechado'
export type PackageId = 'core' | 'gestao'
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
  plan_id: string
  /** Plano e recursos congelados no contrato (DIDAX-COM-004). */
  plan_name?: string
  modules?: string[]
  level_label?: string
  plan_version: number
  /** Alunos contratados (0 no valor fechado sem contagem). */
  students: number
  student_price_cents: number
  minimum_cents: number
  monthly_cents: number
  annual_cents: number
  upfront_discount_pct: number
  setup_fee_cents: number
  pilot_months: number
  pilot_discount_pct: number
  /** Responsável comercial e a comissão dele (DIDAX-COM-005 §8); renovação vem com 0. */
  sales_rep: string
  commission_pct: number
  commission_months: number
  /** Quem aprovou o desconto estratégico à vista. */
  discount_approved_by: string
  starts_on: string
  ends_on: string
  months: number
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
  /** alunos (ativos > contratados) | limite_professores | modulos. */
  field: 'alunos' | 'limite_professores' | 'modulos' | string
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
  /** Alunos ativos no cadastro da escola hoje. */
  active_students: number
  /** Quanto considerar no saldo da Anthropic para este contrato; null sem alunos. */
  ai_reserve: AIReserve | null
  today: string
}

/**
 * Reserva de IA na Anthropic de um contrato (DIDAX-COM-001 §4.1, uso pesado):
 * correção por aluno + planejamento por professor estimado, conforme o plano.
 */
export interface AIReserve {
  students: number
  teachers_estimated: number
  correction_cents: number
  planning_cents: number
  monthly_cents: number
  monthly_micro_usd: number
  term_micro_usd: number
  brl_per_usd_cents: number
}

/** PUT /schools/{id}/contract: só o que mudou. */
export interface ContractEditBody {
  version: number
  students?: number
  monthly_cents?: number
  ends_on?: string
  billing_day?: number
  notes?: string
  sales_rep?: string
  /** AAAA-MM. */
  effective_from: string
}

/**
 * Foto mensal dos alunos faturáveis (DIDAX-COM-005 §3.1): matrículas ativas
 * no primeiro passe do mês. Não muda o contrato sozinha: o operador aplica
 * (vale da competência seguinte) ou mantém.
 */
export interface BillableCount {
  id: string
  school_id: string
  period: string
  students: number
  contract_id: string
  contract_version: number
  contract_students: number
  taken_at: string
  /** Difere do contrato e ninguém decidiu. */
  pending: boolean
  decision: '' | 'aplicada' | 'mantida'
  decided_by: string
  decided_at: string | null
  decide_note: string
  applied_from: string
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
  students?: number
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

// --- Propostas e condições comerciais ------------------------------------

/**
 * Condições comerciais (GET|PUT /proposals/prices): implantação, desconto à
 * vista e piloto. Preço por aluno e mínimo vêm dos planos comerciais.
 */
export interface CommercialConditions {
  setup_fee_cents: number
  /** Desconto à vista padrão (DIDAX-COM-005: 5%). */
  upfront_discount_pct: number
  /** Desconto à vista estratégico, só com justificativa (até 8%). */
  strategic_discount_pct: number
  pilot_months: number
  pilot_discount_pct: number
  /** Comissão do responsável comercial: % do recebido nos primeiros meses. */
  commission_pct: number
  commission_months: number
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

/** Condições da proposta: o que se envia ao backend (campo extra dá 422). */
export interface ProposalTermsInput {
  mode: ContractMode
  package: PackageId | string
  /** Plano escolhido (DIDAX-COM-004): define preço por aluno e recursos. Vazio na proposta antiga. */
  plan_id?: string
  /** Planos da proposta: no máximo um principal e quantos adicionais quiser. */
  plan_ids?: string[]
  /** A proposta não cobra implantação. */
  no_setup_fee?: boolean
  /** Alunos (por aluno); 0 no valor fechado. */
  students: number
  /** Pagamento anual à vista: meses múltiplos de 12. */
  upfront: boolean
  /** Escola-piloto: não combina com à vista nem com valor fechado anual. */
  pilot: boolean
  fixed_cents: number
  fixed_period: FixedPeriod
  months: number
  valid_until: string
  notes: string
  /** À vista com o desconto estratégico no lugar do padrão; exige justificativa. */
  strategic_discount?: boolean
  discount_justification?: string
  /** Responsável comercial (recebe a comissão). */
  sales_rep?: string
}

/** Na resposta: preço do plano e condições copiados para a proposta. */
export interface ProposalTerms extends ProposalTermsInput {
  plan_id: string
  /** Nome e recursos do plano, congelados na proposta. */
  plan_name?: string
  plans?: { id: string; version: number; name: string; principal: boolean }[]
  /** Planos de valor fixo somados ao mensal por aluno. */
  addon_fixed_cents?: number
  modules?: string[]
  level_label?: string
  plan_version: number
  student_price_cents: number
  minimum_cents: number
  setup_fee_cents: number
  upfront_discount_pct: number
  pilot_months: number
  pilot_discount_pct: number
  discount_approved_by?: string
  commission_pct?: number
  commission_months?: number
}

export interface ProposalTotals {
  /** Alunos × preço por aluno (0 no valor fechado). */
  gross_cents: number
  /** O mínimo mensal do plano foi cobrado no lugar do bruto. */
  minimum_applied: boolean
  monthly_cents: number
  /** Valor por ano (à vista ou valor fechado anual); 0 nas demais formas. */
  annual_cents: number
  /** Desconto à vista em cada ano. */
  upfront_discount_cents: number
  pilot_months: number
  pilot_discount_cents: number
  /** Implantação cobrada (0 no piloto). */
  setup_fee_cents: number
  /** Vigência inteira: mensalidades − piloto + implantação. */
  total_cents: number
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
  terms: ProposalTermsInput
}

export interface RegisterContractBody {
  terms: Omit<ProposalTermsInput, 'valid_until'> & { valid_until?: string }
  starts_on: string
  billing_day: number
}

export interface ApplyProposalBody {
  version: number
  /** Escola já cadastrada. */
  school_id?: string
  /** Cliente ainda sem cadastro (lead): a escola nasce com este cadastro. */
  new_school?: SchoolProfileInput
  starts_on: string
  billing_day: number
}

// --- Câmbio -----------------------------------------------------------------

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


const enc = encodeURIComponent
/**
 * Franquia mensal de IA da escola (DIDAX-COM-003 §6): toda a IA, exceto o
 * Letramento, desconta dele; acabou, a IA da escola para. Só a Didax vê reais.
 */
export interface SchoolAIBudget {
  configured: boolean
  month: string
  monthly_cents: number
  extra_cents: number
  limit_cents: number
  spent_cents: number
  percent: number
  level: 'ok' | 'warn' | 'exhausted'
  resets_on: string
  projected_end_on?: string
  suggested_cents: number
  brl_per_usd_cents: number
  updated_at?: string
  updated_by?: string
}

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

  // Propostas e condições comerciais
  conditions: () => http.get<CommercialConditions>('/proposals/prices'),
  saveConditions: (body: Omit<CommercialConditions, 'updated_at'>) => http.put<CommercialConditions>('/proposals/prices', body),
  proposals: () => http.get<{ proposals: Proposal[] }>('/proposals').then((d) => d.proposals ?? []),
  proposal: (id: string) => http.get<Proposal>(proposal(id)),
  createProposal: (body: ProposalInput) => http.post<Proposal>('/proposals', body),
  updateProposal: (id: string, version: number, body: ProposalInput) => http.put<Proposal>(proposal(id), { ...body, version }),
  setProposalStatus: (id: string, version: number, status: ProposalStatus) => http.post<Proposal>(`${proposal(id)}/status`, { version, status }),
  duplicateProposal: (id: string) => http.post<Proposal>(`${proposal(id)}/duplicate`),
  deleteProposal: (id: string) => http.del<null>(proposal(id)),
  downloadProposalPDF: (id: string, number: number) => download(`${proposal(id)}/pdf`, `proposta-didax-${String(number).padStart(4, '0')}.pdf`),
  applyProposal: (id: string, body: ApplyProposalBody) => http.post<ContractView>(`${proposal(id)}/apply`, body),

  // Franquia mensal de IA da escola (DIDAX-COM-003 §6)
  aiBudget: (schoolId: string) => http.get<SchoolAIBudget>(`${school(schoolId)}/ai-budget`),
  setAIBudget: (schoolId: string, monthlyCents: number) => request<SchoolAIBudget>(`${school(schoolId)}/ai-budget`, { method: 'PUT', body: { monthly_cents: monthlyCents } }),
  releaseAIBudget: (schoolId: string, cents: number, note: string) => http.post<SchoolAIBudget>(`${school(schoolId)}/ai-budget/extra`, { cents, note }),

  // Alunos faturáveis (DIDAX-COM-005 §3.1)
  billableCounts: (schoolId: string) => http.get<{ counts: BillableCount[] }>(`${school(schoolId)}/billable-counts`).then((d) => d.counts ?? []),
  pendingBillableCounts: () => request<{ counts: BillableCount[] }>('/billable-counts', { query: { pending: 1 } }).then((d) => d.counts ?? []),
  decideBillableCount: (schoolId: string, period: string, body: { apply: boolean; note: string; version: number }) =>
    http.post<ContractView>(`${school(schoolId)}/billable-counts/${enc(period)}`, body),

  // Câmbio
  fxRates: () => http.get<FxRates>('/fx-rates'),
  addFxRate: (body: { brl_per_usd_cents: number; valid_from: string; note: string }) => http.post<FxRate>('/fx-rates', body),
}
