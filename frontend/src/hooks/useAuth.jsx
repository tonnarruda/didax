import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'

import { logout as apiLogout } from '../api/auth.js'
import { onSessionLost, tryRefreshSession } from '../api/client.js'
import { getUser } from '../lib/session.js'

const AuthContext = createContext(null)

/** Provider da sessão JWT. Tenta renovar o refresh no boot. */
export function AuthProvider({ children }) {
  const [user, setUser] = useState(getUser)
  const [ready, setReady] = useState(false)

  useEffect(() => {
    let cancelled = false
    tryRefreshSession()
      .then(() => {
        if (!cancelled) setUser(getUser())
      })
      .finally(() => {
        if (!cancelled) setReady(true)
      })
    return () => {
      cancelled = true
    }
  }, [])

  // Sessão encerrada no meio do uso (refresh recusado): volta ao login em vez
  // de deixar a tela "logada" com erro em todo painel (M6).
  useEffect(() => onSessionLost(() => setUser(null)), [])

  const refreshUser = useCallback(() => {
    setUser(getUser())
  }, [])

  const logout = useCallback(async () => {
    try {
      await apiLogout()
    } finally {
      // Sem rede o logout do servidor falha, mas a sessão local acaba do
      // mesmo jeito: antes o botão "Sair" não fazia nada offline (M6).
      setUser(null)
    }
  }, [])

  const value = useMemo(
    () => ({ user, ready, refreshUser, logout }),
    [user, ready, refreshUser, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

/** Sessão autenticada. Só use abaixo de AuthProvider. */
export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) {
    throw new Error('useAuth deve ser usado dentro de AuthProvider')
  }
  return ctx
}
