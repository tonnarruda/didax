import { http } from '@/services/http'
import type { ItemList } from '@/types/api'
import type {
  AddUserInput,
  ContractView,
  HistoryEntry,
  InviteLink,
  School,
  SchoolCredits,
  CreditsMode,
  SchoolProfileInput,
  SchoolStatement,
  SchoolUser,
} from '../types'

const enc = encodeURIComponent

/** Chamadas tipadas do módulo Escolas (§3.2). */
export const schoolsApi = {
  list: () => http.get<ItemList<School>>('/schools').then((r) => r.items ?? []),
  get: (id: string) => http.get<School>(`/schools/${enc(id)}`),
  create: (body: SchoolProfileInput) => http.post<School>('/schools', body),
  update: (id: string, body: SchoolProfileInput) => http.patch<School>(`/schools/${enc(id)}`, body),
  suspend: (id: string) => http.post<School>(`/schools/${enc(id)}/suspend`),
  activate: (id: string) => http.post<School>(`/schools/${enc(id)}/activate`),
  setTeacherLimit: (id: string, teacherLimit: number) => http.patch<unknown>(`/schools/${enc(id)}/teacher-limit`, { teacher_limit: teacherLimit }),

  users: (id: string) => http.get<ItemList<SchoolUser>>(`/schools/${enc(id)}/users`).then((r) => r.items ?? []),
  addUser: (id: string, body: AddUserInput) => http.post<InviteLink>(`/schools/${enc(id)}/users`, body),
  invite: (userId: string) => http.post<InviteLink>(`/users/${enc(userId)}/invite`),
  disableUser: (userId: string) => http.post<{ id: string; status: string }>(`/users/${enc(userId)}/disable`),
  enableUser: (userId: string) => http.post<{ id: string; status: string }>(`/users/${enc(userId)}/enable`),

  contract: (id: string) => http.get<ContractView>(`/schools/${enc(id)}/contract`),
  credits: (id: string) => http.get<SchoolCredits>(`/schools/${enc(id)}/credits`),
  /** Franquia mensal e modo (sombra: registra; ativo: bloqueia sem saldo). Auditado. */
  setCredits: (id: string, creditsMonthly: number, creditsMode: CreditsMode) =>
    http.patch<{ credits_monthly: number; credits_mode: CreditsMode }>(`/schools/${enc(id)}/credits`, {
      credits_monthly: creditsMonthly,
      credits_mode: creditsMode,
    }),
  statement: (id: string, period?: string) => http.get<SchoolStatement>(`/schools/${enc(id)}/credits/statement`, { period }),
  history: (id: string, filter: { group?: string; days?: number }) =>
    http.get<ItemList<HistoryEntry>>(`/schools/${enc(id)}/history`, filter).then((r) => r.items ?? []),
}
