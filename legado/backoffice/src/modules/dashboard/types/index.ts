/**
 * Formato de GET /v1/backoffice/dashboard (backend/internal/httpapi/dashboard.go,
 * dashboardResponse). Custos de IA vêm em micro-dólar (1e-6 US$) e são
 * estimados; valores de cobrança vêm em centavos de real.
 */
export interface AIFeatureUsage {
  feature: string
  count: number
  errors: number
  cost_micro_usd: number
  models: string[]
}

export interface AIModelUsage {
  model: string
  count: number
  errors: number
  cost_micro_usd: number
  unpriced: number
}

export interface AIDay {
  day: string
  count: number
  cost_micro_usd: number
}

export interface DashboardSchool {
  id: string
  name: string
  status: string
  students: number
  active: number
  pending: number
  activation_rate: number
  active_7d: number
  last_access?: string
  ai_7d: number
  ai_30d: number
  cost_month_micro_usd: number
  /** Receita mensal do contrato menos o custo de IA do mês; null sem contrato. */
  margin_month_cents: number | null
  cost_30d_micro_usd: number
}

export interface AttentionItem {
  school_id: string
  school_name: string
  kind: string
  detail: string
}

export interface BillingTotals {
  due_month_cents: number
  paid_month_cents: number
  overdue_cents: number
  forecast_cents: number
  contracts: number
}

export interface Dashboard {
  generated_at: string
  schools: number
  active_schools: number
  users: number
  active_users: number
  pending_users: number
  activation_rate: number
  active_7d: number
  ai_7d: number
  ai_30d: number
  cost_30d_micro_usd: number
  cost_7d_micro_usd: number
  cost_prev_7d_micro_usd: number
  month_start: string
  cost_month_micro_usd: number
  ai_month: number
  unpriced_30d: number
  ai_by_model: AIModelUsage[]
  ai_by_day: AIDay[]
  ai_by_feature: AIFeatureUsage[]
  per_school: DashboardSchool[]
  low_activation: DashboardSchool[]
  attention: AttentionItem[]
  billing: BillingTotals
}

/** GET /v1/backoffice/ops/summary (backend/internal/httpapi/ops.go). */
export interface OpsErrorGroup {
  fingerprint: string
  method: string
  route: string
  status: number
  code: string
  message: string
  count: number
  schools: number
  last_at: string
}

export interface OpsSummary {
  now: string
  started_at: string
  uptime_seconds: number
  version: string
  database: { ok: boolean; latency_ms: number; error: string }
  window_hours: number
  errors_total: number
  groups: OpsErrorGroup[]
  client_errors_total: number
}
