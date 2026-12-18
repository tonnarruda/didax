import { useState } from 'react'
import { Button, ConfirmDialog, DataTable, ErrorState, FilterBar, FormField, LoadingState, MetricCard, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { formatNumber } from '@/utils/format'
import { financeApi } from '../services/api'
import type { FairUsePerson } from '../types'
import { featureLabel } from '../utils/labels'
import { formatMicroUSD } from '../utils/money'
import { parseAmount } from './AnthropicBalanceCard'

const columns: Column<FairUsePerson>[] = [
  {
    key: 'name',
    header: 'Pessoa',
    render: (p) => (
      <>
        {p.name || (p.user_id ? p.user_id : 'Tarefa do sistema')}
        <div className="cell-sub">{p.school_name}</div>
      </>
    ),
    sortValue: (p) => (p.name || '').toLowerCase(),
  },
  { key: 'calls', header: 'Chamadas', render: (p) => formatNumber(p.calls), sortValue: (p) => p.calls, align: 'right' },
  { key: 'cost', header: 'Custo real (US$)', render: (p) => formatMicroUSD(p.cost_micro_usd), sortValue: (p) => p.cost_micro_usd, align: 'right' },
  { key: 'top', header: 'Maior custo', render: (p) => featureLabel(p.features[0]?.feature) },
  { key: 'over', header: 'Limite', render: (p) => (p.over ? <StatusBadge tone="danger">Acima do limite</StatusBadge> : <StatusBadge tone="ok">Dentro</StatusBadge>), sortValue: (p) => (p.over ? 1 : 0) },
]

/** Uso justo (SPEC-022): custo por pessoa no mês contra o limite mensal em US$. */
export function FairUsePanel({ period }: { period: string }) {
  const report = useAsync(() => financeApi.fairUse(period), [period])
  const [editing, setEditing] = useState(false)
  const [value, setValue] = useState('')
  const [error, setError] = useState<string>()
  const [confirm, setConfirm] = useState(false)
  const parsed = parseAmount(value)

  const save = useMutation((usd: number) => financeApi.setFairUseThreshold(usd), {
    success: 'Limite de uso justo atualizado.',
    onDone: () => {
      setConfirm(false)
      setEditing(false)
      report.reload()
    },
  })
  const exportCsv = useMutation((p: string) => financeApi.downloadFairUseCsv(p))

  const d = report.data
  if (report.loading && !d) return <LoadingState />
  if (report.error) return <ErrorState message={report.error} onRetry={report.reload} />
  if (!d) return null

  return (
    <>
      <FilterBar
        actions={
          <>
            <Button busy={exportCsv.busy} onClick={() => void exportCsv.run(d.period)}>
              Exportar CSV de uso justo
            </Button>
            <Button
              onClick={() => {
                setValue(String(d.threshold_micro_usd / 1e6).replace('.', ','))
                setEditing(true)
              }}
            >
              Alterar limite
            </Button>
          </>
        }
      >
        <span className="muted">Limite mensal por pessoa: {formatMicroUSD(d.threshold_micro_usd)}</span>
      </FilterBar>
      {editing && (
        <form
          className="form-grid"
          aria-label="Alterar limite de uso justo"
          onSubmit={(e) => {
            e.preventDefault()
            if (!Number.isFinite(parsed) || parsed <= 0) return setError('Informe um valor em dólares maior que zero.')
            setError(undefined)
            setConfirm(true)
          }}
        >
          <FormField label="Limite mensal por pessoa (US$)" required error={error}>
            <input className="input" inputMode="decimal" value={value} onChange={(e) => setValue(e.target.value)} />
          </FormField>
          <div className="form-actions">
            <Button variant="ghost" onClick={() => setEditing(false)}>
              Cancelar
            </Button>
            <Button variant="primary" type="submit">
              Revisar
            </Button>
          </div>
        </form>
      )}
      <div className="grid grid--metrics">
        <MetricCard label="Custo real no mês" estimated value={formatMicroUSD(d.cost_micro_usd)} hint={`${formatNumber(d.calls)} chamadas`} />
        <MetricCard label="Pessoas acima do limite" value={formatNumber(d.people.filter((p) => p.over).length)} hint={`de ${formatNumber(d.people.length)} com uso`} />
      </div>
      <DataTable columns={columns} rows={d.people} rowKey={(p) => `${p.school_id}:${p.user_id}`} empty="Ninguém usou IA no mês." />
      <ConfirmDialog
        open={confirm}
        title="Alterar limite de uso justo"
        message={`O limite passa de ${formatMicroUSD(d.threshold_micro_usd)} para ${formatMicroUSD(Math.round(parsed * 1e6))} por pessoa no mês, para todas as escolas.`}
        confirmLabel="Alterar limite"
        busy={save.busy}
        onCancel={() => setConfirm(false)}
        onConfirm={() => void save.run(parsed)}
      />
    </>
  )
}
