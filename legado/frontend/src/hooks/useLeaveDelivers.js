import { useEffect, useRef } from 'react'
import { useBlocker } from 'react-router-dom'

import * as api from '../api/literacy.js'
import { useConfirm } from '../components/Confirm.jsx'

const PRESENCE_MS = 60 * 1000

/**
 * D-17: com a redação digitada aberta, sair da página a entrega ao professor
 * do jeito que está.
 * - Navegação dentro do app: confirmação "Sair e enviar?"; confirmando, entrega e segue.
 * - Fechar/recarregar a aba: o navegador pergunta; saindo, entrega por fetch keepalive.
 * - Sinal de presença a cada minuto, para a entrega por inatividade (10 min,
 *   no servidor) não pegar quem está só pensando com a página aberta.
 * `snapshot()` devolve { id, content, version } atuais; `onDelivered` roda depois.
 */
export function useLeaveDelivers({ active, snapshot, young = false, onDelivered }) {
  const confirm = useConfirm()
  const left = useRef(false)
  const snap = useRef(snapshot)
  snap.current = snapshot
  // A mesma redação aberta em outra seção (produção textual → Redação ENEM) não é saída.
  const sameEssay = (a, b) => a.split('/').pop() === b.split('/').pop()
  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      active && !left.current && currentLocation.pathname !== nextLocation.pathname && !sameEssay(currentLocation.pathname, nextLocation.pathname),
  )

  useEffect(() => {
    if (blocker.state !== 'blocked') return
    let live = true
    confirm({
      title: young ? 'Sair e enviar o seu texto?' : 'Sair e enviar a redação?',
      message: young
        ? 'Se você sair, o texto vai para o professor assim como está, e você não consegue mais mudar.'
        : 'Ao sair, a redação vai para o professor do jeito que está e não pode mais ser alterada.',
      confirmLabel: 'Sair e enviar',
      cancelLabel: 'Continuar escrevendo',
    }).then(async (ok) => {
      if (!live) return
      if (!ok) {
        blocker.reset()
        return
      }
      const { id, content, version } = snap.current()
      try {
        await api.leaveSubmission(id, content, version)
      } catch {
        // Falhou a entrega agora: a inatividade fecha no servidor em 10 min.
      }
      left.current = true
      onDelivered?.()
      blocker.proceed()
    })
    return () => {
      live = false
    }
  }, [blocker, confirm, young, onDelivered])

  useEffect(() => {
    if (!active) return undefined
    const warn = (e) => {
      if (left.current) return
      e.preventDefault()
      e.returnValue = ''
    }
    const deliver = () => {
      if (left.current) return
      left.current = true
      const { id, content, version } = snap.current()
      api.leaveSubmissionOnUnload(id, content, version)
    }
    window.addEventListener('beforeunload', warn)
    window.addEventListener('pagehide', deliver)
    return () => {
      window.removeEventListener('beforeunload', warn)
      window.removeEventListener('pagehide', deliver)
    }
  }, [active])

  useEffect(() => {
    if (!active) return undefined
    const ping = () => {
      if (document.visibilityState === 'visible') api.touchSubmission(snap.current().id).catch(() => {})
    }
    ping()
    const t = setInterval(ping, PRESENCE_MS)
    document.addEventListener('visibilitychange', ping)
    return () => {
      clearInterval(t)
      document.removeEventListener('visibilitychange', ping)
    }
  }, [active])

  /** Marca que a página já entregou (envio normal ou fim do tempo): sair não pergunta mais. */
  return { markDelivered: () => (left.current = true) }
}
