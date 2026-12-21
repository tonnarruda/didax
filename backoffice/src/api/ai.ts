import { http } from '@/services/http'
import type { ItemList } from '@/types/api'

export interface UsageLine {
  key: string
  label: string
  extra?: string
  operations: number
  errors: number
  input_tokens: number
  output_tokens: number
  cost_micro_usd: number
  cost_cents: number
  avg_cost_cents: number
  success_rate: number
  features: number
}

export interface AIConsumption {
  from: string
  to: string
  brl_per_usd_cents: number
  total: UsageLine
  by_organization: UsageLine[]
  by_school: UsageLine[]
  by_teacher: UsageLine[]
  by_model: UsageLine[]
  by_feature: UsageLine[]
  by_day: UsageLine[]
  by_month: UsageLine[]
}

export type PolicyScope = 'global' | 'plano' | 'organizacao'

export const POLICY_SCOPE_LABELS: Record<PolicyScope, string> = {
  global: 'Cada escola',
  plano: 'Escolas do plano',
  organizacao: 'Organização (soma das escolas)',
}

export interface AIPolicy {
  id: string
  name: string
  scope: PolicyScope
  plan_id: string
  organization_id: string
  feature: string
  monthly_ops: number
  monthly_cents: number
  alert_percent: number
  active: boolean
  notes: string
  updated_at?: string
  updated_by?: string
}

export interface PolicyStatus {
  policy_id: string
  policy_name: string
  subject_type: 'escola' | 'organizacao'
  subject_id: string
  subject_name: string
  used_ops: number
  used_cents: number
  limit_ops: number
  limit_cents: number
  percent: number
  level: 'ok' | 'alerta' | 'excedido'
}

export const aiApi = {
  consumption: (q: { from?: string; to?: string; organization_id?: string; school_id?: string } = {}) => http.get<AIConsumption>('/ai/consumption', q),
  features: () => http.get<ItemList<{ key: string; label: string }>>('/ai/features'),
  policies: () => http.get<{ items: AIPolicy[]; status: PolicyStatus[] }>('/ai/policies'),
  createPolicy: (p: Omit<AIPolicy, 'id'>) => http.post<AIPolicy>('/ai/policies', p),
  updatePolicy: (id: string, p: Omit<AIPolicy, 'id'>) => http.put<AIPolicy>(`/ai/policies/${id}`, p),
  deletePolicy: (id: string) => http.del<null>(`/ai/policies/${id}`),
}
