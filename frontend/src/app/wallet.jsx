// Saldo de IA da escola ativa (SPEC-005 FR-80, BR-58). Carrega uma vez por
// escola; as ações de IA atualizam o saldo com o "available" da resposta, sem
// buscar a carteira de novo.
import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'

import * as ai from '../api/ai.js'
import { useSession } from './session.jsx'

const WalletContext = createContext(null)

export function WalletProvider({ children }) {
  const { api, schoolId } = useSession()
  const [state, setState] = useState({ loading: true, error: null, wallet: null })
  const [nonce, setNonce] = useState(0)

  useEffect(() => {
    if (!schoolId) return undefined
    const ctrl = new AbortController()
    setState((s) => ({ ...s, loading: true, error: null }))
    ai.wallet(api, { signal: ctrl.signal })
      .then((wallet) => setState({ loading: false, error: null, wallet }))
      .catch((error) => error.code !== 'ABORTED' && setState({ loading: false, error, wallet: null }))
    return () => ctrl.abort()
  }, [api, schoolId, nonce])

  const refresh = useCallback(() => setNonce((n) => n + 1), [])
  /** Saldo depois de uma ação de IA (BR-58). */
  const setAvailable = useCallback(
    (available) => setState((s) => (s.wallet ? { ...s, wallet: { ...s.wallet, available } } : s)),
    [],
  )

  const value = useMemo(() => ({ ...state, available: state.wallet?.available ?? null, refresh, setAvailable }), [state, refresh, setAvailable])
  return <WalletContext.Provider value={value}>{children}</WalletContext.Provider>
}

export function useWallet() {
  const ctx = useContext(WalletContext)
  if (!ctx) throw new Error('useWallet fora do WalletProvider')
  return ctx
}
