import { useEffect } from 'react'

import * as api from '../api/literacy.js'
import { useAsync } from './useAsync.js'

const POLL_MS = 8000

/**
 * Fila de correção do professor: "esperando você" e as correções da IA para
 * revisar. Enquanto houver redação com a IA, atualiza sozinha a cada 8 s, para
 * ela passar a "Revisar e publicar" sem o professor recarregar.
 */
export function useCorrectionQueue(enabled = true) {
  const waiting = useAsync((signal) => (enabled ? api.waitingForTeacher(signal) : Promise.resolve({ items: [] })), { deps: [enabled] })
  const pending = useAsync((signal) => (enabled ? api.pendingReviews(signal) : Promise.resolve({ items: [] })), { deps: [enabled] })
  const busy = (waiting.data?.items ?? []).some((i) => i.action === 'queued')
  const reloadWaiting = waiting.reload
  const reloadPending = pending.reload
  useEffect(() => {
    if (!busy) return undefined
    const t = setInterval(() => {
      reloadWaiting()
      reloadPending()
    }, POLL_MS)
    return () => clearInterval(t)
  }, [busy, reloadWaiting, reloadPending])
  const reload = async () => {
    await Promise.all([waiting.reload(), pending.reload()])
  }
  return { waiting, pending, reload }
}
