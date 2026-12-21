import { http } from '@/services/http'
import type { ItemList } from '@/types/api'
import type { Role } from '@/types/auth'

const enc = encodeURIComponent

export type OperatorStatus = 'active' | 'disabled'

export const OPERATOR_STATUS_LABELS: Record<OperatorStatus, string> = {
  active: 'Ativo',
  disabled: 'Desativado',
}

/** Administrador como GET /operators devolve (adminOperatorResponse em backoffice_admin.go). */
export interface AdminOperator {
  id: string
  email: string
  name: string
  role: Role
  status: OperatorStatus
  created_at: string
  last_login_at: string | null
}

export interface OperatorInput {
  email: string
  name: string
  role: Role
}

/** POST /operators: a senha provisória vem só nesta resposta, uma vez. */
export interface CreatedOperator {
  operator: AdminOperator
  temporary_password: string
}

/**
 * Administradores do backoffice (permissão `administradores`). O backend
 * recusa desativar a própria conta e tirar o último Super Admin ativo (409).
 */
export const operatorsApi = {
  list: () => http.get<ItemList<AdminOperator>>('/operators').then((r) => r.items ?? []),
  create: (input: OperatorInput) => http.post<CreatedOperator>('/operators', input),
  setRole: (id: string, role: Role) => http.patch<AdminOperator>(`/operators/${enc(id)}/role`, { role }),
  disable: (id: string) => http.post<AdminOperator>(`/operators/${enc(id)}/disable`),
  enable: (id: string) => http.post<AdminOperator>(`/operators/${enc(id)}/enable`),
}
