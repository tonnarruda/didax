import { DataTable, StatusBadge, type Column, type Tone } from '@/components'
import { formatNumber } from '@/utils/format'
import type { CalibrationFeature } from '../types'
import { formatMicroUSD } from '../utils/format'
import { featureLabel } from '../utils/labels'

const FLAG: Record<string, { label: string; tone: Tone }> = {
  prejuizo: { label: 'Peso baixo: custo acima da referência', tone: 'danger' },
  folga: { label: 'Peso alto: custo abaixo da referência', tone: 'info' },
  sem_cobranca: { label: 'Custo sem crédito cobrado', tone: 'warn' },
}

/** Calibração (SPEC-018 CR-15): custo real por crédito cobrado contra a referência. */
export function CalibrationTable({ features, reference }: { features: CalibrationFeature[]; reference: number }) {
  const columns: Column<CalibrationFeature>[] = [
    { key: 'feature', header: 'Funcionalidade', render: (f) => featureLabel(f.feature), sortValue: (f) => featureLabel(f.feature) },
    { key: 'weight', header: 'Peso', render: (f) => f.weight, sortValue: (f) => f.weight, align: 'right' },
    { key: 'credits', header: 'Créditos cobrados', render: (f) => formatNumber(f.credits), sortValue: (f) => f.credits, align: 'right' },
    { key: 'calls', header: 'Chamadas', render: (f) => formatNumber(f.calls), sortValue: (f) => f.calls, align: 'right' },
    { key: 'cost', header: 'Custo real (estimado)', render: (f) => formatMicroUSD(f.cost_micro_usd), sortValue: (f) => f.cost_micro_usd, align: 'right' },
    { key: 'per', header: 'Custo por crédito', render: (f) => (f.credits ? formatMicroUSD(f.micro_usd_per_credit) : '—'), sortValue: (f) => f.micro_usd_per_credit, align: 'right' },
    {
      key: 'flag',
      header: 'Situação',
      render: (f) => {
        const flag = FLAG[f.flag]
        if (flag) return <StatusBadge tone={flag.tone}>{flag.label}</StatusBadge>
        return f.credits || f.calls ? <StatusBadge tone="ok">Dentro da faixa</StatusBadge> : <StatusBadge>Sem uso</StatusBadge>
      },
    },
    { key: 'suggested', header: 'Peso sugerido', render: (f) => f.suggested, sortValue: (f) => f.suggested, align: 'right' },
  ]
  return (
    <>
      <p className="muted">Referência: {formatMicroUSD(reference)} por crédito. A sugestão vem do custo real dos últimos meses e não muda nada sozinha.</p>
      <DataTable columns={columns} rows={features} rowKey={(f) => f.feature} empty="Sem dados de calibração." pageSize={50} />
    </>
  )
}
