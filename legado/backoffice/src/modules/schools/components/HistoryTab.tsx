import { useState } from 'react'
import { DataTable, FilterBar, SelectFilter, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDateTime } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { HistoryEntry } from '../types'
import { HISTORY_ACTION, HISTORY_GROUPS, HISTORY_ORIGIN, HISTORY_ROLE, HISTORY_WINDOWS } from '../utils/labels'

function changeText({ before, after }: { before: string; after: string }) {
  if (!before) return after
  if (!after) return `${before} → removido`
  return `${before} → ${after}`
}

const columns: Column<HistoryEntry>[] = [
  { key: 'at', header: 'Quando', sortValue: (e) => e.at, render: (e) => formatDateTime(e.at) },
  {
    key: 'who',
    header: 'Quem',
    render: (e) => (
      <>
        {e.actor_name}
        <div className="cell-sub">{HISTORY_ROLE[e.actor_role] ?? e.actor_role}</div>
      </>
    ),
  },
  {
    key: 'action',
    header: 'Alteração',
    render: (e) => (
      <>
        {HISTORY_ACTION[e.action] ?? e.action}
        {e.origin && e.origin !== 'app' && <div className="cell-sub">{HISTORY_ORIGIN[e.origin] ?? e.origin}</div>}
      </>
    ),
  },
  { key: 'target', header: 'Onde', render: (e) => e.target_label || '—' },
  {
    key: 'changes',
    header: 'O que mudou',
    render: (e) => (
      <>
        {(e.changes ?? []).map((c) => (
          <div key={c.field}>
            <span className="muted">{c.field}:</span> {changeText(c)}
          </div>
        ))}
        {e.reason && <div>Motivo: {e.reason}</div>}
      </>
    ),
  },
]

/**
 * Aba Histórico de atividades: o que os usuários da escola mudaram (notas,
 * avaliações, períodos, calendário), de GET /schools/{id}/history.
 */
export function HistoryTab({ schoolId }: { schoolId: string }) {
  const [group, setGroup] = useState('')
  const [days, setDays] = useState('30')
  const { data, error, loading, reload } = useAsync(() => schoolsApi.history(schoolId, { group, days: Number(days) }), [schoolId, group, days])
  return (
    <>
      <FilterBar>
        <SelectFilter label="Tipo de alteração" value={group} onChange={setGroup} allLabel="Todas as alterações" options={HISTORY_GROUPS} />
        <label className="filter">
          <span className="filter__label">Período</span>
          <select className="input" value={days} onChange={(e) => setDays(e.target.value)}>
            {HISTORY_WINDOWS.map((w) => (
              <option key={w.value} value={w.value}>
                {w.label}
              </option>
            ))}
          </select>
        </label>
      </FilterBar>
      <DataTable columns={columns} rows={data} rowKey={(e) => e.id} loading={loading} error={error} onRetry={reload} empty="Nenhuma alteração com esses filtros." />
    </>
  )
}
