import { Button, DataTable, StatusBadge, type Column } from '@/components'
import { formatCents, formatDate, formatDateTime } from '@/utils/format'
import type { Charge, LedgerEntry } from '../types'
import { ENTRY_KIND, monthShort } from '../utils/labels'

/** Pagamentos (recebimentos), descontos/isenções e estornos registrados. */
export function EntriesTable({ entries, charges, onReverse }: { entries: LedgerEntry[]; charges: Charge[]; onReverse?: (e: LedgerEntry) => void }) {
  const periodOf = (id: string) => monthShort(charges.find((c) => c.id === id)?.period ?? id)
  const columns: Column<LedgerEntry>[] = [
    { key: 'on', header: 'Data', sortValue: (e) => e.paid_on || e.created_at, render: (e) => formatDate(e.paid_on || e.created_at) },
    {
      key: 'kind',
      header: 'Tipo',
      render: (e) => (
        <>
          {ENTRY_KIND[e.kind] ?? e.kind}
          {e.reversed && (
            <>
              {' '}
              <StatusBadge tone="neutral">Estornado</StatusBadge>
            </>
          )}
        </>
      ),
    },
    { key: 'amount', header: 'Valor', align: 'right', render: (e) => <span className="num">{e.amount_cents ? formatCents(e.amount_cents) : '—'}</span> },
    {
      key: 'to',
      header: 'Mensalidades',
      render: (e) =>
        e.kind === 'ajuste' && e.charge_id
          ? periodOf(e.charge_id)
          : e.allocations?.length
            ? e.allocations.map((a) => `${periodOf(a.charge_id)}: ${formatCents(a.cents)}`).join(' · ')
            : '—',
    },
    { key: 'note', header: 'Observação', render: (e) => e.note || <span className="muted">—</span> },
    {
      key: 'by',
      header: 'Registrado por',
      render: (e) => (
        <>
          {e.created_by || '—'}
          <span className="cell-sub">{formatDateTime(e.created_at)}</span>
        </>
      ),
    },
  ]
  if (onReverse)
    columns.push({
      key: 'actions',
      header: 'Ações',
      render: (e) =>
        (e.kind === 'pagamento' || e.kind === 'ajuste') && !e.reversed ? (
          <Button variant="ghost" onClick={() => onReverse(e)}>
            Estornar
          </Button>
        ) : null,
    })
  return <DataTable columns={columns} rows={entries} rowKey={(e) => e.id} empty="Nenhum pagamento ou ajuste registrado." />
}
