import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

/** Monitoramento técnico (RF-010): ops.go e backoffice_aiquality.go. Só leitura. */

export interface ErrorGroup {
  fingerprint: string
  method: string
  route: string
  status: number
  code: string
  message: string
  count: number
  schools: number
  first_at: string
  last_at: string
  last_request_id: string
}

export interface ClientErrorGroup {
  method: string
  route: string
  status: number
  code: string
  count: number
  schools: number
  last_at: string
}

/** GET /ops/summary?hours= */
export interface OpsSummary {
  now: string
  started_at: string
  uptime_seconds: number
  version: string
  database: { ok: boolean; latency_ms: number; error?: string }
  window_hours: number
  errors_total: number
  groups: ErrorGroup[]
  dropped_events: number
  /** null quando o servidor não conta 4xx (diferente de "nenhum"). */
  client_errors: ClientErrorGroup[] | null
  client_errors_total: number
}

/** Ocorrência de um grupo (GET /ops/events). A tela ignora qualquer outro campo. */
export interface ErrorEvent {
  at: string
  request_id: string
  status: number
  code: string
  message: string
  cause_type: string
  cause_detail: string
  school_id: string
  school_name: string
  role: string
  stack: string
}

export interface AIQualityRow {
  feature: string
  calls_only: boolean
  generated: number
  published: number
  discarded: number
  /** Frações 0..1; null sem base. */
  approval: number | null
  edit_rate: number | null
  calls: number
  errors: number
  failure_rate: number | null
  avg_cost_micro_usd: number | null
}

/** GET /ai-quality?days= */
export interface AIQuality {
  days: number
  since: string
  rows: AIQualityRow[]
  total: AIQualityRow
}

export const opsApi = {
  summary: (hours: number) => http.get<OpsSummary>('/ops/summary', { hours }),
  events: (fingerprint: string, hours: number) => http.get<ItemList<ErrorEvent>>('/ops/events', { fingerprint, hours }).then((r) => r.items ?? []),
  aiQuality: (days: number) => http.get<AIQuality>('/ai-quality', { days }),
}
