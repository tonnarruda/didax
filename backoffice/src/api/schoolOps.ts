import { download, http } from '@/services/http'
import type { ItemList } from '@/types/api'

/**
 * Operação de uma escola no backoffice: pessoas, convites, turmas, histórico,
 * módulos, limite de professores, Letramento, créditos de IA e contrato.
 * Rotas em backend/internal/httpapi/backoffice*.go.
 */

const enc = encodeURIComponent

export type UserStatus = 'pending' | 'active' | 'disabled'

/** userViewResponse: GET /schools/{id}/users. Nunca traz senha. */
export interface SchoolUser {
  id: string
  name: string
  role: string
  login: string
  email?: string
  username?: string
  status: UserStatus | string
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

/** classViewResponse: GET /schools/{id}/classes. */
export interface SchoolClass {
  id: string
  name: string
  grade?: string
  subject?: string
  owner_name: string
  students: number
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
  request_id?: string
}

export interface HistoryFilter {
  group?: string
  days?: number
}

/** boModulesJSON: GET/PATCH /schools/{id}/modules e PATCH .../teacher-limit. */
export interface SchoolModules {
  school_id: string
  modules: string[]
  version: number
  hidden: { materials: number; quizzes: number; open_live_sessions: number; guardian_links: number; literacy_activities: number }
  packages: Record<string, string[]>
  cache_seconds: number
  teacher_limit: number
  teachers_active: number
  teachers_pending: number
}

/** letramentoViewJSON: GET /schools/{id}/letramento. */
export interface LetramentoView {
  enabled: boolean
  limit: number
  chosen: number
  over_limit: boolean
  teachers: { id: string; name: string; email: string; pending: boolean; portuguese: boolean; chosen: boolean }[]
  writing_enabled: boolean
}

export type CreditsMode = 'sombra' | 'ativo'

export interface CreditGrant {
  id: string
  credits: number
  remaining: number
  reason: string
  note: string
  operator_id: string
  created_at: string
  expires_at: string
  usable: boolean
}

export interface CreditEntry {
  id: string
  at: string
  kind: string
  user_id: string
  user_name: string
  feature: string
  credits: number
  source: string
  reason: string
  note: string
  operator_id: string
}

/** GET /schools/{id}/credits. */
export interface SchoolCredits {
  balance: { period: string; mode: string; allowance: number; used: number; available: number; blocked: boolean }
  by_user: { user_id: string; name: string; credits: number }[]
  by_feature: { feature: string; credits: number }[]
  grants: CreditGrant[]
  entries: CreditEntry[]
  packages: Record<string, number>
  margin: { revenue_cents: number; cost_micro_usd: number; cost_cents: number; margin_cents: number; brl_per_usd_cents: number } | null
}

/** GET /schools/{id}/credits/statement?period=AAAA-MM. */
export interface SchoolStatement {
  school: { id: string; name: string; credits_mode: string }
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
  entries: CreditEntry[]
}

export interface GrantInput {
  /** P, M ou G; vazio usa `credits`. */
  package?: string
  credits?: number
  reason: string
  note: string
}

/** contractJSON (parcial): versão vigente do contrato da escola. */
export interface SchoolContractVersion {
  id: string
  version: number
  status: string
  package: string
  fluency: boolean
  teachers: number
  monthly_cents: number
  annual_cents: number
  starts_on: string
  ends_on: string
  billing_day: number
  months: number
  franchise: number
  brl_per_usd_cents: number
  /** Custo de IA de referência da franquia (teto reservado), em µUS$. */
  ai_reference_monthly_micro_usd: number
  ai_reference_total_micro_usd: number
  ai_reference_per_credit_micro_usd: number
}

/** contractViewJSON (parcial): GET /schools/{id}/contract. */
export interface SchoolContractView {
  school_id: string
  current: SchoolContractVersion | null
  versions: SchoolContractVersion[]
  summary: { contracted_cents: number; received_cents: number; to_receive_cents: number; overdue_cents: number }
  finance: string
  expired: boolean
  expiring: boolean
}

export const schoolOpsApi = {
  users: (id: string) => http.get<ItemList<SchoolUser>>(`/schools/${enc(id)}/users`).then((r) => r.items ?? []),
  addUser: (id: string, body: AddUserInput) => http.post<InviteLink>(`/schools/${enc(id)}/users`, body),
  invite: (userId: string) => http.post<InviteLink>(`/users/${enc(userId)}/invite`),
  disableUser: (userId: string) => http.post<{ id: string; status: string }>(`/users/${enc(userId)}/disable`),
  enableUser: (userId: string) => http.post<{ id: string; status: string }>(`/users/${enc(userId)}/enable`),

  classes: (id: string) => http.get<ItemList<SchoolClass>>(`/schools/${enc(id)}/classes`).then((r) => r.items ?? []),
  history: (id: string, f: HistoryFilter = {}) =>
    http.get<ItemList<HistoryEntry>>(`/schools/${enc(id)}/history`, { group: f.group, days: f.days }).then((r) => r.items ?? []),

  modules: (id: string) => http.get<SchoolModules>(`/schools/${enc(id)}/modules`),
  /** Lista completa (nunca delta) com a versão lida: conflito vira 409. */
  setModules: (id: string, modules: string[], version: number) => http.patch<SchoolModules>(`/schools/${enc(id)}/modules`, { modules, version }),
  /** 0 = sem limite. */
  setTeacherLimit: (id: string, teacherLimit: number) => http.patch<SchoolModules>(`/schools/${enc(id)}/teacher-limit`, { teacher_limit: teacherLimit }),

  letramento: (id: string) => http.get<LetramentoView>(`/schools/${enc(id)}/letramento`),
  /** 0 = todos os professores. */
  setFluencyLimit: (id: string, limit: number) => http.patch<LetramentoView>(`/schools/${enc(id)}/letramento/limit`, { fluency_limit: limit }),
  setLetramentoTeachers: (id: string, teacherIds: string[]) => http.put<LetramentoView>(`/schools/${enc(id)}/letramento/teachers`, { teacher_ids: teacherIds }),
  setLiteracyWriting: (id: string, enabled: boolean) => http.patch<LetramentoView>(`/schools/${enc(id)}/letramento/writing`, { enabled }),

  credits: (id: string) => http.get<SchoolCredits>(`/schools/${enc(id)}/credits`),
  setCredits: (id: string, creditsMonthly: number, creditsMode: CreditsMode) =>
    http.patch<{ credits_monthly: number; credits_mode: CreditsMode }>(`/schools/${enc(id)}/credits`, { credits_monthly: creditsMonthly, credits_mode: creditsMode }),
  grant: (id: string, g: GrantInput) => http.post<CreditGrant>(`/schools/${enc(id)}/credits/grants`, g),
  adjust: (id: string, grantId: string, credits: number, note: string) =>
    http.post<CreditGrant>(`/schools/${enc(id)}/credits/grants/${enc(grantId)}/adjust`, { credits, note }),
  statement: (id: string, period?: string) => http.get<SchoolStatement>(`/schools/${enc(id)}/credits/statement`, { period }),
  statementPDF: (id: string, period: string) => download(`/schools/${enc(id)}/credits/statement/pdf`, `extrato-${id}-${period}.pdf`, { period }),

  contract: (id: string) => http.get<SchoolContractView>(`/schools/${enc(id)}/contract`),
}
