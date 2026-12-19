import { http } from '@/services/http'
import type { Dashboard, OpsSummary } from '../types'

/** Chamadas do Dashboard. A API não aceita período: as janelas são fixas. */
export const dashboardApi = {
  get: () => http.get<Partial<Dashboard>>('/dashboard'),
  /** Saúde da API nas últimas `hours` horas (permissão suporte). */
  opsSummary: (hours = 24) => http.get<OpsSummary>('/ops/summary', { hours }),
}
