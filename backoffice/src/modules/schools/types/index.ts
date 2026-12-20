/** Formatos da API do backoffice para escolas (backend/internal/httpapi/backoffice*.go). */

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

export interface SchoolContractBrief {
  ends_on: string
  expired: boolean
  expiring: boolean
  monthly_cents: number
  overdue_cents: number
}

/** schoolResponse: GET /schools, GET/PATCH /schools/{id}. */
export interface School {
  id: string
  name: string
  legal_name: string
  cnpj: string
  address: Address
  contact: Contact
  status: 'active' | 'suspended' | string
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
  onboarding: string
  stalled_days: number
  finance: string
  contract: SchoolContractBrief | null
}

/** Corpo de POST /schools e PATCH /schools/{id} (schoolProfileRequest). */
export interface SchoolProfileInput {
  id?: string
  name: string
  legal_name: string
  cnpj: string
  address: Address
  contact: Contact
  package?: string
  fluency?: boolean
}

/** userViewResponse: GET /schools/{id}/users. Nunca traz senha. */
export interface SchoolUser {
  id: string
  name: string
  role: string
  login: string
  email?: string
  username?: string
  status: 'pending' | 'active' | 'disabled' | string
  classes: { id: string; name: string; subject?: string }[]
  created_at: string
}

/** inviteLinkResponse: POST /schools/{id}/users e POST /users/{id}/invite. */
export interface InviteLink {
  login: string
  username?: string
  name: string
  link: string
  expires_at: string
}

export interface AddUserInput {
  role: string
  name: string
  email: string
}

export interface Contract {
  id: string
  school_id: string
  proposal_id: string
  version: number
  status: string
  mode: string
  package: string
  fluency: boolean
  letramento_teachers: number
  teachers: number
  credits_per_teacher: number
  franchise: number
  monthly_cents: number
  annual_cents: number
  brl_per_usd_cents: number
  starts_on: string
  ends_on: string
  billing_day: number
  notes: string
  ended_on: string
  end_reason: string
  renewed_from: string
  created_by: string
  created_at: string
}

export interface Charge {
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
}

export interface LedgerEntry {
  id: string
  kind: string
  paid_on: string
  amount_cents: number
  note: string
  charge_id: string
  reversed: boolean
  created_by: string
  created_at: string
}

/** contractViewJSON: GET /schools/{id}/contract (permissão comercial). */
export interface ContractView {
  school_id: string
  current: Contract | null
  versions: Contract[]
  charges: Charge[]
  entries: LedgerEntry[]
  summary: { contracted_cents: number; received_cents: number; to_receive_cents: number; overdue_cents: number }
  finance: string
  expired: boolean
  expiring: boolean
  divergences: { field: string; contract: string; school: string }[]
  credits_monthly: number
  today: string
}

/** GET /schools/{id}/credits (permissão financeiro). */
/** Modo de créditos da escola (backend: school.CreditsMode). */
export type CreditsMode = 'sombra' | 'ativo'

export interface SchoolCredits {
  balance: { period: string; mode: string; allowance: number; used: number; available: number; blocked: boolean }
  by_user: { user_id: string; name: string; credits: number }[]
  by_feature: { feature: string; credits: number }[]
  grants: { id: string; credits: number; remaining: number; reason: string; note: string; created_at: string; expires_at: string; usable: boolean }[]
  /** Margem da IA no mês; null sem contrato vigente. */
  margin: { revenue_cents: number; cost_micro_usd: number; cost_cents: number; margin_cents: number; brl_per_usd_cents: number } | null
}

/** GET /schools/{id}/credits/statement?period=AAAA-MM. */
export interface SchoolStatement {
  period: string
  current: boolean
  periods: string[]
  summary: {
    allowance: number
    used: number
    uses: number
    from_allowance: number
    from_packages: number
    overage: number
    refunded: number
    granted: number
    adjusted: number
  }
  by_user: { user_id: string; name: string; role: string; credits: number; uses: number }[]
  by_feature: { feature: string; credits: number; uses: number }[]
}

/** historyEntryJSON: GET /schools/{id}/history. */
export interface HistoryEntry {
  id: string
  at: string
  actor_name: string
  actor_role: string
  action: string
  class_ids: string[]
  target: string
  target_label: string
  changes: { field: string; before: string; after: string }[]
  reason?: string
  origin: string
}
