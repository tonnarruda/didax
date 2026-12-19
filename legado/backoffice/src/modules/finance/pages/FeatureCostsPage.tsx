import { useState } from 'react'
import { Card, DataTable, ErrorState, FilterBar, LoadingState, MonthPicker, PageHeader, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { currentMonth, formatNumber, formatPercent } from '@/utils/format'
import { EstimateNotice } from '../components/EstimateNotice'
import { SchoolFilter } from '../components/SchoolFilter'
import { useLastSchools } from '../hooks/useLastSchools'
import { financeApi } from '../services/api'
import type { FeatureSpend } from '../types'
import { featureLabel } from '../utils/labels'
import { formatMicroUSD, perCallLabel, share, spendBRL } from '../utils/money'

/** Custos por funcionalidade (§3.6): custo, execuções, custo médio e participação. */
export function FeatureCostsPage() {
  const [period, setPeriod] = useState(currentMonth())
  const [school, setSchool] = useState('')
  const spend = useAsync(() => financeApi.aiSpend(period, school), [period, school])
  const schools = useLastSchools(spend.data)
  const total = spend.data?.total.cost_cents ?? 0

  const columns: Column<FeatureSpend>[] = [
    { key: 'feature', header: 'Funcionalidade', render: (f) => featureLabel(f.feature), sortValue: (f) => featureLabel(f.feature).toLowerCase() },
    {
      key: 'cost',
      header: 'Custo (estimado)',
      render: (f) => (
        <>
          {spendBRL(f.cost_cents, f.cost_micro_usd)}
          <div className="cell-sub">{formatMicroUSD(f.cost_micro_usd)}</div>
        </>
      ),
      sortValue: (f) => f.cost_cents,
      align: 'right',
    },
    { key: 'calls', header: 'Execuções', render: (f) => formatNumber(f.calls), sortValue: (f) => f.calls, align: 'right' },
    { key: 'avg', header: 'Custo médio por execução', render: (f) => perCallLabel(f.cost_cents, f.calls), sortValue: (f) => (f.calls ? f.cost_cents / f.calls : 0), align: 'right' },
    { key: 'share', header: 'Participação no custo', render: (f) => formatPercent(share(f.cost_cents, total)), sortValue: (f) => f.cost_cents, align: 'right' },
    {
      key: 'errors',
      header: 'Falhas',
      render: (f) => (
        <>
          {formatNumber(f.errors)}
          {f.refunds > 0 && <div className="cell-sub">{f.refunds} usos devolvidos</div>}
        </>
      ),
      sortValue: (f) => f.errors,
      align: 'right',
    },
  ]

  return (
    <>
      <PageHeader title="Custos por funcionalidade" subtitle="Quanto cada funcionalidade de IA custou no mês." />
      <FilterBar>
        <MonthPicker value={period} onChange={(v) => v && setPeriod(v)} />
        <SchoolFilter value={school} onChange={setSchool} schools={schools} />
      </FilterBar>
      <EstimateNotice />
      {spend.loading && !spend.data ? (
        <LoadingState />
      ) : spend.error ? (
        <ErrorState message={spend.error} onRetry={spend.reload} />
      ) : (
        <Card title="Por funcionalidade">
          <p className="muted">Execuções contam toda chamada ao modelo, com ou sem sucesso. O custo médio divide o custo do mês pelas execuções.</p>
          <DataTable columns={columns} rows={spend.data?.features} rowKey={(f) => f.feature} empty="Nenhum uso de IA no mês." />
        </Card>
      )}
    </>
  )
}
