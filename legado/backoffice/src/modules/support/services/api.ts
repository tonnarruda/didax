import { http } from '@/services/http'
import type { ItemList } from '@/types/api'
import type { AIQuality, ErrorEvent, OpsSummary } from '../types'

/** Chamadas do módulo de suporte (ops.go e backoffice_aiquality.go). Só leitura. */
export const supportApi = {
  summary: (hours: number) => http.get<OpsSummary>('/ops/summary', { hours }),
  events: (fingerprint: string, hours: number) =>
    http.get<ItemList<ErrorEvent>>('/ops/events', { fingerprint, hours }).then((r) => (r.items ?? []).map(pickEvent)),
  aiQuality: (days: number) => http.get<AIQuality>('/ai-quality', { days }),
}

/** Lista branca de campos: o que mais vier da API não chega à tela. */
function pickEvent(e: ErrorEvent): ErrorEvent {
  return {
    at: e.at,
    request_id: e.request_id ?? '',
    status: e.status,
    code: e.code ?? '',
    message: e.message ?? '',
    cause_type: e.cause_type ?? '',
    cause_detail: e.cause_detail ?? '',
    school_id: e.school_id ?? '',
    school_name: e.school_name ?? '',
    role: e.role ?? '',
    stack: e.stack ?? '',
  }
}
