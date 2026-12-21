import { useState } from 'react'
import { opsApi, type AIQualityRow } from '@/api/ops'
import { useAsync } from '@/hooks/useAsync'
import { Async, Badge, Card, DataTable, Kpi, KpiGrid, SelectFilter, type Column, type Tone } from '@/ui'
import { formatNumber, formatPercent } from '@/utils/format'
import { featureLabel, formatMicroUSD } from '../ai/aiFormat'
import { AI_PERIODS } from './labels'

function failureTone(rate: number | null): Tone {
  if (rate == null) return 'neutral'
  if (rate >= 0.2) return 'danger'
  if (rate >= 0.05) return 'warn'
  return 'ok'
}

const columns: Column<AIQualityRow>[] = [
  { key: 'feature', header: 'Funcionalidade', primary: true, sort: (r) => featureLabel(r.feature), csv: (r) => featureLabel(r.feature), render: (r) => <span className="cell-title">{featureLabel(r.feature)}</span> },
  { key: 'calls', header: 'Chamadas', align: 'right', sort: (r) => r.calls, csv: (r) => r.calls, render: (r) => formatNumber(r.calls) },
  { key: 'errors', header: 'Falhas', align: 'right', sort: (r) => r.errors, csv: (r) => r.errors, render: (r) => formatNumber(r.errors) },
  {
    key: 'failure', header: 'Taxa de falha', sort: (r) => r.failure_rate ?? -1, csv: (r) => (r.failure_rate == null ? '' : (r.failure_rate * 100).toFixed(1)),
    render: (r) => (r.failure_rate == null ? <span className="muted">—</span> : <Badge tone={failureTone(r.failure_rate)}>{formatPercent(r.failure_rate)}</Badge>),
  },
  { key: 'cost', header: 'Custo médio', align: 'right', sort: (r) => r.avg_cost_micro_usd ?? -1, csv: (r) => (r.avg_cost_micro_usd == null ? '' : (r.avg_cost_micro_usd / 1e6).toFixed(4)), render: (r) => formatMicroUSD(r.avg_cost_micro_usd), hideOnMobile: true },
  {
    key: 'approval', header: 'Aproveitamento', hideOnMobile: true, sort: (r) => r.approval ?? -1, csv: (r) => (r.approval == null ? '' : (r.approval * 100).toFixed(1)),
    render: (r) => (r.calls_only || r.approval == null ? <span className="muted">—</span> : `${formatPercent(r.approval)} publicado`),
  },
]

/** Qualidade e falhas da IA (RF-010): chamadas, falhas, custo médio e aproveitamento por funcionalidade. */
export function AIQualitySection() {
  const [days, setDays] = useState('30')
  const state = useAsync(() => opsApi.aiQuality(Number(days)), [days])
  return (
    <Card
      title="Falhas e qualidade da IA"
      subtitle="Do registro de chamadas. Aproveitamento: parte do conteúdo gerado que o professor publicou."
      actions={<SelectFilter label="Período" value={days} onChange={setDays} options={AI_PERIODS} allLabel={null} />}
    >
      <Async state={state}>
        {(q) => (
          <div className="stack">
            <KpiGrid>
              <Kpi label="Chamadas de IA" value={formatNumber(q.total.calls)} />
              <Kpi label="Falhas" value={formatNumber(q.total.errors)} tone={q.total.errors ? 'warn' : undefined} />
              <Kpi label="Taxa de falha" value={formatPercent(q.total.failure_rate)} tone={failureTone(q.total.failure_rate) === 'danger' ? 'danger' : failureTone(q.total.failure_rate) === 'warn' ? 'warn' : undefined} />
              <Kpi label="Custo médio por chamada" value={formatMicroUSD(q.total.avg_cost_micro_usd)} />
            </KpiGrid>
            <DataTable columns={columns} rows={q.rows} rowKey={(r) => r.feature} pageSize={50} exportName={`qualidade-ia-${q.days}d`} emptyTitle="Sem chamadas de IA no período" />
          </div>
        )}
      </Async>
    </Card>
  )
}
