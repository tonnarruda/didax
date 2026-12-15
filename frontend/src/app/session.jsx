// Sessão do usuário (SPEC-005 BR-54, BR-55), compartilhada pela escola e pelo
// backoffice. O token de acesso só existe nesta memória (ref); o refresh vai
// pelo cookie HttpOnly. A escola ativa é a única coisa no localStorage.
import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react'

import * as auth from '../api/auth.js'
import { createClient } from '../api/client.js'
import { pickSchool, roleIn, SCHOOL_KEY } from '../lib/session.js'

const SessionContext = createContext(null)

function readSaved() {
  try {
    return window.localStorage.getItem(SCHOOL_KEY)
  } catch {
    return null // navegação privada sem storage: escolhe de novo, sem quebrar
  }
}

function save(schoolId) {
  try {
    if (schoolId) window.localStorage.setItem(SCHOOL_KEY, schoolId)
    else window.localStorage.removeItem(SCHOOL_KEY)
  } catch {
    // idem
  }
}

/**
 * status: 'loading' (conferindo o cookie), 'anonymous', 'choosing' (vários
 * vínculos, nenhum escolhido), 'ready'. expired diz se a sessão caiu no meio
 * do uso (a tela de login explica).
 */
export function SessionProvider({ children }) {
  const tokenRef = useRef(null)
  const schoolRef = useRef(null)
  const [state, setState] = useState({ status: 'loading', user: null, memberships: [], schoolId: null, expired: false })
  const [schoolNames, setSchoolNames] = useState({})

  const apply = useCallback((session, { expired = false } = {}) => {
    if (!session) {
      tokenRef.current = null
      schoolRef.current = null
      setState({ status: 'anonymous', user: null, memberships: [], schoolId: null, expired })
      return
    }
    tokenRef.current = session.token
    const { schoolId, needsChoice } = pickSchool(session.memberships, readSaved())
    schoolRef.current = schoolId
    setState({
      status: needsChoice ? 'choosing' : 'ready',
      user: session.user,
      memberships: session.memberships ?? [],
      schoolId,
      expired: false,
    })
  }, [])

  // O cliente lê token e escola pelos refs: nunca fica com valor velho.
  const apiRef = useRef(null)
  if (!apiRef.current) {
    apiRef.current = createClient({
      getToken: () => tokenRef.current,
      getSchoolId: () => schoolRef.current,
      refresh: async () => {
        try {
          const s = await auth.refresh(apiRef.current)
          tokenRef.current = s.token
          setState((prev) => ({ ...prev, user: s.user, memberships: s.memberships ?? prev.memberships }))
          return true
        } catch {
          return false
        }
      },
      onSessionExpired: () => apply(null, { expired: true }),
    })
  }
  const api = apiRef.current

  // Ao abrir ou recarregar: o cookie ainda vale? (BR-54) Um pedido só, mesmo
  // com o efeito rodando duas vezes no modo estrito: dois refresh com o mesmo
  // cookie são o reuso que a SPEC-002 FR-14 pune.
  const bootRef = useRef(null)
  useEffect(() => {
    let alive = true
    bootRef.current ??= auth.refresh(api).catch(() => null)
    bootRef.current.then((s) => alive && apply(s))
    return () => {
      alive = false
    }
  }, [api, apply])

  // Busca o nome de cada escola (o login só traz o ID): a moldura mostra a
  // escola ativa, e a escolha lista todas.
  // A chave é o conjunto de escolas: o refresh devolve um array novo com as
  // mesmas escolas, e isso não pode buscar os nomes de novo.
  const schoolKey = state.memberships.map((m) => m.schoolId).sort().join(',')
  useEffect(() => {
    const ids = schoolKey ? schoolKey.split(',') : []
    if (ids.length === 0) return undefined
    let alive = true
    Promise.allSettled(ids.map((id) => auth.currentSchool(api, id))).then((results) => {
      if (!alive) return
      const names = {}
      results.forEach((r, i) => {
        if (r.status === 'fulfilled') names[ids[i]] = r.value.name
      })
      setSchoolNames(names)
    })
    return () => {
      alive = false
    }
  }, [api, schoolKey])

  const login = useCallback(async (loginOrEmail, password) => apply(await auth.login(api, loginOrEmail, password)), [api, apply])

  const acceptInvite = useCallback(
    async (token, password, name) => apply(await auth.acceptInvite(api, token, password, name)),
    [api, apply],
  )

  const logout = useCallback(async () => {
    try {
      await auth.logout(api)
    } finally {
      apply(null)
    }
  }, [api, apply])

  /** Atualiza o nome de uma escola na moldura (depois que a direção o altera). */
  const renameSchool = useCallback((schoolId, name) => setSchoolNames((n) => ({ ...n, [schoolId]: name })), [])

  /** Relê usuário e vínculos (depois de aceitar um convite já logado). */
  const reloadMe = useCallback(async () => {
    const m = await auth.me(api)
    setState((prev) => ({ ...prev, user: m.user, memberships: m.memberships ?? [] }))
    return m
  }, [api])

  /** Escolhe ou troca a escola ativa (FR-79): o backend confere o vínculo. */
  const chooseSchool = useCallback(
    async (schoolId) => {
      await auth.selectSchool(api, schoolId)
      save(schoolId)
      schoolRef.current = schoolId
      setState((prev) => ({ ...prev, status: 'ready', schoolId }))
    },
    [api],
  )

  const value = useMemo(
    () => ({
      ...state,
      api,
      role: roleIn(state.memberships, state.schoolId),
      schoolNames,
      login,
      logout,
      acceptInvite,
      chooseSchool,
      reloadMe,
      renameSchool,
      // Só no desenvolvimento: simula o token de acesso vencido (página /_sessao).
      debug: import.meta.env?.DEV ? { breakToken: () => (tokenRef.current = 'token-vencido') } : undefined,
    }),
    [state, api, schoolNames, login, logout, acceptInvite, chooseSchool, reloadMe, renameSchool],
  )

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>
}

export function useSession() {
  const ctx = useContext(SessionContext)
  if (!ctx) throw new Error('useSession fora do SessionProvider')
  return ctx
}
