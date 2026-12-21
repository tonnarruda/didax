import { download, http } from '@/services/http'

/**
 * Créditos, pesos, calibração, uso justo, gasto do mês, catálogo, rotas e
 * preços dos modelos. Espelha o JSON de backoffice_credits.go,
 * backoffice_fairuse.go, backoffice_aispend.go, backoffice_aicatalog.go e
 * backoffice_aiconfig.go. A credencial dos provedores nunca vem na resposta.
 */

// ------------------------------------------------------------ créditos --

export interface CreditBalance {
  period: string
  /** "sombra" (só mede) ou "ativo" (bloqueia ao esgotar). */
  mode: string
  allowance: number
  used: number
  available: number
  blocked: boolean
}

export interface SchoolCreditLine {
  school_id: string
  school_name: string
  percent: number
  balance: CreditBalance
}

export interface ProviderTopup {
  id: string
  kind: 'aporte' | 'conferencia'
  amount_micro_usd: number
  at: string
  note: string
  operator_id: string
}

/** GET /credits */
export interface CreditsOverview {
  period: string
  schools: SchoolCreditLine[]
  above_80: SchoolCreditLine[]
  anthropic: {
    check: ProviderTopup | null
    purchased_after_check: boolean
    spent_calls: number
    spent_partial: boolean
    spent_unpriced: number
    topups: ProviderTopup[]
    purchased_micro_usd: number
    spent_micro_usd: number
    available_micro_usd: number
    committed_unspent_micro_usd: number
    below_committed: boolean
    suggested_topup_micro_usd: number
    spent_since: string
    micro_usd_per_credit: number
  }
}

export interface WeightTable {
  version: string
  weights: Record<string, number>
  at: string | null
  operator_id: string
  note: string
  /** Tabela padrão do código, nunca gravada. */
  default: boolean
}

/** GET /credits/weights */
export interface WeightsResponse {
  current: WeightTable
  history: WeightTable[]
  max_weight: number
}

export type CalibrationFlag = '' | 'prejuizo' | 'folga' | 'sem_cobranca'

export interface CalibrationFeature {
  feature: string
  weight: number
  credits: number
  calls: number
  cost_micro_usd: number
  error_cost_micro_usd: number
  micro_usd_per_credit: number
  flag: CalibrationFlag
  uses: number
  suggested: number
  basis: string
}

/** GET /credits/calibration */
export interface CalibrationReport {
  features: CalibrationFeature[]
  reference_micro_usd_per_credit: number
  max_weight: number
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

/** GET /ai/spend (só os campos que a tela usa). */
export interface AISpend {
  period: string
  current: boolean
  school_id: string
  school_name: string
  brl_per_usd_cents: number
  total: { calls: number; errors: number; cost_micro_usd: number; cost_cents: number }
  projection_cents: number
  days_elapsed: number
  days_in_month: number
}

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
  credits: () => http.get<CreditsOverview>('/credits'),
  calibration: (months?: number) => http.get<CalibrationReport>('/credits/calibration', { months }),
  weights: () => http.get<WeightsResponse>('/credits/weights'),
  saveWeights: (baseVersion: string, weights: Record<string, number>, note: string) =>
    http.post<WeightTable>('/credits/weights', { base_version: baseVersion, weights, note }),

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
