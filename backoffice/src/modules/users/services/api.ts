import { http } from '@/services/http'
import type { ItemList, Page } from '@/types/api'
import type { ActivityData, SchoolOption, UserItem, UserSearchFilter } from '../types'

const enc = encodeURIComponent

/** Chamadas do módulo Usuários (§3.3). */
export const usersApi = {
  /** Busca global paginada no servidor. */
  search: (f: UserSearchFilter) => http.get<Page<UserItem>>('/users', { ...f }),
  schools: () => http.get<ItemList<SchoolOption>>('/schools').then((r) => (r.items ?? []).map((s) => ({ id: s.id, name: s.name }))),
  disable: (id: string) => http.post<{ id: string; status: string }>(`/users/${enc(id)}/disable`),
  enable: (id: string) => http.post<{ id: string; status: string }>(`/users/${enc(id)}/enable`),
  /** A Atividade da plataforma vem do painel: não há endpoint próprio. */
  activity: () => http.get<Partial<ActivityData>>('/dashboard'),
}
