import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { Card, DataTable, ErrorState, FilterBar, LoadingState, MetricCard, MonthPicker, PageHeader, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { currentMonth, formatCents, formatMonth, formatPercent } from '@/utils/format'
import { EstimateNotice } from '../components/EstimateNotice'
import { OtherCostsPending } from '../components/OtherCostsPending'
import { financeApi } from '../services/api'
import type { BillingCharge } from '../types'
import { contributionMargin, formatMicroUSD, share, spendBRL } from '../utils/money'

interface MonthRow {
  period: string
  due: number
  paid: number
  open: number
}

/** Mensalidades por mês (sem as canceladas): valor devido, pago e em aberto. */
function byMonth(items: BillingCharge[]): MonthRow[] {
  const map = new Map<string, MonthRow>()
  for (const ch of items) {
    if (ch.cancelled_on) continue
    const r = map.get(ch.period) ?? { period: ch.period, due: 0, paid: 0, open: 0 }
    r.due += ch.amount_cents - ch.adjusted_cents
    r.paid += ch.paid_cents
    r.open += ch.balance_cents
    map.set(ch.period, r)
  }
  return [...map.values()].sort((a, b) => b.period.localeCompare(a.period))
}

const monthColumns: Column<MonthRow>[] = [
  { key: 'period', header: 'Mês', render: (r) => formatMonth(r.period), sortValue: (r) => r.period },
  { key: 'due', header: 'Cobrado (contratado)', render: (r) => formatCents(r.due), sortValue: (r) => r.due, align: 'right' },
  { key: 'paid', header: 'Recebido', render: (r) => formatCents(r.paid), sortValue: (r) => r.paid, align: 'right' },
  { key: 'open', header: 'Em aberto', render: (r) => formatCents(r.open), sortValue: (r) => r.open, align: 'right' },
]

/** Visão geral financeira (§3.6): receita contratada, custo de IA e margem estimada. */
export function FinanceOverviewPage() {
  const [period, setPeriod] = useState(currentMonth())
  const spend = useAsync(() => financeApi.aiSpend(period), [period])
  const billing = useAsync(() => financeApi.billing(), [])
  const months = useMemo(() => byMonth(billing.data?.items ?? []), [billing.data])

  const d = spend.data
  const margin = d ? contributionMargin(d.revenue_cents, d.total.cost_cents) : null

  return (
    <>
      <PageHeader title="Financeiro e Custos" subtitle="Receita contratada, custos variáveis de IA e margem de contribuição estimada." />
      <FilterBar>
        <MonthPicker value={period} onChange={(v) => v && setPeriod(v)} />
      </FilterBar>
      <EstimateNotice />

      {spend.loading && !d ? (
        <LoadingState />
      ) : spend.error ? (
        <ErrorState message={spend.error} onRetry={spend.reload} />
      ) : d ? (
        <section className="grid grid--metrics" aria-label="Indicadores do mês">
          <MetricCard
            label="Receita contratada"
            value={formatCents(d.revenue_cents)}
            hint="Soma do valor mensal dos contratos vigentes. Não é valor recebido."
          />
          <MetricCard
            label="Custos de IA"
            estimated
            value={spendBRL(d.total.cost_cents, d.total.cost_micro_usd)}
            hint={`${formatMicroUSD(d.total.cost_micro_usd)} em ${formatMonth(d.period)}`}
            to="/financeiro/consumo"
          />
          <MetricCard
            label="Margem de contribuição"
            estimated
            value={margin == null ? '—' : formatCents(margin)}
            hint={margin == null ? 'Sem contrato vigente: não há receita contratada.' : `${formatPercent(share(margin, d.revenue_cents))} da receita contratada`}
            to="/financeiro/rentabilidade"
          />
          {d.current && (
            <MetricCard
              label="Custo de IA projetado no mês"
              estimated
              value={formatCents(d.projection_cents)}
              hint={`Ritmo de ${d.days_elapsed} de ${d.days_in_month} dias`}
            />
          )}
        </section>
      ) : null}

      <OtherCostsPending />

      <Card title="Cobranças do mês corrente">
        {billing.loading && !billing.data ? (
          <LoadingState />
        ) : billing.error ? (
          <ErrorState message={billing.error} onRetry={billing.reload} />
        ) : billing.data ? (
          <div className="grid grid--metrics">
            <MetricCard label="Devido no mês" value={formatCents(billing.data.totals.due_month_cents)} hint={`${billing.data.totals.contracts} contratos vigentes`} />
            <MetricCard label="Recebido no mês" value={formatCents(billing.data.totals.paid_month_cents)} hint="Pagamentos registrados com data no mês" />
            <MetricCard label="Em atraso" value={formatCents(billing.data.totals.overdue_cents)} hint="Saldo das mensalidades vencidas" />
            <MetricCard label="Previsto (3 meses)" value={formatCents(billing.data.totals.forecast_cents)} hint="Saldo das próximas mensalidades" />
          </div>
        ) : null}
      </Card>

      <Card title="Evolução mensal das cobranças">
        <p className="muted">
          Mensalidades geradas pelos contratos, por mês de referência. O custo de IA mês a mês está em <Link to="/financeiro/consumo">Consumo de IA</Link>{' '}
          (escolha o mês); a API ainda não devolve a série histórica de custos num só relatório.
        </p>
        <DataTable
          columns={monthColumns}
          rows={billing.data ? months : undefined}
          rowKey={(r) => r.period}
          loading={billing.loading}
          error={billing.error}
          onRetry={billing.reload}
          empty="Nenhuma mensalidade gerada ainda."
          pageSize={12}
        />
      </Card>
    </>
  )
}
