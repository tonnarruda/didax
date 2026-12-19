import { useCallback, useState } from 'react'
import { useToast } from '@/components'
import { ApiError, errorMessage } from '@/services/errors'

export const STALE_MESSAGE =
  'Outra pessoa alterou este registro antes de você (versão desatualizada). Os dados foram recarregados: confira e faça a alteração de novo.'

/**
 * Executa uma ação que grava com controle de versão. No 409 de versão
 * desatualizada (version_conflict) mostra a mensagem clara e recarrega;
 * outros erros (inclusive 409 de regra, ex.: mensalidade com pagamento)
 * mostram a mensagem do servidor.
 */
export function useVersionedAction(onStale: () => void) {
  const toast = useToast()
  const [busy, setBusy] = useState(false)
  const [stale, setStale] = useState(false)
  const run = useCallback(
    async <R>(fn: () => Promise<R>, success?: string, onError?: (e: unknown) => void): Promise<R | undefined> => {
      setBusy(true)
      try {
        const r = await fn()
        setStale(false)
        if (success) toast.success(success)
        return r
      } catch (e) {
        if (e instanceof ApiError && e.isConflict && e.code === 'version_conflict') {
          setStale(true)
          toast.error(STALE_MESSAGE)
          onStale()
        } else {
          toast.error(errorMessage(e))
          onError?.(e)
        }
        return undefined
      } finally {
        setBusy(false)
      }
    },
    [toast, onStale],
  )
  return { run, busy, stale, clearStale: () => setStale(false) }
}
