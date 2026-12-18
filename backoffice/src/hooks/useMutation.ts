import { useCallback, useState } from 'react'
import { useToast } from '@/components'
import { errorMessage } from '@/services/errors'

/** Executa uma ação com estado de espera e mensagem de sucesso/erro padronizada. */
export function useMutation<A extends unknown[], R>(fn: (...args: A) => Promise<R>, opts: { success?: string; onDone?: (r: R) => void } = {}) {
  const toast = useToast()
  const [busy, setBusy] = useState(false)
  const run = useCallback(
    async (...args: A): Promise<R | undefined> => {
      setBusy(true)
      try {
        const r = await fn(...args)
        if (opts.success) toast.success(opts.success)
        opts.onDone?.(r)
        return r
      } catch (e) {
        toast.error(errorMessage(e))
        return undefined
      } finally {
        setBusy(false)
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [fn, opts.success, opts.onDone, toast],
  )
  return { run, busy }
}
