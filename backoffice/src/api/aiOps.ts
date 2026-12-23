import type { AIReserve } from './contractOps'
import { download, http } from '@/services/http'

/**
 * Saldo pré-pago no provedor, uso justo, gasto do mês, catálogo, rotas e
 * preços dos modelos. Espelha o JSON de backoffice_ai_provider.go,
 * backoffice_fairuse.go, backoffice_aispend.go, backoffice_aicatalog.go e
 * backoffice_aiconfig.go. A credencial dos provedores nunca vem na resposta.
 */

// ------------------------------------------------- saldo no provedor --

/** Aporte ou conferência de saldo na conta da DIDAX com o provedor. */
export interface ProviderTopup {
  id: string
  kind: 'aporte' | 'conferencia'
  amount_micro_usd: number
  at: string
  note: string
  operator_id: string
}

/**
 * GET /ai/provider-balance: saldo pré-pago da DIDAX na Anthropic (conta da
 * DIDAX, não da escola). Estimado: comprado − gasto medido desde a última
 * conferência com o Console.
 */
export interface ProviderBalance {
  check: ProviderTopup | null
  purchased_after_check: boolean
  spent_calls: number
  spent_partial: number
  spent_unpriced: number
  topups: ProviderTopup[]
  purchased_micro_usd: number
  spent_micro_usd: number
  available_micro_usd: number
  spent_since: string
  /** Gasto médio por dia no ritmo recente. */
  daily_burn_micro_usd: number
  /** Dias de saldo no ritmo atual; -1 sem gasto. */
  days_left: number
  /** Reserva de IA dos contratos vigentes para o próximo mês. */
  reserve: ReserveSummary | null
  /** Quanto aportar para o disponível cobrir a reserva do mês (0 se cobre). */
  suggested_topup_micro_usd: number
}

export interface ReserveSummary {
  monthly_micro_usd: number
  monthly_cents: number
  /** Contratos vigentes sem alunos (valor fechado): sem estimativa. */
  unestimated: string[]
  schools: (AIReserve & { school_id: string; school_name: string; package: string })[]
}

/** GET|PUT /ai/reserve-params: parâmetros da reserva (DIDAX-COM-001 §4.1). */
export interface AIReserveParams {
  correction_per_student_cents: number
  /** Professor de uso alto por recurso de IA (DIDAX-COM-004): planejamento, avaliacoes, materiais, quiz_ao_vivo. */
  teacher_module_cents: Record<string, number>
  students_per_teacher: number
  updated_at?: string
  updated_by?: string
}

// ----------------------------------------------------------- uso justo --

export interface FairUsePerson {
  school_id: string
  school_name: string
  user_id: string
  name: string
  role: string
  calls: number
  unpriced: number
  cost_micro_usd: number
  over: boolean
  features: { feature: string; calls: number; cost_micro_usd: number }[]
}

export interface FairUseSchool {
  school_id: string
  school_name: string
  calls: number
  cost_micro_usd: number
  people: number
  over: number
}

/** GET /fair-use */
export interface FairUseReport {
  period: string
  current: boolean
  periods: string[]
  threshold_micro_usd: number
  cost_micro_usd: number
  calls: number
  people: FairUsePerson[]
  schools: FairUseSchool[]
}

// ------------------------------------------------------- gasto do mês --

export interface SpendLine {
  calls: number
  errors: number
  cost_micro_usd: number
  cost_cents: number
  unpriced: number
}

/** Escola no gasto do mês: custo de IA contra o valor mensal do contrato. */
export interface SpendSchool extends SpendLine {
  school_id: string
  school_name: string
  /** Valor mensal do contrato (0 sem contrato). */
  revenue_cents: number
  /** Custo de IA ÷ valor mensal do contrato, em %; 0 sem contrato. */
  share_pct: number
  top_feature: string
}

/** GET /ai/spend (só os campos que as telas usam). */
export interface AISpend {
  period: string
  current: boolean
  periods: string[]
  school_id: string
  school_name: string
  brl_per_usd_cents: number
  total: SpendLine
  revenue_cents: number
  projection_cents: number
  days_elapsed: number
  days_in_month: number
  schools: SpendSchool[]
}

