import type { Session } from '@/types/auth'

/**
 * Sessão do operador. Token de 30 min renovado enquanto há uso; teto de 12 h
 * imposto pelo servidor (SPEC-016 BO-02). Fica no sessionStorage: fechar a aba
 * encerra a sessão.
 */
const STORAGE_KEY = 'didax.backoffice.next.session'

/** Renova no máximo a cada 5 min. */
export const REFRESH_EVERY_MS = 5 * 60 * 1000
/** Atividade conta no máximo uma vez a cada 30 s. */
export const ACTIVITY_THROTTLE_MS = 30 * 1000

type Listener = (s: Session | null) => void

let current: Session | null = null
let expiryTimer: ReturnType<typeof setTimeout> | undefined
const listeners = new Set<Listener>()

export function shouldRefresh(s: Session | null, now = Date.now()): boolean {
  if (!s?.token) return false
  const expires = new Date(s.expiresAt).getTime()
  if (!Number.isFinite(expires) || expires <= now) return false
  return now - (s.issuedAt ?? 0) >= REFRESH_EVERY_MS
}

export function msUntilExpiry(s: Session | null, now = Date.now()): number {
  const expires = new Date(s?.expiresAt ?? '').getTime()
  return Number.isFinite(expires) ? Math.max(expires - now, 0) : 0
}

function read(): Session | null {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Session
    if (!parsed?.token || msUntilExpiry(parsed) === 0) return null
    return parsed
  } catch {
    return null
  }
}

export function getSession(): Session | null {
  return current
}

export function setSession(next: Session | null, notify = true): void {
  current = next
  try {
    if (next) sessionStorage.setItem(STORAGE_KEY, JSON.stringify(next))
    else sessionStorage.removeItem(STORAGE_KEY)
  } catch {
    // sem storage: a sessão fica só em memória
  }
  clearTimeout(expiryTimer)
  if (next) {
    const token = next.token
    // Token vencido sem renovação: volta ao login sozinho.
    expiryTimer = setTimeout(() => {
      if (current?.token === token) setSession(null)
    }, msUntilExpiry(next))
  }
  if (notify) listeners.forEach((fn) => fn(current))
}

export function onSessionChange(fn: Listener): () => void {
  listeners.add(fn)
  return () => listeners.delete(fn)
}

/** Carrega a sessão salva (chamado uma vez na inicialização). */
export function restoreSession(): Session | null {
  setSession(read(), false)
  return current
}
