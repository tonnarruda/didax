import { ACTIVITY_THROTTLE_MS, getSession, setSession, shouldRefresh } from '@/auth/session'
import type { Operator, Session } from '@/types/auth'
import { ApiError } from './errors'

/**
 * Cliente HTTP centralizado do backoffice (§5.1). Toda chamada passa por aqui:
 * token de operador, renovação, erro padronizado e queda de sessão no 401.
 * O token do backoffice nunca é enviado às rotas do app das escolas.
 */
const BASE_URL = (import.meta.env.VITE_API_URL ?? '') + '/v1/backoffice'

interface SessionResponse {
  access_token: string
  expires_at: string
  operator: Operator
}

export function toSession(data: SessionResponse): Session {
  return { token: data.access_token, expiresAt: data.expires_at, operator: data.operator, issuedAt: Date.now() }
}

let refreshing: Promise<void> | null = null
let lastActivity = 0

function refresh(): Promise<void> | null {
  const s = getSession()
  if (refreshing || !s?.token) return refreshing
  const token = s.token
  refreshing = fetch(`${BASE_URL}/auth/refresh`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}` },
    cache: 'no-store',
  })
    .then(async (res) => {
      if (getSession()?.token !== token) return
      if (res.status === 401) return setSession(null)
      if (res.ok) setSession(toSession((await res.json()) as SessionResponse))
    })
    .catch(() => undefined)
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

/** O operador está usando: renova o token se ele já tem 5 min. */
export function noteActivity(now = Date.now()): void {
  if (now - lastActivity < ACTIVITY_THROTTLE_MS) return
  lastActivity = now
  if (shouldRefresh(getSession(), now)) void refresh()
}

export function watchActivity(): () => void {
  const events = ['pointerdown', 'keydown', 'wheel', 'touchstart'] as const
  const fn = () => noteActivity()
  events.forEach((ev) => window.addEventListener(ev, fn, { passive: true, capture: true }))
  return () => events.forEach((ev) => window.removeEventListener(ev, fn, { capture: true }))
}

export type Query = Record<string, string | number | boolean | undefined | null>

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  body?: unknown
  query?: Query
  auth?: boolean
}

export function buildQuery(query?: Query): string {
  if (!query) return ''
  const params = new URLSearchParams()
  for (const [k, v] of Object.entries(query)) {
    if (v === undefined || v === null || v === '') continue
    params.set(k, String(v))
  }
  const s = params.toString()
  return s ? `?${s}` : ''
}

async function send(path: string, opts: RequestOptions): Promise<Response> {
  const auth = opts.auth ?? true
  if (auth) noteActivity()
  const headers: Record<string, string> = {}
  const token = getSession()?.token
  if (auth && token) headers.Authorization = `Bearer ${token}`
  let body: BodyInit | undefined
  if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(opts.body)
  }
  let res: Response
  try {
    res = await fetch(`${BASE_URL}${path}${buildQuery(opts.query)}`, {
      method: opts.method ?? 'GET',
      headers,
      body,
      cache: 'no-store',
    })
  } catch {
    throw new ApiError(0, 'offline', 'Sem conexão com o servidor.')
  }
  if (res.status === 401 && auth) {
    setSession(null)
    throw new ApiError(401, 'unauthenticated', 'Sua sessão expirou. Entre novamente.')
  }
  if (!res.ok) {
    const data = (await res.json().catch(() => null)) as { error?: { code?: string; message?: string; details?: [] } } | null
    const err = data?.error
    throw new ApiError(res.status, err?.code ?? 'internal', err?.message ?? `Erro ${res.status}`, err?.details ?? [])
  }
  return res
}

/** Chamada JSON. 204 devolve null. */
export async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const res = await send(path, opts)
  if (res.status === 204) return null as T
  return (await res.json()) as T
}

export const http = {
  get: <T>(path: string, query?: Query) => request<T>(path, { query }),
  post: <T>(path: string, body?: unknown) => request<T>(path, { method: 'POST', body }),
  put: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PUT', body }),
  patch: <T>(path: string, body?: unknown) => request<T>(path, { method: 'PATCH', body }),
  del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
}

/** Baixa um arquivo gerado pelo servidor (CSV, PDF) com o token do operador. */
export async function download(path: string, fallbackName: string, query?: Query): Promise<void> {
  const res = await send(path, { query })
  const disposition = res.headers.get('Content-Disposition') ?? ''
  const filename = /filename="([^"]+)"/.exec(disposition)?.[1] ?? fallbackName
  const url = URL.createObjectURL(await res.blob())
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}

export const authApi = {
  async login(email: string, password: string): Promise<Session> {
    const data = await request<SessionResponse>('/auth/login', { method: 'POST', body: { email, password }, auth: false })
    const s = toSession(data)
    setSession(s)
    return s
  },
  async logout(): Promise<void> {
    try {
      await request<null>('/auth/logout', { method: 'POST' })
    } finally {
      setSession(null)
    }
  },
  me: () => request<Operator>('/auth/me'),
}
