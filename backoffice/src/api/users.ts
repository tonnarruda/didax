import { http } from '@/services/http'
import type { Page } from '@/types/api'

/** userSearchItem: GET /users (busca global, paginada no servidor). Nunca traz senha. */
export interface UserItem {
  id: string
  name: string
  email?: string
  username?: string
  role: string
  status: 'pending' | 'active' | 'disabled' | string
  school_id: string
  school_name: string
  created_at: string
  last_login_at: string | null
}

export interface UserSearch {
  /** Nome, e-mail ou usuário. */
  q?: string
  school_id?: string
  role?: string
  status?: string
  page?: number
  /** Máximo 100 (o servidor usa 25 fora do intervalo). */
  page_size?: number
}

export const USERS_MAX_PAGE = 100

export const usersApi = {
  search: (f: UserSearch) => http.get<Page<UserItem>>('/users', { ...f }),
  /** Todas as páginas do filtro, para exportar. Para no teto para não travar a tela. */
  async searchAll(f: Omit<UserSearch, 'page' | 'page_size'>, cap = 5000): Promise<UserItem[]> {
    const out: UserItem[] = []
    for (let page = 1; out.length < cap; page++) {
      const r = await usersApi.search({ ...f, page, page_size: USERS_MAX_PAGE })
      out.push(...(r.items ?? []))
      if (!r.items?.length || out.length >= r.total) break
    }
    return out.slice(0, cap)
  },
}
