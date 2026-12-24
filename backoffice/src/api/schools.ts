import { http } from '@/services/http'
import type { ItemList } from '@/types/api'
import type { Address, Contact } from './organizations'

const enc = encodeURIComponent

export interface SchoolContractBrief {
  ends_on: string
  expired: boolean
  expiring: boolean
  monthly_cents: number
  overdue_cents: number
}

/** schoolResponse: GET /schools e /schools/{id}. */
export interface School {
  id: string
  /** Endereço da escola no app; ausente enquanto não há endereço por escola. */
  url?: string
  name: string
  legal_name: string
  cnpj: string
  address: Address
  contact: Contact
  status: 'active' | 'suspended'
  created_at: string
  users: number
  pending: number
  active: number
  disabled: number
  students: number
  classes: number
  modules: string[]
  teachers_active: number
  teachers_pending: number
  teacher_limit: number
  onboarding: 'aguardando_direcao' | 'estrutura' | 'aguardando_ia' | 'em_uso' | string
  stalled_days: number
  finance: 'em_dia' | 'em_atraso' | 'sem_contrato'
  contract: SchoolContractBrief | null
  organization_id: string
  organization_name: string
}

export interface SchoolProfileInput {
  id?: string
  name: string
  legal_name: string
  cnpj: string
  address: Address
  contact: Contact
  package?: string
  fluency?: boolean
  /** Recursos da escola nova (DIDAX-COM-004); com eles, package e fluency são ignorados. */
  modules?: string[]
  organization_id?: string
}

export const ONBOARDING_LABELS: Record<string, string> = {
  aguardando_direcao: 'Aguardando direção',
  estrutura: 'Montando turmas',
  aguardando_ia: 'Aguardando primeiro uso',
  em_uso: 'Em uso',
}

export const FINANCE_LABELS: Record<string, string> = {
  em_dia: 'Em dia',
  em_atraso: 'Em atraso',
  sem_contrato: 'Sem contrato',
}

export const schoolsApi = {
  list: () => http.get<ItemList<School>>('/schools').then((r) => r.items ?? []),
  get: (id: string) => http.get<School>(`/schools/${enc(id)}`),
  create: (body: SchoolProfileInput) => http.post<School>('/schools', body),
  update: (id: string, body: SchoolProfileInput) => http.patch<School>(`/schools/${enc(id)}`, body),
  suspend: (id: string) => http.post<School>(`/schools/${enc(id)}/suspend`),
  activate: (id: string) => http.post<School>(`/schools/${enc(id)}/activate`),
}
