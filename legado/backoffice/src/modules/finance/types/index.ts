// Tipos do módulo Financeiro e Custos. Espelham o JSON do backend Go
// (httpapi/backoffice_aispend.go, backoffice_credits.go, backoffice_fairuse.go,
// backoffice_contracts.go). Valores em dinheiro: centavos de real (`*_cents`)
// ou micro-dólares (`*_micro_usd`, 1e-6 US$).

/** Recorte de gasto de IA (SpendLine no backend). */
export interface SpendLine {
  calls: number
  errors: number
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  cost_micro_usd: number
  cost_cents: number
  error_cost_micro_usd: number
  error_cost_cents: number
  /** Chamadas de modelo fora da tabela de preços: custo não somado. */
  unpriced: number
  refunds: number
  refunded_credits: number
}

export interface FeatureSpend extends SpendLine {
  feature: string
}

export interface ModelSpend extends SpendLine {
  model: string
  cache_saving_micro_usd: number
  cache_saving_cents: number
}

export interface SchoolSpend extends SpendLine {
  school_id: string
  school_name: string
  /** Valor mensal do contrato vigente; 0 sem contrato. */
  revenue_cents: number
  brl_per_usd_cents: number
  top_feature: string
}

export interface DaySpend {
  day: string
  calls: number
  cost_cents: number
}

/** GET /ai/spend */
export interface AISpend {
  period: string
  current: boolean
  periods: string[]
  school_id: string
  school_name: string
  /** Câmbio da tabela de preços comerciais (o das escolas sem contrato). */
  brl_per_usd_cents: number
  total: SpendLine
  revenue_cents: number
  projection_cents: number
  days_elapsed: number
  days_in_month: number
  features: FeatureSpend[]
  models: ModelSpend[]
  schools: SchoolSpend[]
  days: DaySpend[]
}

export interface Topup {
  id: string
  kind: 'aporte' | 'conferencia'
  amount_micro_usd: number
  at: string
  note: string
  operator_id: string
}

export interface AnthropicBalance {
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
  /** Quanto aportar para o disponível cobrir o comprometido do mês (µUS$); 0 quando cobre. */
  suggested_topup_micro_usd: number
  spent_since: string
  micro_usd_per_credit: number
}

/** GET /credits (só a parte usada aqui). */
export interface CreditsOverview {
  period: string
  anthropic: AnthropicBalance
}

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

export interface BillingCharge {
  id: string
  contract_id: string
  contract_version: number
  period: string
  amount_cents: number
  adjusted_cents: number
  paid_cents: number
  balance_cents: number
  due_on: string
  status: string
  partial: boolean
  moved: boolean
  previous_price: boolean
  cancelled_on: string
  cancel_reason: string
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

/** GET /billing */
export interface Billing {
  items: BillingCharge[]
  totals: BillingTotals
}

/** Cotação do cadastro de câmbio (GET/POST /fx-rates). */
export interface FxRate {
  id: string
  brl_per_usd_cents: number
  /** AAAA-MM-DD */
  valid_from: string
  /** Último dia em que valeu; ausente na vigente e nas agendadas. */
  valid_to?: string
  /** Outra cotação para o mesmo dia a substituiu antes de valer. */
  superseded?: boolean
  note?: string
  created_at: string
  created_by: string
}

export interface FxRates {
  current: FxRate | null
  items: FxRate[]
}
