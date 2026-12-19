import { useMemo, useState } from 'react'
import { Card, DataTable, ErrorState, LoadingState, PageHeader, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatNumber } from '@/utils/format'
import { RF001Pending } from '../components/RF001Pending'
import { aiApi } from '../services/api'
import type { AICatalog, AIDashboard } from '../types'
import { featureLabel } from '../utils/labels'

interface ModelRow {
  model: string
  provider: string
  priced: boolean
  tasks: string[]
  isDefault: boolean
  calls30d: number | null
}

const providerName = (catalog: AICatalog, id: string) => catalog.providers.find((p) => p.id === id)?.name ?? id

/** Modelos da tabela de preços + os configurados nas tarefas + os vistos no uso real. */
function buildRows(catalog: AICatalog, usage: AIDashboard | undefined): ModelRow[] {
  const rows = new Map<string, ModelRow>()
  const row = (model: string, provider: string) => {
    let r = rows.get(model)
    if (!r) {
      r = { model, provider: providerName(catalog, provider), priced: false, tasks: [], isDefault: model === catalog.default_model, calls30d: usage ? 0 : null }
      rows.set(model, r)
    }
    return r
  }
  for (const p of catalog.prices) row(p.model, p.provider).priced = true
  for (const t of catalog.tasks) row(t.model, t.provider).tasks.push(t.task)
  if (catalog.default_model) row(catalog.default_model, 'anthropic')
  for (const m of usage?.ai_by_model ?? []) row(m.model, 'anthropic').calls30d = m.count
  return [...rows.values()]
}

const columns: Column<ModelRow>[] = [
  {
    key: 'model',
    header: 'Modelo',
    render: (r) => (
      <>
        <code>{r.model}</code>
        {r.isDefault && <div className="cell-sub">Modelo padrão (AI_MODEL)</div>}
      </>
    ),
    sortValue: (r) => r.model,
  },
  { key: 'provider', header: 'Provedor', render: (r) => r.provider },
  {
    key: 'use',
    header: 'Em uso pelas funcionalidades',
    render: (r) =>
      r.tasks.length ? (
        <>
          <StatusBadge tone="ok">Em uso</StatusBadge>
          <div className="cell-sub">{r.tasks.map(featureLabel).join(', ')}</div>
        </>
      ) : (
        <StatusBadge>Não configurado</StatusBadge>
      ),
    sortValue: (r) => r.tasks.length,
  },
  { key: 'price', header: 'Preço', render: (r) => (r.priced ? <StatusBadge tone="info">Com preço vigente</StatusBadge> : <StatusBadge tone="warn">Sem preço</StatusBadge>) },
  { key: 'calls', header: 'Chamadas (30 dias)', render: (r) => (r.calls30d == null ? '—' : formatNumber(r.calls30d)), sortValue: (r) => r.calls30d ?? -1, align: 'right' },
]

/** Modelos (§3.5): o que a API conhece hoje, não um catálogo cadastrado. */
export function ModelsPage() {
  const catalog = useAsync(() => aiApi.catalog(), [])
  const usage = useAsync(() => aiApi.dashboard(), [])
  const [onlyConfigured, setOnlyConfigured] = useState(false)
  const allRows = useMemo(() => (catalog.data ? buildRows(catalog.data, usage.data) : undefined), [catalog.data, usage.data])
  // Configurado = modelo padrão (AI_MODEL) ou usado por alguma funcionalidade.
  const rows = useMemo(() => (onlyConfigured ? allRows?.filter((r) => r.isDefault || r.tasks.length > 0) : allRows), [allRows, onlyConfigured])

  return (
    <>
      <PageHeader title="Modelos" subtitle="Modelos conhecidos pela API: os da tabela de preços, os configurados nas funcionalidades e os vistos no uso real." />
      {usage.error && <p className="notice">Uso dos últimos 30 dias indisponível: {usage.error}</p>}
      <Card>
        <label className="check-filter">
          <input type="checkbox" checked={onlyConfigured} onChange={(e) => setOnlyConfigured(e.target.checked)} />
          Mostrar somente os configurados (modelo padrão e os usados pelas funcionalidades)
          {allRows && rows && <span className="muted"> · {rows.length} de {allRows.length}</span>}
        </label>
        {catalog.loading && !catalog.data ? (
          <LoadingState />
        ) : catalog.error ? (
          <ErrorState message={catalog.error} onRetry={catalog.reload} />
        ) : (
          <DataTable columns={columns} rows={rows} rowKey={(r) => r.model} empty="Nenhum modelo conhecido." />
        )}
      </Card>
      <RF001Pending
        title="Catálogo de modelos (nome de exibição, modalidades, contexto máximo, situação, data de cadastro)"
        what="A API não guarda esses atributos: só o identificador do modelo, o preço de lista e a tarefa que o usa."
      />
    </>
  )
}
