import { useMemo, useState } from 'react'
import { Card, DataTable, ErrorState, FilterBar, LoadingState, MetricCard, MonthPicker, PageHeader, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { currentMonth, formatMonth, formatNumber } from '@/utils/format'
import { AnthropicBalanceCard } from '../components/AnthropicBalanceCard'
import { EstimateNotice } from '../components/EstimateNotice'
import { SchoolFilter } from '../components/SchoolFilter'
import { spendColumns } from '../components/SpendColumns'
import { useLastSchools } from '../hooks/useLastSchools'
import { financeApi } from '../services/api'
import type { ModelSpend, SpendLine } from '../types'
import { providerOf } from '../utils/labels'
import { formatMicroUSD, spendBRL } from '../utils/money'

interface ProviderRow extends SpendLine {
  provider: string
  models: number
}

const SUMMED = ['calls', 'errors', 'input_tokens', 'output_tokens', 'cache_read_tokens', 'cache_write_tokens', 'cost_micro_usd', 'cost_cents', 'error_cost_micro_usd', 'error_cost_cents', 'unpriced', 'refunds', 'refunded_credits'] as const

/** Soma por provedor das linhas por modelo que a API já devolve. */
function byProvider(models: ModelSpend[]): ProviderRow[] {
  const map = new Map<string, ProviderRow>()
  for (const m of models) {
    const p = providerOf(m.model)
    let r = map.get(p)
    if (!r) {
      r = { provider: p, models: 0 } as ProviderRow
      for (const k of SUMMED) r[k] = 0
      map.set(p, r)
    }
    r.models += 1
    for (const k of SUMMED) r[k] += m[k]
  }
  return [...map.values()]
}

const providerColumns: Column<ProviderRow>[] = [
  { key: 'provider', header: 'Provedor', render: (p) => p.provider },
  { key: 'models', header: 'Modelos', render: (p) => p.models, align: 'right' },
  ...spendColumns<ProviderRow>(),
]

const modelColumns: Column<ModelSpend>[] = [
  {
    key: 'model',
    header: 'Modelo',
    render: (m) => (
      <>
        <code>{m.model}</code>
        <div className="cell-sub">{providerOf(m.model)}</div>
      </>
    ),
    sortValue: (m) => m.model,
  },
  ...spendColumns<ModelSpend>(),
  { key: 'saving', header: 'Economia do cache', render: (m) => spendBRL(m.cache_saving_cents, m.cache_saving_micro_usd), sortValue: (m) => m.cache_saving_cents, align: 'right' },
]

/** Consumo de IA (§3.6): por provedor e modelo, tokens, cache, falhas e o que ficou sem preço. */
export function AIConsumptionPage() {
  const [period, setPeriod] = useState(currentMonth())
  const [school, setSchool] = useState('')
  const spend = useAsync(() => financeApi.aiSpend(period, school), [period, school])
  const schools = useLastSchools(spend.data)
  const providers = useMemo(() => byProvider(spend.data?.models ?? []), [spend.data])
  const d = spend.data
  const t = d?.total

  return (
    <>
      <PageHeader title="Consumo de IA" subtitle="Consumo reportado pelo provedor, por modelo, com tokens, cache e falhas." />
      <FilterBar>
        <MonthPicker value={period} onChange={(v) => v && setPeriod(v)} />
        <SchoolFilter value={school} onChange={setSchool} schools={schools} />
      </FilterBar>
      <EstimateNotice />
      {spend.loading && !d ? (
        <LoadingState />
      ) : spend.error ? (
        <ErrorState message={spend.error} onRetry={spend.reload} />
      ) : d && t ? (
        <>
          <section className="grid grid--metrics" aria-label="Totais do mês">
            <MetricCard label="Custo de IA" estimated value={spendBRL(t.cost_cents, t.cost_micro_usd)} hint={`${formatMicroUSD(t.cost_micro_usd)} · ${formatMonth(d.period)}`} />
            <MetricCard label="Chamadas" value={formatNumber(t.calls)} hint={`${formatNumber(t.calls - t.errors)} com sucesso`} />
            <MetricCard
              label="Falhas com consumo"
              estimated
              value={spendBRL(t.error_cost_cents, t.error_cost_micro_usd)}
              hint={`${formatNumber(t.errors)} falhas · ${formatNumber(t.refunds)} usos devolvidos (${formatNumber(t.refunded_credits)} créditos)`}
            />
            <MetricCard label="Operações sem contabilização" value={formatNumber(t.unpriced)} hint="Chamadas de modelo fora da tabela de preços: o custo delas não está somado." />
          </section>
          <Card title="Por provedor">
            <DataTable columns={providerColumns} rows={providers} rowKey={(p) => p.provider} empty="Nenhum consumo no mês." />
          </Card>
          <Card title="Por modelo">
            <DataTable columns={modelColumns} rows={d.models} rowKey={(m) => m.model} empty="Nenhum consumo no mês." />
          </Card>
        </>
      ) : null}
      <AnthropicBalanceCard />
    </>
  )
}
