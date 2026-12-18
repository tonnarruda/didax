import { Button, DataTable, type Column } from '@/components'
import { formatCents, formatDate } from '@/utils/format'
import type { Charge } from '../types'
import { monthShort } from '../utils/labels'
import { ChargeStatus } from './ChargeStatus'

/** Mensalidades da escola. Valor = receita contratada; Recebido = pagamentos registrados. */
export function ChargesTable({ charges, onAdjust }: { charges: Charge[]; onAdjust?: (c: Charge) => void }) {
  const columns: Column<Charge>[] = [
    {
      key: 'period',
      header: 'Mês',
      sortValue: (c) => c.period,
      render: (c) => (
        <>
          {monthShort(c.period)}
          {c.previous_price && <span className="cell-sub">valor da versão anterior</span>}
        </>
      ),
    },
    { key: 'due', header: 'Vencimento', sortValue: (c) => c.due_on, render: (c) => formatDate(c.due_on) },
    { key: 'amount', header: 'Valor contratado', align: 'right', render: (c) => <span className="num">{formatCents(c.amount_cents)}</span> },
    {
      key: 'adjusted',
      header: 'Desconto/isenção',
      align: 'right',
      render: (c) => <span className="num">{c.adjusted_cents ? formatCents(c.adjusted_cents) : '—'}</span>,
    },
    { key: 'paid', header: 'Recebido', align: 'right', render: (c) => <span className="num">{formatCents(c.paid_cents)}</span> },
    { key: 'balance', header: 'Falta receber', align: 'right', render: (c) => <span className="num">{c.balance_cents > 0 ? formatCents(c.balance_cents) : '—'}</span> },
    {
      key: 'status',
      header: 'Situação',
      render: (c) => (
        <>
          <ChargeStatus charge={c} />
          {c.status === 'cancelada' && c.cancel_reason && <span className="cell-sub">{c.cancel_reason}</span>}
        </>
      ),
    },
  ]
  if (onAdjust)
    columns.push({
      key: 'actions',
      header: 'Ações',
      render: (c) =>
        c.balance_cents > 0 && c.status !== 'cancelada' ? (
          <Button variant="ghost" onClick={() => onAdjust(c)} aria-label={`Desconto ou isenção em ${monthShort(c.period)}`}>
            Desconto/isenção
          </Button>
        ) : null,
    })
  return <DataTable columns={columns} rows={charges} rowKey={(c) => c.id} empty="Nenhuma mensalidade." pageSize={24} />
}
