import { Card, DataTable, ErrorState, LoadingState, PageHeader, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { RF001Pending } from '../components/RF001Pending'
import { aiApi } from '../services/api'
import type { AICatalog, ModelPrice } from '../types'
import { formatPrice } from '../utils/format'

function columns(catalog: AICatalog): Column<ModelPrice>[] {
  const provider = (id: string) => catalog.providers.find((p) => p.id === id)?.name ?? id
  const price = (k: 'input' | 'output' | 'cache_read' | 'cache_write', header: string): Column<ModelPrice> => ({
    key: k,
    header,
    render: (p) => formatPrice(p[k], p.currency),
    sortValue: (p) => p[k],
    align: 'right',
  })
  return [
    { key: 'provider', header: 'Provedor', render: (p) => provider(p.provider) },
    {
      key: 'model',
      header: 'Modelo',
      render: (p) => (
        <>
          <code>{p.model}</code>
          {p.tier && <div className="cell-sub">{p.tier}</div>}
        </>
      ),
      sortValue: (p) => p.model,
    },
    { key: 'unit', header: 'Unidade', render: (p) => `${p.currency} por ${p.unit}` },
    price('input', 'Entrada'),
    price('output', 'Saída'),
    price('cache_read', 'Leitura em cache'),
    price('cache_write', 'Escrita em cache'),
  ]
}

/** Preços dos modelos (§3.5), somente leitura: a tabela que a API usa hoje. */
export function PricesPage() {
  const catalog = useAsync(() => aiApi.catalog(), [])
  const d = catalog.data
  return (
    <>
      <PageHeader title="Preços dos modelos" subtitle="Preço de lista usado para estimar o custo de cada chamada. Somente leitura." />
      {catalog.loading && !d ? (
        <LoadingState />
      ) : catalog.error ? (
        <ErrorState message={catalog.error} onRetry={catalog.reload} />
      ) : d ? (
        <>
          <p className="notice" role="note">
            <strong>Origem:</strong> {d.prices_source}
          </p>
          <Card>
            <DataTable columns={columns(d)} rows={d.prices} rowKey={(p) => `${p.provider}:${p.model}:${p.tier ?? ''}`} empty="Nenhum preço na tabela." pageSize={50} />
          </Card>
        </>
      ) : null}
      <RF001Pending
        title="Preços versionados com início e fim de vigência"
        what="A tabela de preços está no código da API, sem vigência nem histórico de versões, e não há API para editá-la."
      />
    </>
  )
}
