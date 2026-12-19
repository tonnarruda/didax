import { DataTable, StatusBadge, type Column } from '@/components'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import type { Contract } from '../types'
import { CONTRACT_STATUS, contractPeriodicity, planLabel } from '../utils/labels'

/** Histórico de alterações: cada versão preserva o valor vigente no seu período (§3.4). */
export function VersionsTable({ versions }: { versions: Contract[] }) {
  const columns: Column<Contract>[] = [
    { key: 'version', header: 'Versão', sortValue: (c) => c.version, render: (c) => `v${c.version}` },
    {
      key: 'status',
      header: 'Situação',
      render: (c) => {
        const st = CONTRACT_STATUS[c.status] ?? { label: c.status, tone: 'neutral' as const }
        return (
          <>
            <StatusBadge tone={st.tone}>{st.label}</StatusBadge>
            {c.status === 'encerrado' && c.end_reason && <span className="cell-sub">{c.end_reason}</span>}
          </>
        )
      },
    },
    { key: 'plan', header: 'Plano', render: (c) => planLabel(c) },
    {
      key: 'value',
      header: 'Valor contratado',
      align: 'right',
      render: (c) => (
        <span className="num">
          {c.annual_cents > 0 ? formatCents(c.annual_cents) : formatCents(c.monthly_cents)}
          <span className="cell-sub">{contractPeriodicity(c).toLowerCase()}</span>
        </span>
      ),
    },
    { key: 'teachers', header: 'Vagas', align: 'right', render: (c) => <span className="num">{c.teachers}</span> },
    {
      key: 'period',
      header: 'Vigência',
      render: (c) => (
        <>
          {formatDate(c.starts_on)} a {formatDate(c.ended_on || c.ends_on)}
        </>
      ),
    },
    {
      key: 'by',
      header: 'Alterado por',
      sortValue: (c) => c.created_at,
      render: (c) => (
        <>
          {c.created_by || '—'}
          <span className="cell-sub">{formatDateTime(c.created_at)}</span>
        </>
      ),
    },
    { key: 'notes', header: 'Condições', render: (c) => c.notes || <span className="muted">—</span> },
  ]
  const sorted = [...versions].sort((a, b) => b.created_at.localeCompare(a.created_at) || b.version - a.version)
  return <DataTable columns={columns} rows={sorted} rowKey={(c) => `${c.id}-${c.version}`} empty="Sem versões anteriores." />
}
