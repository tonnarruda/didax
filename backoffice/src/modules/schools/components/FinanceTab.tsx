import { Link } from 'react-router-dom'
import { Card, DataTable, ErrorState, LoadingState, MetricCard, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate } from '@/utils/format'
import { schoolsApi } from '../services/api'
import type { Charge, LedgerEntry } from '../types'
import { CHARGE_STATUS, ENTRY_KIND, FINANCE, lookup, monthLabel } from '../utils/labels'

const chargeColumns: Column<Charge>[] = [
  { key: 'period', header: 'Mês', sortValue: (c) => c.period, render: (c) => monthLabel(c.period) },
  { key: 'due', header: 'Vencimento', sortValue: (c) => c.due_on, render: (c) => formatDate(c.due_on) },
  { key: 'amount', header: 'Valor', align: 'right', render: (c) => formatCents(c.amount_cents + (c.adjusted_cents ?? 0)) },
  { key: 'paid', header: 'Pago', align: 'right', render: (c) => formatCents(c.paid_cents) },
  { key: 'balance', header: 'Saldo', align: 'right', render: (c) => formatCents(c.balance_cents) },
  {
    key: 'status',
    header: 'Situação',
    render: (c) => {
      const s = lookup(CHARGE_STATUS, c.status)
      return (
        <>
          <StatusBadge tone={s.tone}>{s.label}</StatusBadge>
          {c.partial && <div className="cell-sub">pagamento parcial</div>}
        </>
      )
    },
  },
]

const entryColumns: Column<LedgerEntry>[] = [
  { key: 'on', header: 'Data', render: (e) => formatDate(e.paid_on) },
  { key: 'kind', header: 'Tipo', render: (e) => ENTRY_KIND[e.kind] ?? e.kind },
  { key: 'amount', header: 'Valor', align: 'right', render: (e) => formatCents(e.amount_cents) },
  { key: 'note', header: 'Observação', render: (e) => (e.reversed ? <span className="muted">Estornado · {e.note}</span> : e.note || '—') },
]

/**
 * Aba Financeiro (somente leitura): resumo e mensalidades da mesma resposta
 * de GET /schools/{id}/contract. Registrar pagamento fica no Comercial.
 */
export function FinanceTab({ schoolId }: { schoolId: string }) {
  const { data, error, loading, reload } = useAsync(() => schoolsApi.contract(schoolId), [schoolId])
  if (loading && !data) return <LoadingState />
  if (error || !data) return <ErrorState message={error} onRetry={reload} />
  const s = data.summary
  const fin = lookup(FINANCE, data.finance)
  return (
    <>
      <p>
        Situação financeira: <StatusBadge tone={fin.tone}>{fin.label}</StatusBadge>{' '}
        <Link to={`/comercial/contratos/${schoolId}`}>Registrar pagamento no Comercial</Link>
      </p>
      <div className="grid grid--metrics">
        <MetricCard label="Contratado" value={formatCents(s?.contracted_cents ?? 0)} />
        <MetricCard label="Recebido" value={formatCents(s?.received_cents ?? 0)} hint="Pagamentos registrados" />
        <MetricCard label="A receber" value={formatCents(s?.to_receive_cents ?? 0)} hint="Ainda não recebido" />
        <MetricCard label="Em atraso" value={formatCents(s?.overdue_cents ?? 0)} />
      </div>
      <Card title="Mensalidades">
        <DataTable columns={chargeColumns} rows={data.charges ?? []} rowKey={(c) => c.id} pageSize={12} empty="Nenhuma mensalidade gerada." />
      </Card>
      <Card title="Pagamentos e ajustes">
        <DataTable columns={entryColumns} rows={(data.entries ?? []).filter((e) => e.kind === 'pagamento' || e.kind === 'ajuste')} rowKey={(e) => e.id} pageSize={12} empty="Nenhum pagamento registrado." />
      </Card>
    </>
  )
}
