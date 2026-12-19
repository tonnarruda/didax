import { http } from '@/services/http'
import type { ItemList } from '@/types/api'
import type { Role } from '@/types/auth'
import type { AdminOperator, AuditEntry, AuditFilters, CreateOperatorInput, CreateOperatorResult, FairUseSettings } from '../types'

/** Chamadas do módulo de administração (rotas em backoffice_admin.go e backoffice.go). */
export const administrationApi = {
  listOperators: () => http.get<ItemList<AdminOperator>>('/operators').then((r) => r.items ?? []),
  createOperator: (input: CreateOperatorInput) => http.post<CreateOperatorResult>('/operators', input),
  setRole: (id: string, role: Role) => http.patch<AdminOperator>(`/operators/${encodeURIComponent(id)}/role`, { role }),
  disable: (id: string) => http.post<AdminOperator>(`/operators/${encodeURIComponent(id)}/disable`),
  enable: (id: string) => http.post<AdminOperator>(`/operators/${encodeURIComponent(id)}/enable`),

  listAudit: (f: AuditFilters) =>
    http
      .get<ItemList<AuditEntry>>('/audit', { operator_id: f.operator_id, action: f.action, school_id: f.school_id, limit: f.limit })
      .then((r) => r.items ?? []),

  // Uso justo exige a permissão `financeiro` no backend (Super Admin tem).
  getFairUse: () => http.get<FairUseSettings>('/fair-use'),
  setFairUseThreshold: (thresholdUSD: number) => http.put<FairUseSettings>('/fair-use/threshold', { threshold_usd: thresholdUSD }),
}
