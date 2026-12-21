import { aiOpsApi, type AIProvider, type CatalogPrice, type CatalogTask } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { Async, Badge, Card, DataTable, type Column } from '@/ui'
import { formatPrice, providerLabel, taskLabel } from '../ai/aiFormat'

const providerColumns: Column<AIProvider>[] = [
  {
    key: 'name', header: 'Provedor', primary: true, sort: (p) => p.name.toLowerCase(),
    render: (p) => (
      <>
        <span className="cell-title">{p.name}</span>
        <span className="cell-sub mono">{p.id}</span>
      </>
    ),
  },
  { key: 'integrated', header: 'Integração', render: (p) => (p.integrated ? <Badge tone="ok">Integrado</Badge> : <Badge>Não integrado</Badge>) },
  { key: 'active', header: 'Em uso', render: (p) => (p.active ? <Badge tone="info">Provedor padrão</Badge> : <span className="muted">—</span>) },
  {
    key: 'credential', header: 'Credencial',
    render: (p) =>
      !p.integrated ? (
        <span className="muted">—</span>
      ) : (
        <>
          {p.credential_configured ? <Badge tone="ok">Configurada</Badge> : <Badge tone="danger">Não configurada</Badge>}
          {p.credential_env && <span className="cell-sub mono">{p.credential_env}</span>}
        </>
      ),
  },
]

const taskColumns: Column<CatalogTask>[] = [
  {
    key: 'task', header: 'Funcionalidade', primary: true, sort: (t) => taskLabel(t.task),
    render: (t) => (
      <>
        <span className="cell-title">{taskLabel(t.task)}</span>
        {taskLabel(t.task) !== t.task && <span className="cell-sub mono">{t.task}</span>}
      </>
    ),
  },
  { key: 'provider', header: 'Provedor', sort: (t) => t.provider, render: (t) => providerLabel(t.provider) },
  { key: 'model', header: 'Modelo', sort: (t) => t.model, render: (t) => <span className="mono">{t.model}</span> },
  {
    key: 'source', header: 'Origem',
    render: (t) => (t.routed ? <Badge tone="info">Rota do backoffice</Badge> : t.default ? <Badge>Padrão do servidor (AI_MODEL)</Badge> : <Badge>Definido no prompt</Badge>),
  },
]

const priceColumns: Column<CatalogPrice>[] = [
  {
    key: 'model', header: 'Modelo', primary: true, sort: (p) => `${p.provider}/${p.model}`,
    render: (p) => (
      <>
        <span className="cell-title mono">{p.model}</span>
        <span className="cell-sub">
          {providerLabel(p.provider)}
          {p.tier && ` · faixa ${p.tier}`}
        </span>
      </>
    ),
  },
  { key: 'input', header: 'Entrada', align: 'right', render: (p) => formatPrice(p.input) },
  { key: 'output', header: 'Saída', align: 'right', render: (p) => formatPrice(p.output) },
  { key: 'cr', header: 'Leitura em cache', align: 'right', render: (p) => formatPrice(p.cache_read), hideOnMobile: true },
  { key: 'cw', header: 'Escrita em cache', align: 'right', render: (p) => formatPrice(p.cache_write), hideOnMobile: true },
]

/** Catálogo (só leitura): provedores, credencial configurada (nunca a chave), modelo de cada funcionalidade e preços vigentes. */
export function CatalogTab() {
  const state = useAsync(() => aiOpsApi.catalog(), [])
  return (
    <Async state={state}>
      {(c) => (
        <>
          <Card title="Provedores" subtitle="A chave de acesso nunca aparece aqui: só se a variável do servidor está preenchida.">
            <DataTable columns={providerColumns} rows={c.providers} rowKey={(p) => p.id} emptyTitle="Nenhum provedor no catálogo" />
          </Card>
          <Card title="Modelo de cada funcionalidade" subtitle={`Modelo padrão do servidor: ${c.default_model || '—'}. Para trocar, use Rotas por funcionalidade.`}>
            <DataTable columns={taskColumns} rows={c.tasks} rowKey={(t) => t.task} pageSize={50} emptyTitle="Nenhuma funcionalidade de IA" />
          </Card>
          <Card title="Preços vigentes" subtitle="US$ por milhão de tokens.">
            <div className="stack">
              <DataTable columns={priceColumns} rows={c.prices} rowKey={(p) => `${p.provider}/${p.model}/${p.tier ?? ''}`} pageSize={50} emptyTitle="Nenhum preço cadastrado" />
              {c.prices_source && <p className="muted small">{c.prices_source}</p>}
            </div>
          </Card>
        </>
      )}
    </Async>
  )
}
