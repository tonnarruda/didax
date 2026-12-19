import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { authApi, watchActivity } from '@/services/http'
import type { Operator } from '@/types/auth'
import { getSession, onSessionChange, restoreSession, setSession } from './session'

interface AuthState {
  operator: Operator | null
  login: (email: string, password: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthState | null>(null)

/** Autenticação centralizada (§5.1): estado do operador e da sessão. */
export function AuthProvider({ children }: { children: ReactNode }) {
  const [operator, setOperator] = useState<Operator | null>(() => restoreSession()?.operator ?? getSession()?.operator ?? null)

  useEffect(() => onSessionChange((s) => setOperator(s?.operator ?? null)), [])
  useEffect(() => watchActivity(), [])

  // Sessão restaurada: confere perfil atual no servidor (pode ter mudado).
  useEffect(() => {
    if (!getSession()) return
    authApi
      .me()
      .then((op) => {
        const s = getSession()
        if (s) setSession({ ...s, operator: op })
      })
      .catch(() => undefined)
  }, [])

  const login = useCallback(async (email: string, password: string) => {
    await authApi.login(email, password)
  }, [])
  const logout = useCallback(async () => {
    await authApi.logout()
  }, [])

  const value = useMemo(() => ({ operator, login, logout }), [operator, login, logout])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth fora do AuthProvider')
  return ctx
}
