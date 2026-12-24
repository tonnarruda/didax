import { useCallback, useRef, useState } from 'react'

import { listSchools } from '../api/admin.js'

/**
 * Escolas do seletor. Carrega quando alguém pede (load), uma vez: dentro do
 * app a lista só é buscada se o seletor for aberto.
 */
export function useSchools(onExpired) {
  const [state, setState] = useState({ items: null, error: '' })
  const busy = useRef(false)
  const load = useCallback(() => {
    if (busy.current) return
    busy.current = true
    setState((s) => ({ ...s, error: '' }))
    listSchools()
      .then((items) => setState({ items, error: '' }))
      .catch((err) => {
        if (err?.status === 401) onExpired()
        else setState((s) => ({ ...s, error: err?.userMessage ?? 'Não foi possível carregar as escolas.' }))
      })
      .finally(() => {
        busy.current = false
      })
  }, [onExpired])
  return { ...state, load }
}
