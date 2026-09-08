import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'

import { logout as apiLogout } from '../api/auth.js'
import { tryRefreshSession } from '../api/client.js'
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

  const refreshUser = useCallback(() => {
    setUser(getUser())
  }, [])

  const logout = useCallback(async () => {
    await apiLogout()
    setUser(null)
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
