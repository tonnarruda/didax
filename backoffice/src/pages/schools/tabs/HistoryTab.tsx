import { useState } from 'react'
import { auditApi } from '@/api/audit'
import { schoolOpsApi, type HistoryEntry } from '@/api/schoolOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Async, Card, EmptyState, FilterBar, SelectFilter } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { AuditTimeline } from '../../shared/AuditTimeline'
import { HISTORY_ACTIONS, HISTORY_GROUPS, HISTORY_ROLES, HISTORY_WINDOWS } from '../labels'

/**
 * Aba Histórico: alterações feitas dentro da escola (notas, períodos, turmas…)
 * e, para quem lê a auditoria, as ações da equipe DIDAX nesta escola.
 */
export function HistoryTab({ schoolId }: { schoolId: string }) {
  const canAudit = useCan('auditoria.ler')
  const [group, setGroup] = useState('')
  const [days, setDays] = useState('30')
  const state = useAsync(() => schoolOpsApi.history(schoolId, { group: group || undefined, days: Number(days) || undefined }), [schoolId, group, days])
  return (
    <div className="stack">
      <Card title="Alterações na escola" subtitle="Registradas pelo app da escola: quem fez, quando e o que mudou.">
        <FilterBar>
          <SelectFilter label="Tipo" value={group} onChange={setGroup} options={HISTORY_GROUPS} />
          <SelectFilter label="Período" value={days} onChange={setDays} options={HISTORY_WINDOWS} allLabel={null} />
        </FilterBar>
        <Async state={state}>{(items) => <HistoryList items={items} />}</Async>
      </Card>
      {canAudit && <TeamActions schoolId={schoolId} />}
    </div>
  )
}

function HistoryList({ items }: { items: HistoryEntry[] }) {
  if (!items.length) return <EmptyState title="Sem alterações no período" message="Troque o tipo ou aumente o período." />
  return (
    <ol className="timeline">
      {items.map((e) => (
        <li key={e.id}>
          <span className="strong">
            {HISTORY_ACTIONS[e.action] ?? e.action}
            {e.target_label ? ` · ${e.target_label}` : ''}
          </span>
          {e.changes.map((c, i) => (
            <span key={`${c.field}-${i}`} className="small">
              {c.field}: {c.before || '—'} → {c.after || '—'}
            </span>
          ))}
          {e.reason && <span className="pre small">Motivo: {e.reason}</span>}
          <span className="muted small">
            {formatDateTime(e.at)} · {e.actor_name || 'sistema'}
            {e.actor_role ? ` (${HISTORY_ROLES[e.actor_role] ?? e.actor_role})` : ''}
          </span>
        </li>
      ))}
    </ol>
  )
}

function TeamActions({ schoolId }: { schoolId: string }) {
  const state = useAsync(() => auditApi.list({ school_id: schoolId, limit: 100 }).then((r) => r.items ?? []), [schoolId])
  return (
    <Card title="Ações da equipe DIDAX" subtitle="Auditoria do backoffice nesta escola (últimas 100).">
      <Async state={state}>{(items) => <AuditTimeline items={items} />}</Async>
    </Card>
  )
}
