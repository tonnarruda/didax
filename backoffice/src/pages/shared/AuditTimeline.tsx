import type { AuditItem } from '@/api/audit'
import { EmptyState } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { actionLabel } from './auditActions'

/** Histórico de alterações (auditoria) de um recurso. */
export function AuditTimeline({ items }: { items: AuditItem[] }) {
  if (!items.length) return <EmptyState title="Sem alterações registradas" />
  return (
    <ol className="timeline">
      {items.map((e, i) => (
        <li key={`${e.at}-${i}`}>
          <span className="strong">{actionLabel(e.action)}</span>
          {e.detail && <span className="pre">{e.detail}</span>}
          <span className="muted small">
            {formatDateTime(e.at)} · {e.operator_email || 'sistema'}
            {e.result !== 'sucesso' ? ` · ${e.result}` : ''}
          </span>
        </li>
      ))}
    </ol>
  )
}
