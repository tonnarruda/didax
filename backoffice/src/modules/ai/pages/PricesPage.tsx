import { Link } from 'react-router-dom'
import { Card, DataTable, ErrorState, LoadingState, PageHeader, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDateTime } from '@/utils/format'
import { PriceForm } from '../components/PriceForm'
import { aiApi } from '../services/api'
import type { ModelPrice, PriceRates } from '../types'
import { formatDay, formatPrice, todayBRT } from '../utils/format'
import { providerLabel } from '../utils/labels'

const rate = (k: keyof PriceRates, header: string): Column<ModelPrice> => ({
  key: k,
  header,
  render: (p) => formatPrice(p.rates[k], p.currency),
  sortValue: (p) => p.rates[k],
  align: 'right',
})

function LongTier({ p }: { p: ModelPrice }) {
  if (!p.long_prompt || !p.long_prompt_above) return <span className="muted">—</span>
  const r = p.long_prompt
  return (
    <>
      Acima de {p.long_prompt_above.toLocaleString('pt-BR')} tokens
      <div className="cell-sub">
        Entrada {formatPrice(r.input, p.currency)} · Saída {formatPrice(r.output, p.currency)} · Cache {formatPrice(r.cache_read, p.currency)} / {formatPrice(r.cache_write, p.currency)}
      </div>
    </>
  )
}

const modelCell: Column<ModelPrice> = { key: 'model', header: 'Modelo', render: (p) => <code>{p.model}</code>, sortValue: (p) => p.model }
const providerCell: Column<ModelPrice> = { key: 'provider', header: 'Provedor', render: (p) => providerLabel(p.provider), sortValue: (p) => providerLabel(p.provider) }

const currentColumns: Column<ModelPrice>[] = [
  providerCell,
  modelCell,
  rate('input', 'Entrada'),
  rate('output', 'Saída'),
  rate('cache_read', 'Leitura em cache'),
  rate('cache_write', 'Escrita em cache'),
  { key: 'long', header: 'Faixa longa', render: (p) => <LongTier p={p} /> },
  { key: 'from', header: 'Vigente desde', render: (p) => formatDay(p.valid_from), sortValue: (p) => p.valid_from },
]

/** Situação de uma versão do histórico, só a partir do que a API devolve. */
function status(p: ModelPrice, currentIds: Set<string>, today: string) {
  if (currentIds.has(p.id)) return <StatusBadge tone="ok">Vigente</StatusBadge>
  if (p.valid_from > today) return <StatusBadge tone="info">Agendado</StatusBadge>
  return <StatusBadge>Substituído</StatusBadge>
}

/** Preços dos modelos (DIDAX-RF-001): versões com início de vigência, cadastradas aqui. */
export function PricesPage() {
  const prices = useAsync(() => aiApi.prices(), [])
  const d = prices.data
  const today = todayBRT()
  const currentIds = new Set((d?.current ?? []).map((p) => p.id))

  const historyColumns: Column<ModelPrice>[] = [
    providerCell,
    modelCell,
    { key: 'from', header: 'Vigência a partir de', render: (p) => formatDay(p.valid_from), sortValue: (p) => p.valid_from },
    { key: 'status', header: 'Situação', render: (p) => status(p, currentIds, today) },
    {
      key: 'rates',
      header: 'Entrada / Saída',
      render: (p) => (
        <>
          {formatPrice(p.rates.input, p.currency)} / {formatPrice(p.rates.output, p.currency)}
          {p.long_prompt_above ? <div className="cell-sub">com faixa longa acima de {p.long_prompt_above.toLocaleString('pt-BR')} tokens</div> : null}
        </>
      ),
    },
    {
      key: 'by',
      header: 'Cadastrado por',
      render: (p) => (
        <>
          {p.created_by || '—'}
          <div className="cell-sub">{formatDateTime(p.created_at)}</div>
        </>
      ),
      sortValue: (p) => p.created_at,
    },
    { key: 'note', header: 'Observação', render: (p) => p.note || '—' },
  ]

  return (
    <>
      <PageHeader title="Preços dos modelos" subtitle="Preço de lista (US$ por milhão de tokens) usado para calcular o custo de cada chamada de IA." />
      <div className="notice" role="note">
        <p style={{ margin: 0 }}>
          {d?.note ?? 'O custo de cada chamada é gravado na hora, pelo preço em vigor.'} Um preço novo só vale da vigência em diante; custos já gravados não
          mudam.
        </p>
        <p style={{ margin: '6px 0 0' }}>
          Cadastrar o preço de um modelo é o que o torna escolhível em <Link to="/ia/funcionalidades">Configuração de funcionalidades</Link>.
        </p>
      </div>
      {prices.loading && !d ? (
        <LoadingState />
      ) : prices.error ? (
        <ErrorState message={prices.error} onRetry={prices.reload} />
      ) : d ? (
        <>
          <Card title="Preços vigentes">
            <DataTable columns={currentColumns} rows={d.current} rowKey={(p) => p.id} empty="Nenhum preço vigente: nenhum modelo pode ser escolhido." pageSize={50} />
          </Card>
          <Card title="Novo preço">
            <PriceForm data={d} onSaved={prices.reload} />
          </Card>
          <Card title="Histórico de versões">
            <DataTable columns={historyColumns} rows={d.history} rowKey={(p) => p.id} empty="Nenhuma versão cadastrada." pageSize={25} />
          </Card>
        </>
      ) : null}
    </>
  )
}
