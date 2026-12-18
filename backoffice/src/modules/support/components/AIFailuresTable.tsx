import { DataTable, type Column } from '@/components'
import { formatNumber, formatPercent } from '@/utils/format'
import { formatMicroUSD } from '../services/format'
import { AI_FEATURE_LABELS, type AIQualityRow } from '../types'

const columns: Column<AIQualityRow>[] = [
  { key: 'feature', header: 'Funcionalidade', sortValue: (r) => AI_FEATURE_LABELS[r.feature] ?? r.feature, render: (r) => AI_FEATURE_LABELS[r.feature] ?? r.feature },
  { key: 'calls', header: 'Chamadas', align: 'right', sortValue: (r) => r.calls, render: (r) => formatNumber(r.calls) },
  { key: 'errors', header: 'Falhas', align: 'right', sortValue: (r) => r.errors, render: (r) => (r.errors > 0 ? <strong>{formatNumber(r.errors)}</strong> : '0') },
  { key: 'rate', header: 'Taxa de falha', align: 'right', sortValue: (r) => r.failure_rate ?? -1, render: (r) => formatPercent(r.failure_rate) },
  { key: 'cost', header: 'Custo médio por chamada', align: 'right', render: (r) => formatMicroUSD(r.avg_cost_micro_usd) },
]

/** Falhas nas chamadas de IA por funcionalidade (do registro de chamadas). */
export function AIFailuresTable({ rows }: { rows: AIQualityRow[] }) {
  const withCalls = [...rows].filter((r) => r.calls > 0).sort((a, b) => b.errors - a.errors || b.calls - a.calls)
  return <DataTable columns={columns} rows={withCalls} rowKey={(r) => r.feature} empty="Nenhuma chamada de IA no período." />
}