/** DIDAX-COM-001 §8: alerta interno acima de 15% do contrato no mês. */
export const AI_SHARE_ALERT_PCT = 15
/** DIDAX-COM-001 §8: uso excepcional acima de 20% (2 meses seguidos: conversar com a coordenação). */
export const AI_SHARE_EXCEPTIONAL_PCT = 20

// ---------------------------------------------------- catálogo e preços --

export interface AIProvider {
  id: string
  name: string
  integrated: boolean
  active: boolean
  /** Nome da variável de ambiente; o valor nunca vem. */
  credential_env?: string
  credential_configured: boolean
}

export interface CatalogTask {
  task: string
  provider: string
  model: string
  /** O modelo vem do AI_MODEL do servidor. */
  default: boolean
  /** Provedor e modelo vêm da rota gravada no backoffice. */
  routed: boolean
}

/** GET /ai/catalog */
export interface AICatalog {
  providers: AIProvider[]
  default_model: string
  prices: { provider: string; model: string; tier?: string; unit: string; currency: string; input: number; output: number; cache_read: number; cache_write: number }[]
  prices_source: string
  tasks: CatalogTask[]
}

export type CatalogPrice = AICatalog['prices'][number]

/** Taxas em US$ por milhão de tokens. */
export interface PriceRates {
  input: number
  output: number
  cache_read: number
  cache_write: number
}

export interface ModelPrice {
  id: string
  provider: string
  model: string
  unit: string
  currency: string
  rates: PriceRates
  long_prompt_above?: number
  long_prompt?: PriceRates
  /** AAAA-MM-DD (Brasília). */
  valid_from: string
  note?: string
  created_at: string
  created_by: string
}

/** GET /ai/prices */
export interface PricesResponse {
  current: ModelPrice[]
  history: ModelPrice[]
  providers: string[]
  note: string
}

export interface NewPriceRequest {
  provider: string
  model: string
  rates: PriceRates
  long_prompt_above?: number
  long_prompt?: PriceRates
  valid_from: string
  note: string
}

export interface RouteAssignment {
  task: string
  provider: string
  model: string
}

export interface RouteTable {
  /** 0 = nada gravado: todas as funcionalidades no padrão. */
  version: number
  at?: string
  by?: string
  note?: string
  routes: RouteAssignment[]
}

export interface RouteTask {
  task: string
  default_provider: string
  default_model: string
  default_from_env: boolean
}

/** GET /ai/routes */
export interface RoutesResponse {
  current: RouteTable
  history: RouteTable[]
  tasks: RouteTask[]
  providers: string[]
  /** Modelos com preço vigente, por provedor configurado. */
  models: Record<string, string[]>
}

export const aiOpsApi = {
  providerBalance: () => http.get<ProviderBalance>('/ai/provider-balance'),
  addTopup: (amountUSD: number, note: string) => http.post<ProviderTopup>('/ai/provider-balance/topups', { amount_usd: amountUSD, note }),
  addBalanceCheck: (balanceUSD: number, note: string) => http.post<ProviderTopup>('/ai/provider-balance/checks', { balance_usd: balanceUSD, note }),
  reserveParams: () => http.get<AIReserveParams>('/ai/reserve-params'),
  saveReserveParams: (p: AIReserveParams) =>
    http.put<AIReserveParams>('/ai/reserve-params', {
      correction_per_student_cents: p.correction_per_student_cents,
      teacher_module_cents: p.teacher_module_cents,
      students_per_teacher: p.students_per_teacher,
    }),

  fairUse: (period?: string) => http.get<FairUseReport>('/fair-use', { period }),
  fairUseCsv: (period: string) => download('/fair-use.csv', `uso-de-ia-${period}.csv`, { period }),
  setFairUseThreshold: (usd: number) => http.put<FairUseReport>('/fair-use/threshold', { threshold_usd: usd }),

  spend: (q: { period?: string; school?: string } = {}) => http.get<AISpend>('/ai/spend', q),

  catalog: () => http.get<AICatalog>('/ai/catalog'),
  prices: () => http.get<PricesResponse>('/ai/prices'),
  addPrice: (req: NewPriceRequest) => http.post<ModelPrice>('/ai/prices', req),
  routes: () => http.get<RoutesResponse>('/ai/routes'),
  saveRoutes: (baseVersion: number, routes: RouteAssignment[], note: string) =>
    http.put<RouteTable>('/ai/routes', { base_version: baseVersion, routes, note }),
}
