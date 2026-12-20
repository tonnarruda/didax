import { PendingFeature } from '@/components'

/** O que ficou fora da entrega multi-provedor (DIDAX-RF-001). */
export function RF001Pending({ title, what }: { title: string; what: string }) {
  return (
    <PendingFeature
      title={title}
      reason={`${what} Ficou fora da entrega de múltiplos provedores (DIDAX-RF-001), que trouxe só a escolha de provedor e modelo por funcionalidade e o cadastro de preços.`}
      phase="Fase 4 — Inteligência Artificial"
    />
  )
}
