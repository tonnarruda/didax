/** Item da busca global (GET /v1/backoffice/users, backend httpapi/backoffice_admin.go). Sem senha nem hash. */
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

export interface UserSearchFilter {
  q: string
  school_id: string
  role: string
  status: string
  page: number
  page_size: number
}

/** Só o que a busca precisa de uma escola (GET /schools). */
export interface SchoolOption {
  id: string
  name: string
}

/** Parte de GET /dashboard usada na Atividade da plataforma. */
export interface ActivitySchool {
  id: string
  name: string
  status: string
  active: number
  pending: number
  activation_rate: number
  active_7d: number
  last_access?: string
  ai_7d: number
  ai_30d: number
}

export interface ActivityFeature {
  feature: string
  count: number
  errors: number
}

export interface ExpiringInvite {
  user_id: string
  name: string
  login: string
  role: string
  school_id: string
  school_name: string
  expires_at: string
}

export interface ActivityData {
  generated_at: string
  active_7d: number
  ai_7d: number
  ai_30d: number
  ai_by_day: { day: string; count: number }[]
  ai_by_feature: ActivityFeature[]
  per_school: ActivitySchool[]
  expiring_invites: ExpiringInvite[]
}
