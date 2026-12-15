// Carrega um recurso da API para a tela: {loading, data, error, retry, setData}.
// load(api, signal) deve ser estável (definida fora do componente ou com useCallback).
// enabled=false não busca (papel sem acesso: nada de pedido que o backend vai recusar).
import { useCallback, useEffect, useState } from 'react'

import { useSession } from './session.jsx'

export function useResource(load, enabled = true) {
  const { api } = useSession()
  const [state, setState] = useState({ loading: true, data: null, error: null })
  const [nonce, setNonce] = useState(0)
  useEffect(() => {
    if (!enabled) return undefined
    const ctrl = new AbortController()
    setState((s) => ({ ...s, loading: true, error: null }))
    load(api, ctrl.signal)
      .then((data) => setState({ loading: false, data, error: null }))
      .catch((error) => error.code !== 'ABORTED' && setState({ loading: false, data: null, error }))
    return () => ctrl.abort()
  }, [api, load, nonce, enabled])
  const retry = useCallback(() => setNonce((n) => n + 1), [])
  const setData = useCallback((fn) => setState((s) => ({ ...s, data: typeof fn === 'function' ? fn(s.data) : fn })), [])
  return { ...state, retry, setData }
}
