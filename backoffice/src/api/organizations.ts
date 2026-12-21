import { http } from '@/services/http'
import type { ItemList } from '@/types/api'
import type { AuditItem } from './audit'

export type OrgStatus = 'prospect' | 'onboarding' | 'active' | 'suspended' | 'canceled'

export const ORG_STATUS_LABELS: Record<OrgStatus, string> = {
  prospect: 'Prospect',
  onboarding: 'Em implantação',
  active: 'Ativa',
  suspended: 'Suspensa',
  canceled: 'Encerrada',
}

/** Transições permitidas (espelha organization.CanMove). */
export const ORG_TRANSITIONS: Record<OrgStatus, OrgStatus[]> = {
  prospect: ['onboarding', 'active', 'canceled'],
  onboarding: ['active', 'suspended', 'canceled'],
  active: ['suspended', 'canceled'],
  suspended: ['active', 'canceled'],
  canceled: ['onboarding'],
}

export interface Address {
  cep: string
  street: string
  number: string
  complement: string
  district: string
  city: string
  uf: string
}

export interface Contact {
  name: string
  email: string
  phone: string
}

export interface OrgProfile {
  name: string
  legal_name: string
  cnpj: string
  email: string
  phone: string
  address: Address
  commercial_contact: Contact
  admin_contact: Contact
  notes: string
}

export interface OrgSchool {
  id: string
  name: string
  status: 'active' | 'suspended'
  students: number
  teachers: number
  linked_at: string
}

export interface Organization extends OrgProfile {
  id: string
  status: OrgStatus
  created_at: string
  updated_at: string
  schools: OrgSchool[]
  schools_active: number
  schools_suspended: number
  teachers: number
  students: number
  monthly_cents: number
  overdue_cents: number
  contract_ends_on: string
  expiring: boolean
  finance: 'em_dia' | 'em_atraso' | 'sem_contrato'
}

export interface OrgLink {
  organization_id: string
  organization_name: string
  started_at: string
  ended_at?: string
  by: string
  reason?: string
}

export const emptyAddress = (): Address => ({ cep: '', street: '', number: '', complement: '', district: '', city: '', uf: '' })
export const emptyContact = (): Contact => ({ name: '', email: '', phone: '' })
export const emptyOrgProfile = (): OrgProfile => ({
  name: '', legal_name: '', cnpj: '', email: '', phone: '', address: emptyAddress(),
  commercial_contact: emptyContact(), admin_contact: emptyContact(), notes: '',
})

export const organizationsApi = {
  list: () => http.get<ItemList<Organization>>('/organizations'),
  get: (id: string) => http.get<Organization>(`/organizations/${id}`),
  create: (p: OrgProfile & { status?: OrgStatus }) => http.post<Organization>('/organizations', p),
  update: (id: string, p: OrgProfile) => http.patch<Organization>(`/organizations/${id}`, p),
  remove: (id: string) => http.del<null>(`/organizations/${id}`),
  setStatus: (id: string, status: OrgStatus, reason: string) => http.post<Organization>(`/organizations/${id}/status`, { status, reason }),
  history: (id: string) => http.get<ItemList<AuditItem>>(`/organizations/${id}/history`),
  transferSchool: (schoolId: string, organizationId: string, reason: string) =>
    http.post<ItemList<OrgLink>>(`/schools/${schoolId}/transfer`, { organization_id: organizationId, reason }),
  schoolLinks: (schoolId: string) => http.get<ItemList<OrgLink>>(`/schools/${schoolId}/organizations`),
}
