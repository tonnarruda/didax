// Tipos do módulo Inteligência Artificial. Espelham o JSON do backend Go
// (httpapi/backoffice_aicatalog.go, backoffice_credits.go, dashboard.go).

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

export interface ModelPrice {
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
}

/** GET /ai/catalog */
export interface AICatalog {
  providers: AIProvider[]
  default_model: string
  prices: ModelPrice[]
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
