import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react'

import { fetchMe, logout as apiLogout } from '../api/auth.js'
import { onModuleDisabled, onSessionLost, tryRefreshSession } from '../api/client.js'
import { modulesStale } from '../lib/modules.js'
import { getAccessToken, getUser, setSession } from '../lib/session.js'

const AuthContext = createContext(null)

/**
 * Provider da sessão JWT. Tenta renovar o refresh no boot. onLogout troca o que
 * o "Sair" faz (admin: volta à página inicial dele).
 */
export function AuthProvider({ children, onLogout }) {
  const [user, setUser] = useState(getUser)
  const [ready, setReady] = useState(false)
  // Motivo da última sessão encerrada pelo servidor (ex.: school_suspended),
  // para a tela de login explicar por que voltou para ela.
  const [lostReason, setLostReason] = useState(null)
  // Quando os módulos foram lidos pela última vez (login, refresh ou /me).
  const modulesReadAt = useRef(0)

  useEffect(() => {
    let cancelled = false
    tryRefreshSession()
      .then(() => {
        if (!cancelled) {
          modulesReadAt.current = Date.now()
          setUser(getUser())
        }
      })
      .finally(() => {
        if (!cancelled) setReady(true)
      })
    return () => {
      cancelled = true
    }
  }, [])

  // Sessão encerrada no meio do uso (refresh recusado ou escola suspensa):
  // volta ao login em vez de deixar a tela "logada" com erro em todo painel (M6).
  useEffect(
    () =>
      onSessionLost((reason) => {
        setLostReason(reason ?? null)
        setUser(null)
      }),
    [],
  )

  // Relê os módulos da escola (SPEC-022 MD-31): o backoffice pode ligar ou
  // desligar um módulo depois do login. Só troca o campo; o token fica.
  const reloadModules = useCallback(async () => {
    if (!getAccessToken()) return
    modulesReadAt.current = Date.now()
    try {
      const me = await fetchMe()
      const current = getUser()
      if (!current || !Array.isArray(me?.modules)) return
      // As feature flags vêm junto: flag desligada no backoffice some sem novo login.
      const next = { ...current, modules: me.modules, ...(Array.isArray(me.features) && { features: me.features }) }
      setSession(getAccessToken(), next)
      setUser(next)
    } catch {
      // Falha aqui não muda nada: o backend continua bloqueando o que for.
    }
  }, [])

  // Uma tela pode receber vários 403 de uma vez: uma releitura basta.
  useEffect(
    () =>
      onModuleDisabled(() => {
        if (Date.now() - modulesReadAt.current > 5000) reloadModules()
      }),
    [reloadModules],
  )

  useEffect(() => {
    const onVisible = () => {
      if (document.visibilityState === 'visible' && modulesStale(modulesReadAt.current)) reloadModules()
    }
    document.addEventListener('visibilitychange', onVisible)
    window.addEventListener('focus', onVisible)
    return () => {
      document.removeEventListener('visibilitychange', onVisible)
      window.removeEventListener('focus', onVisible)
    }
  }, [reloadModules])

  const refreshUser = useCallback(() => {
    modulesReadAt.current = Date.now()
    setLostReason(null)
    setUser(getUser())
  }, [])

  const logout = useCallback(async () => {
    if (onLogout) {
      onLogout()
      return
    }
    try {
      await apiLogout()
    } finally {
      // Sem rede o logout do servidor falha, mas a sessão local acaba do
      // mesmo jeito: antes o botão "Sair" não fazia nada offline (M6).
      setLostReason(null)
      setUser(null)
    }
  }, [onLogout])

  const value = useMemo(
    () => ({ user, ready, refreshUser, logout, lostReason, reloadModules }),
    [user, ready, refreshUser, logout, lostReason, reloadModules],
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
