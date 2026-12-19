import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react'

import { ErrorCode, onAIQuotaExhausted, onCreditsChanged } from '../api/client.js'
import { getCredits } from '../api/credits.js'
import { creditShortfall, flowCost } from '../lib/aiCredits.js'
import { useAuth } from './useAuth.jsx'

/**
 * Créditos de IA da escola (SPEC-018 CR-12). Consulta o saldo ao entrar, a cada
 * 5 minutos e quando a aba volta ao foco; um 402 em qualquer chamada marca a IA
 * como bloqueada na hora. Aluno não consulta (não usa IA).
 */
const AICreditsContext = createContext({ blocked: false, reason: null, data: null, refresh: () => {}, checkCredits: async () => '' })

const REFRESH_MS = 5 * 60 * 1000

export function AICreditsProvider({ children }) {
  const { user } = useAuth()
  const enabled = Boolean(user) && user.role !== 'aluno'
  const [data, setData] = useState(null)
  // reason: 'school' (franquia e pacotes esgotados) ou 'teacher' (teto do professor, CR-18).
  const [reason, setReason] = useState(null)
  const ctrlRef = useRef(null)
  const dataRef = useRef(null)
  dataRef.current = data

  const refresh = useCallback(() => {
    if (!enabled) return
    ctrlRef.current?.abort()
    const ctrl = new AbortController()
    ctrlRef.current = ctrl
    getCredits(ctrl.signal)
      .then((d) => {
        setData(d)
        setReason(d?.blocked ? 'school' : d?.teacher_blocked ? 'teacher' : null)
      })
      .catch(() => {
        // Sem saldo (rede, módulo desligado): não bloqueia por suposição. O
        // servidor continua sendo quem decide, com o 402.
      })
  }, [enabled])

  useEffect(() => {
    if (!enabled) return undefined
    refresh()
    const timer = setInterval(refresh, REFRESH_MS)
    const onFocus = () => document.visibilityState === 'visible' && refresh()
    document.addEventListener('visibilitychange', onFocus)
    return () => {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', onFocus)
      ctrlRef.current?.abort()
    }
  }, [enabled, refresh])

  // Resposta que cobrou crédito (o servidor marca): o saldo do topo muda na hora.
  useEffect(() => (enabled ? onCreditsChanged(refresh) : undefined), [enabled, refresh])

  useEffect(
    () =>
      onAIQuotaExhausted((code) => {
        setReason(code === ErrorCode.aiTeacherLimit ? 'teacher' : 'school')
        refresh()
      }),
    [refresh],
  )

  /**
   * Confere, no clique, se o saldo cobre a ação antes de chamar a IA. Busca o
   * saldo na hora (o da tela pode ter até 5 minutos); sem rede, usa o último.
   * steps: [{ feature, units }] do que a ação vai cobrar. Devolve a mensagem de
   * falta de crédito, ou '' para seguir (o servidor continua decidindo).
   */
  const checkCredits = useCallback(
    async (steps) => {
      if (!enabled) return ''
      let d = dataRef.current
      try {
        d = await getCredits()
        setData(d)
        setReason(d?.blocked ? 'school' : d?.teacher_blocked ? 'teacher' : null)
      } catch {
        // segue com o último saldo conhecido
      }
      return creditShortfall(d, flowCost(d?.credits_per_action, steps, d?.credits_per_units))
    },
    [enabled],
  )

  const value = useMemo(
    () => ({ blocked: enabled && Boolean(reason), reason: enabled ? reason : null, data, refresh, checkCredits }),
    [enabled, reason, data, refresh, checkCredits],
  )
  return <AICreditsContext.Provider value={value}>{children}</AICreditsContext.Provider>
}

/** Saldo de créditos e bloqueio da IA. Fora do provider: nunca bloqueado. */
export function useAICredits() {
  return useContext(AICreditsContext)
}

/** Atalho: a conferência de saldo antes de chamar a IA. */
export function useCreditCheck() {
  return useAICredits().checkCredits
}

/** Atalho: a IA está bloqueada para a escola. */
export function useAIBlocked() {
  return useAICredits().blocked
}
