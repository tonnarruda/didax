import { useMemo, useState } from 'react'
import { Card, DataTable, ErrorState, FilterBar, LoadingState, MetricCard, MonthPicker, PageHeader, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { currentMonth, formatCents, formatPercent } from '@/utils/format'
import { EstimateNotice } from '../components/EstimateNotice'
import { OtherCostsPending } from '../components/OtherCostsPending'
import { financeApi } from '../services/api'
import { contributionMargin, share, spendBRL } from '../utils/money'
import { toSchoolRows, type SchoolCostRow } from '../utils/schoolRows'

const columns: Column<SchoolCostRow>[] = [
  { key: 'school', header: 'Escola', render: (s) => s.school_name, sortValue: (s) => s.school_name.toLowerCase() },
  { key: 'revenue', header: 'Receita contratada', render: (s) => formatCents(s.revenue_cents), sortValue: (s) => s.revenue_cents, align: 'right' },
  { key: 'cost', header: 'Custo variável de IA (estimado)', render: (s) => spendBRL(s.cost_cents, s.cost_micro_usd), sortValue: (s) => s.cost_cents, align: 'right' },
  { key: 'margin', header: 'Margem de contribuição (estimada)', render: (s) => formatCents(s.margin_cents), sortValue: (s) => s.margin_cents ?? 0, align: 'right' },
  {
    key: 'ratio',
    header: 'Margem / receita',
    render: (s) => (
      <>
        {formatPercent(s.margin_ratio)} {s.margin_cents != null && s.margin_cents < 0 && <StatusBadge tone="danger">Negativa</StatusBadge>}
      </>
    ),
    sortValue: (s) => s.margin_ratio ?? 0,
    align: 'right',
  },
]

/**
 * Rentabilidade (§3.6): margem de contribuição estimada por escola. Nunca é
 * apresentada como resultado líquido; receita contratada ≠ recebida.
 */
export function ProfitabilityPage() {
  const [period, setPeriod] = useState(currentMonth())
  const spend = useAsync(() => financeApi.aiSpend(period), [period])
  const all = useMemo(() => toSchoolRows(spend.data?.schools ?? []), [spend.data])
  const withContract = all.filter((r) => r.margin_cents != null)
  const withoutContract = all.filter((r) => r.margin_cents == null)
  const d = spend.data
  const revenue = withContract.reduce((n, r) => n + r.revenue_cents, 0)
  const cost = withContract.reduce((n, r) => n + r.cost_cents, 0)
  const margin = contributionMargin(revenue, cost)
  const noContractCost = withoutContract.reduce((n, r) => n + r.cost_cents, 0)

  return (
    <>
      <PageHeader title="Rentabilidade" subtitle="Margem de contribuição estimada por escola: receita contratada menos custos variáveis de IA." />
      <FilterBar>
        <MonthPicker value={period} onChange={(v) => v && setPeriod(v)} />
      </FilterBar>
      <EstimateNotice />
      {spend.loading && !d ? (
        <LoadingState />
      ) : spend.error ? (
        <ErrorState message={spend.error} onRetry={spend.reload} />
      ) : d ? (
        <>
          <section className="grid grid--metrics" aria-label="Resumo do mês">
            <MetricCard label="Receita contratada (escolas com contrato)" value={formatCents(revenue)} hint="Não é valor recebido." />
            <MetricCard label="Custo variável de IA dessas escolas" estimated value={formatCents(cost)} />
            <MetricCard
              label="Margem de contribuição"
              estimated
              value={margin == null ? '—' : formatCents(margin)}
              hint={margin == null ? 'Nenhuma escola com contrato vigente.' : `${formatPercent(share(margin, revenue))} da receita contratada`}
            />
            <MetricCard label="Custo de IA sem contrato" estimated value={formatCents(noContractCost)} hint={`${withoutContract.length} escolas sem contrato vigente (fora da margem)`} />
          </section>
          <Card title="Por escola com contrato vigente">
            <DataTable columns={columns} rows={withContract} rowKey={(s) => s.school_id} empty="Nenhuma escola com contrato vigente." />
          </Card>
        </>
      ) : null}
      <OtherCostsPending />
    </>
  )
}
