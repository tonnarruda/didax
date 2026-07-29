import { useCallback, useEffect, useRef, useState } from 'react'

/**
 * useAsync executa uma função assíncrona e expõe os estados que o PRD-001 §17
 * pede na tela: carregando, erro (com nova tentativa) e vazio.
 *
 * Cancela a requisição em curso quando o componente desmonta ou quando uma nova
 * chamada começa — sem isso, uma resposta lenta sobrescreveria uma mais recente.
 *
 * @param {(signal: AbortSignal) => Promise<T>} fn
 * @param {{immediate?: boolean, deps?: unknown[]}} [options]
 */
export function useAsync(fn, { immediate = true, deps = [] } = {}) {
  const [data, setData] = useState(null)
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(immediate)

  const controllerRef = useRef(null)
  const mountedRef = useRef(true)

  // fn muda a cada render quando definida inline; guardá-la numa ref evita
  // recriar `run` (e disparar o efeito) sem que a dependência real tenha mudado.
  const fnRef = useRef(fn)
  fnRef.current = fn

  useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
      controllerRef.current?.abort()
    }
  }, [])

  const run = useCallback(async () => {
    controllerRef.current?.abort()
    const controller = new AbortController()
    controllerRef.current = controller

    setLoading(true)
    setError(null)
    try {
      const result = await fnRef.current(controller.signal)
      if (!mountedRef.current || controller.signal.aborted) return null
      setData(result)
      return result
    } catch (err) {
      if (err?.name === 'AbortError') return null
      if (!mountedRef.current) return null
      setError(err)
      return null
    } finally {
      if (mountedRef.current && !controller.signal.aborted) setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (immediate) run()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [run, immediate, ...deps])

  return { data, error, loading, reload: run, setData }
}
