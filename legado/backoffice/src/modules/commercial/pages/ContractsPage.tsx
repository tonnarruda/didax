import { useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { DataTable, EmptyState, FilterBar, MetricCard, PageHeader, SearchInput, SelectFilter, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { ChargeStatus } from '../components/ChargeStatus'
import { commercialApi } from '../services/api'
import type { BillingCharge } from '../types'
import { CHARGE_STATUS, monthShort } from '../utils/labels'

const STATUS_OPTIONS = [
  ...(['vencida', 'a_vencer', 'paga', 'isenta', 'cancelada'] as const).map((s) => ({ value: s, label: CHARGE_STATUS[s].label })),
  { value: 'parcial', label: 'Paga em parte' },
]

/**
 * Contratos e mensalidades de todas as escolas (GET /billing). Valor de
 * mensalidade é receita contratada; "recebido" é só o que tem pagamento
 * registrado (§3.4).
 */
export function ContractsPage() {
  const navigate = useNavigate()
  const { data, error, loading, reload } = useAsync(() => commercialApi.billing(), [])
  const [status, setStatus] = useState('')
  const [period, setPeriod] = useState('')
  const [q, setQ] = useState('')

  const periods = useMemo(() => [...new Set((data?.items ?? []).map((c) => c.period))].sort(), [data])
  const rows = useMemo(() => {
    const text = q.trim().toLowerCase()
    return (data?.items ?? []).filter(
      (c) =>
        (!status || (status === 'parcial' ? c.partial : c.status === status)) &&
        (!period || c.period === period) &&
        (!text || (c.school_name || c.school_id).toLowerCase().includes(text)),
    )
  }, [data, status, period, q])

  const columns: Column<BillingCharge>[] = [
    {
      key: 'school',
      header: 'Escola',
      sortValue: (c) => c.school_name || c.school_id,
      render: (c) => (
        <Link to={`/comercial/contratos/${encodeURIComponent(c.school_id)}`} state={{ schoolName: c.school_name }} onClick={(e) => e.stopPropagation()}>
          {c.school_name || c.school_id}
        </Link>
      ),
    },
    { key: 'period', header: 'Mês', sortValue: (c) => c.period, render: (c) => monthShort(c.period) },
    { key: 'due', header: 'Vencimento', sortValue: (c) => c.due_on, render: (c) => formatDate(c.due_on) },
    {
      key: 'amount',
      header: 'Valor contratado',
      align: 'right',
      sortValue: (c) => c.amount_cents - c.adjusted_cents,
      render: (c) => (
        <span className="num">
          {formatCents(c.amount_cents - c.adjusted_cents)}
          {c.adjusted_cents > 0 && <span className="cell-sub">com desconto de {formatCents(c.adjusted_cents)}</span>}
        </span>
      ),
    },
    { key: 'paid', header: 'Recebido', align: 'right', sortValue: (c) => c.paid_cents, render: (c) => <span className="num">{formatCents(c.paid_cents)}</span> },
    {
      key: 'balance',
      header: 'Falta receber',
      align: 'right',
      sortValue: (c) => c.balance_cents,
      render: (c) => <span className="num">{c.balance_cents > 0 ? formatCents(c.balance_cents) : '—'}</span>,
    },
    { key: 'status', header: 'Situação', sortValue: (c) => c.status, render: (c) => <ChargeStatus charge={c} /> },
  ]

  const t = data?.totals
  const filtered = !!(status || period || q)
  return (
    <>
      <PageHeader
        title="Contratos"
        subtitle="Mensalidades dos contratos de todas as escolas. A cobrança é emitida fora do DIDAX; aqui fica a receita contratada e o que já foi recebido."
      />
      {t && (
        <div className="grid grid--metrics">
          <MetricCard label="Contratos vigentes" value={formatNumber(t.contracts)} hint="escolas com contrato" />
          <MetricCard label="Receita contratada no mês" value={formatCents(t.due_month_cents)} hint="soma das mensalidades do mês" />
          <MetricCard label="Recebido no mês" value={formatCents(t.paid_month_cents)} hint="pagamentos registrados no mês" />
          <MetricCard label="Receita contratada prevista" value={formatCents(t.forecast_cents)} hint="próximos 3 meses (não é recebimento)" />
          <MetricCard label="Vencido em aberto" value={formatCents(t.overdue_cents)} hint="de todos os meses" />
        </div>
      )}
      <FilterBar>
        <SearchInput value={q} onChange={setQ} placeholder="Buscar escola" label="Buscar por escola" />
        <SelectFilter label="Situação" value={status} onChange={setStatus} options={STATUS_OPTIONS} allLabel="Todas" />
        <SelectFilter label="Mês" value={period} onChange={setPeriod} options={periods.map((p) => ({ value: p, label: monthShort(p) }))} />
      </FilterBar>
      <DataTable
        columns={columns}
        rows={data ? rows : undefined}
        rowKey={(c) => c.id}
        loading={loading}
        error={error}
        onRetry={reload}
        onRowClick={(c) => navigate(`/comercial/contratos/${encodeURIComponent(c.school_id)}`, { state: { schoolName: c.school_name } })}
        empty={
          filtered ? (
            <EmptyState title="Nenhuma mensalidade com esses filtros" />
          ) : (
            <EmptyState
              title="Nenhuma mensalidade ainda"
              message="As mensalidades aparecem quando uma escola ganha contrato: pela proposta aceita ou pelo cadastro direto no contrato da escola."
            />
          )
        }
      />
    </>
  )
}
