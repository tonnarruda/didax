import type { ReactNode } from 'react'

/**
 * Funcionalidade prevista no documento que ainda não tem API no backend. A tela
 * diz isso com clareza em vez de mostrar dado inventado (§5.4: "não pressupõe
 * que os endpoints existam").
 */
export function PendingFeature({ title, reason, phase, children }: { title: string; reason: ReactNode; phase?: string; children?: ReactNode }) {
  return (
    <div className="pending" role="note">
      <strong className="pending__title">{title}</strong>
      <p className="pending__reason">{reason}</p>
      {phase && <p className="pending__phase">Previsto para: {phase}</p>}
      {children}
    </div>
  )
}
