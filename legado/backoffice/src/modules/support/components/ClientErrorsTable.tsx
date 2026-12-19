import { DataTable, type Column } from '@/components'
import { formatDateTime, formatNumber } from '@/utils/format'
import { REFUSAL_LABELS, type ClientErrorGroup } from '../types'

const columns: Column<ClientErrorGroup>[] = [
  { key: 'route', header: 'Rota', sortValue: (r) => r.route, render: (r) => <code style={{ wordBreak: 'break-all' }}>{r.route}</code> },
  {
    key: 'reason',
    header: 'Motivo',
    sortValue: (r) => r.status,
    render: (r) => (
      <>
        <strong>{REFUSAL_LABELS[r.code] ?? (r.code || 'Recusado')}</strong> · {r.status}
      </>
    ),
  },
  { key: 'count', header: 'Pedidos', align: 'right', sortValue: (r) => r.count, render: (r) => formatNumber(r.count) },
  { key: 'schools', header: 'Escolas', align: 'right', sortValue: (r) => r.schools, render: (r) => formatNumber(r.schools) },
  { key: 'last', header: 'Último', sortValue: (r) => r.last_at, render: (r) => formatDateTime(r.last_at) },
]

/** Pedidos recusados (4xx). Um a um são uso normal; o que importa é o pico. */
export function ClientErrorsTable({ rows }: { rows: ClientErrorGroup[] | null }) {
  if (rows === null) return <p className="muted">O registro atual não conta pedidos recusados (4xx).</p>
  return (
    <DataTable
      columns={columns}
      rows={rows}
      rowKey={(r) => `${r.method}|${r.route}|${r.status}|${r.code}`}
      empty="Nenhum pedido recusado na janela escolhida."
    />
  )
}
