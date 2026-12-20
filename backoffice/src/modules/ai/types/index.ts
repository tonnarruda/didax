// Tipos do módulo Inteligência Artificial. Espelham o JSON do backend Go
// (httpapi/backoffice_aicatalog.go, backoffice_aiconfig.go, backoffice_credits.go, dashboard.go).

export interface AIProvider {
  id: string
  name: string
  /** O backend sabe chamar este provedor. */
  integrated: boolean
  active: boolean
  /** Nome da variável de ambiente da credencial; o valor nunca vem. */
  credential_env?: string
  credential_configured: boolean
}

/** Preço como o catálogo (GET /ai/catalog) devolve: só os vigentes, achatados. */
export interface CatalogPrice {
  provider: string
  model: string
  tier?: string
  unit: string
  currency: string
  input: number
  output: number
  cache_read: number
  cache_write: number
}

export interface TaskModel {
  task: string
  provider: string
  model: string
  /** true quando o modelo vem do padrão global (AI_MODEL). */
  default: boolean
  /** true quando provedor e modelo vêm da rota gravada no backoffice. */
  routed?: boolean
}

/** GET /ai/catalog */
export interface AICatalog {
  providers: AIProvider[]
  default_model: string
  prices: CatalogPrice[]
  prices_source: string
  tasks: TaskModel[]
}

export interface Tokens {
  input: number
  output: number
  cache_read: number
  cache_write: number
}

export interface ModelUsage {
  model: string
  count: number
  errors: number
  tokens: Tokens
  cost_micro_usd: number
  unpriced: number
}

export interface FeatureUsage {
  feature: string
  count: number
  errors: number
  cost_micro_usd: number
  models: string[]
}

/** GET /dashboard (só os campos de IA, últimos 30 dias). */
export interface AIDashboard {
  generated_at: string
  ai_7d: number
  ai_30d: number
  cost_30d_micro_usd: number
  unpriced_30d: number
  ai_by_model: ModelUsage[]
  ai_by_feature: FeatureUsage[]
  ai_by_day: { day: string; count: number; cost_micro_usd: number }[]
}

export interface WeightTable {
  version: string
  weights: Record<string, number>
  at: string | null
  operator_id: string
  note: string
  /** true: tabela padrão do código, nunca gravada. */
  default: boolean
}

/** GET /credits/weights */
export interface WeightsResponse {
  current: WeightTable
  history: WeightTable[]
  max_weight: number
}

export interface CalibrationFeature {
  feature: string
  weight: number
  credits: number
  calls: number
  cost_micro_usd: number
  error_cost_micro_usd: number
  micro_usd_per_credit: number
  flag: '' | 'prejuizo' | 'folga' | 'sem_cobranca'
  uses: number
  suggested: number
  basis: 'custo_por_uso' | 'custo_por_chamada' | 'sem_uso'
}

/** GET /credits/calibration */
export interface CalibrationReport {
  features: CalibrationFeature[]
  reference_micro_usd_per_credit: number
  max_weight: number
}

// ---- Configuração multi-provedor (DIDAX-RF-001) ----

/** Taxas em US$ por milhão de tokens. */
export interface PriceRates {
  input: number
  output: number
  cache_read: number
  cache_write: number
}

/** Uma versão de preço de um modelo, com início de vigência. */
export interface ModelPrice {
  id: string
  provider: string
  model: string
  unit: string
  currency: string
  rates: PriceRates
  /** Limite (tokens de entrada) acima do qual vale a faixa longa. */
  long_prompt_above?: number
  long_prompt?: PriceRates
  /** AAAA-MM-DD, horário de Brasília. */
  valid_from: string
  note?: string
  created_at: string
  created_by: string
}

/** GET /ai/prices */
export interface PricesResponse {
  current: ModelPrice[]
  history: ModelPrice[]
  /** Provedores configurados no servidor. */
  providers: string[]
  note: string
}

/** POST /ai/prices */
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

/** Uma versão da tabela de rotas (funcionalidade → provedor e modelo). */
export interface RouteTable {
  /** 0 = nada gravado ainda: todas as funcionalidades no padrão. */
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
  /** true: o padrão vem do AI_MODEL do servidor, não do prompt. */
  default_from_env: boolean
}

/** GET /ai/routes */
export interface RoutesResponse {
  current: RouteTable
  history: RouteTable[]
  tasks: RouteTask[]
  providers: string[]
  /** Modelos com preço vigente, por provedor. */
  models: Record<string, string[]>
}
