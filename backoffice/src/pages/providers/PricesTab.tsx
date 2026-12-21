import { useCallback, useState } from 'react'
import { aiOpsApi, type ModelPrice, type NewPriceRequest } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { useCan } from '@/permissions/RequirePermission'
import { Async, Badge, Button, Card, DataTable, matches, SearchInput, type Column } from '@/ui'
import { formatDateTime } from '@/utils/format'
import { formatDay, formatPrice, providerLabel, todayBRT } from '../ai/aiFormat'
import { PriceForm } from './PriceForm'

const csvRate = (v: number | undefined) => (v == null ? '' : String(v).replace('.', ','))

function baseColumns(): Column<ModelPrice>[] {
  return [
    {
      key: 'model', header: 'Modelo', primary: true, sort: (p) => `${p.provider}/${p.model}`, csv: (p) => p.model,
      render: (p) => (
        <>
          <span className="cell-title mono">{p.model}</span>
          <span className="cell-sub">{providerLabel(p.provider)}</span>
        </>
      ),
    },
    { key: 'provider', header: 'Provedor', csv: (p) => p.provider, render: (p) => providerLabel(p.provider), hideOnMobile: true },
    { key: 'input', header: 'Entrada', align: 'right', sort: (p) => p.rates.input, csv: (p) => csvRate(p.rates.input), render: (p) => formatPrice(p.rates.input) },
    { key: 'output', header: 'Saída', align: 'right', sort: (p) => p.rates.output, csv: (p) => csvRate(p.rates.output), render: (p) => formatPrice(p.rates.output) },
    { key: 'cr', header: 'Cache leitura', align: 'right', csv: (p) => csvRate(p.rates.cache_read), render: (p) => formatPrice(p.rates.cache_read), hideOnMobile: true },
    { key: 'cw', header: 'Cache escrita', align: 'right', csv: (p) => csvRate(p.rates.cache_write), render: (p) => formatPrice(p.rates.cache_write), hideOnMobile: true },
    {
      key: 'long', header: 'Prompt longo', hideOnMobile: true, csv: (p) => (p.long_prompt ? `>${p.long_prompt_above}: ${csvRate(p.long_prompt.input)}/${csvRate(p.long_prompt.output)}` : ''),
      render: (p) =>
        p.long_prompt ? (
          <span className="small">
            acima de {p.long_prompt_above?.toLocaleString('pt-BR')} tokens: {formatPrice(p.long_prompt.input)} / {formatPrice(p.long_prompt.output)}
          </span>
        ) : (
          <span className="muted">—</span>
        ),
    },
    { key: 'from', header: 'Vigente desde', sort: (p) => p.valid_from, csv: (p) => p.valid_from, render: (p) => (p.valid_from === '2000-01-01' ? 'Desde o início' : formatDay(p.valid_from)) },
  ]
}

/** Preços dos modelos (US$ por milhão de tokens), versionados por vigência: nunca se edita o passado. */
export function PricesTab() {
  const canEdit = useCan('ia_provedores.editar')
  const state = useAsync(() => aiOpsApi.prices(), [])
  const [adding, setAdding] = useState<{ provider: string; model: string } | null>(null)
  const [q, setQ] = useState('')
  const closeForm = useCallback(() => setAdding(null), [])
  const today = todayBRT()

  const save = useMutation((req: NewPriceRequest) => aiOpsApi.addPrice(req), {
    success: 'Preço cadastrado.',
    onDone: () => {
      setAdding(null)
      state.reload()
    },
  })

  const currentIds = new Set((state.data?.current ?? []).map((p) => p.id))
  const statusOf = (p: ModelPrice) => (currentIds.has(p.id) ? 'vigente' : p.valid_from > today ? 'agendado' : 'substituido')

  const currentColumns = baseColumns()
  if (canEdit) {
    currentColumns.push({
      key: 'actions', header: 'Ações',
      render: (p) => (
        <Button size="sm" variant="ghost" onClick={() => setAdding({ provider: p.provider, model: p.model })} aria-label={`Nova versão de ${p.model}`}>
          Nova versão
        </Button>
      ),
    })
  }
  const historyColumns: Column<ModelPrice>[] = [
    ...baseColumns(),
    {
      key: 'status', header: 'Situação', sort: (p) => statusOf(p), csv: (p) => statusOf(p),
      render: (p) => {
        const s = statusOf(p)
        return s === 'vigente' ? <Badge tone="ok">Vigente</Badge> : s === 'agendado' ? <Badge tone="info">Agendado</Badge> : <Badge>Substituído</Badge>
      },
    },
    {
      key: 'by', header: 'Cadastrado', sort: (p) => p.created_at, csv: (p) => p.created_at, hideOnMobile: true,
      render: (p) => (
        <>
          <span>{formatDateTime(p.created_at)}</span>
          <span className="cell-sub">{[p.created_by, p.note].filter(Boolean).join(' · ') || '—'}</span>
        </>
      ),
    },
  ]

  return (
    <Async state={state}>
      {(d) => (
        <>
          <p className="notice">
            Preço é versionado: uma versão nova vale da data de vigência em diante. O custo de cada chamada é gravado na hora, pelo preço em vigor, e <strong>o passado não muda</strong>.
          </p>
          <Card
            title="Preços vigentes"
            subtitle="US$ por milhão de tokens."
            actions={
              canEdit && (
                <Button variant="primary" onClick={() => setAdding({ provider: d.providers[0] ?? '', model: '' })}>
                  Nova versão de preço
                </Button>
              )
            }
          >
            <DataTable
              columns={currentColumns}
              rows={d.current.filter((p) => matches(q, p.model, p.provider))}
              rowKey={(p) => p.id}
              pageSize={50}
              exportName="precos-vigentes"
              toolbar={<SearchInput value={q} onChange={setQ} placeholder="Modelo ou provedor" />}
              emptyTitle={q ? 'Nenhum modelo com essa busca' : 'Nenhum preço cadastrado'}
            />
          </Card>
          <Card title="Histórico de preços" subtitle="Todas as versões, inclusive as agendadas. Só consulta.">
            <DataTable
              columns={historyColumns}
              rows={d.history.filter((p) => matches(q, p.model, p.provider))}
              rowKey={(p) => p.id}
              exportName="precos-historico"
              emptyTitle="Nenhuma versão cadastrada"
            />
          </Card>
          {adding && <PriceForm data={d} initial={adding} busy={save.busy} onClose={closeForm} onSave={(req) => void save.run(req)} />}
        </>
      )}
    </Async>
  )
}
