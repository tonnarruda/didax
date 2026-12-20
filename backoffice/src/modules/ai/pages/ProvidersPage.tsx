import { Link } from 'react-router-dom'
import { Card, DataTable, ErrorState, LoadingState, MetricCard, PageHeader, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatNumber } from '@/utils/format'
import { ScopeLimits } from '../components/ScopeLimits'
import { aiApi } from '../services/api'
import type { AICatalog, AIProvider } from '../types'
import { formatMicroUSD } from '../utils/format'
import { providerOf } from '../utils/labels'

const columns = (catalog: AICatalog | undefined): Column<AIProvider>[] => [
  { key: 'name', header: 'Provedor', render: (p) => p.name, sortValue: (p) => p.name.toLowerCase() },
  {
    key: 'integration',
    header: 'Integração',
    render: (p) => (p.integrated ? <StatusBadge tone="ok">Integrado</StatusBadge> : <StatusBadge>Previsto, não integrado</StatusBadge>),
  },
  { key: 'active', header: 'Situação', render: (p) => (p.integrated ? (p.active ? <StatusBadge tone="ok">Ativo</StatusBadge> : <StatusBadge tone="warn">Inativo</StatusBadge>) : '—') },
  {
    key: 'credential',
    header: 'Credencial configurada',
    // Só o estado: o valor da credencial nunca chega ao backoffice.
    render: (p) =>
      p.integrated ? (
        <>
          {p.credential_configured ? <StatusBadge tone="ok">Sim</StatusBadge> : <StatusBadge tone="danger">Não</StatusBadge>}
          {p.credential_env && <div className="cell-sub">Variável de ambiente do servidor: {p.credential_env}</div>}
        </>
      ) : (
        '—'
      ),
  },
  {
    key: 'tasks',
    header: 'Funcionalidades usando',
    render: (p) => {
      const n = (catalog?.tasks ?? []).filter((t) => t.provider === p.id).length
      return p.integrated ? formatNumber(n) : '—'
    },
    align: 'right',
  },
]

/**
 * Provedores de IA (§3.5, DIDAX-RF-001). Provedor não se cadastra por tela:
 * é código (adapter) + credencial no ambiente do servidor.
 */
export function ProvidersPage() {
  const catalog = useAsync(() => aiApi.catalog(), [])
  const usage = useAsync(() => aiApi.dashboard(), [])
  const anthropic = (usage.data?.ai_by_model ?? []).filter((m) => providerOf(m.model) === 'Anthropic')
  const calls = anthropic.reduce((n, m) => n + m.count, 0)
  const errors = anthropic.reduce((n, m) => n + m.errors, 0)

  return (
    <>
      <PageHeader title="Provedores" subtitle="Provedores de IA do DIDAX: os integrados (com código no servidor) e os previstos. Estar no catálogo não significa estar integrado." />
      <ScopeLimits />
      <Card title="Catálogo">
        {catalog.loading && !catalog.data ? (
          <LoadingState />
        ) : catalog.error ? (
          <ErrorState message={catalog.error} onRetry={catalog.reload} />
        ) : (
          <DataTable columns={columns(catalog.data)} rows={catalog.data?.providers} rowKey={(p) => p.id} empty="Nenhum provedor no catálogo." />
        )}
      </Card>
      <Card title="Uso da Anthropic nos últimos 30 dias">
        {usage.loading && !usage.data ? (
          <LoadingState />
        ) : usage.error ? (
          <ErrorState message={usage.error} onRetry={usage.reload} />
        ) : usage.data ? (
          <div className="grid grid--metrics">
            <MetricCard label="Chamadas" value={formatNumber(calls)} hint={`${formatNumber(usage.data.ai_7d)} nos últimos 7 dias (todos os modelos)`} />
            <MetricCard label="Falhas" value={formatNumber(errors)} hint="Chamadas que falharam" />
            <MetricCard label="Custo" estimated value={formatMicroUSD(anthropic.reduce((n, m) => n + m.cost_micro_usd, 0))} hint="Preço de lista em US$" />
            <MetricCard label="Modelos usados" value={formatNumber(anthropic.length)} />
          </div>
        ) : null}
      </Card>
      <Card title="Como entra um provedor novo">
        <p>
          Cadastrar um provedor é trabalho de desenvolvimento, não de tela: é preciso implementar no código da API o adaptador do provedor (a interface comum
          que o motor de tarefas usa) e configurar a credencial no ambiente do servidor. A tela mostra só se a credencial está configurada, nunca o valor.
        </p>
        <p>Com o provedor integrado, o resto é feito aqui no backoffice, sem deploy:</p>
        <ul>
          <li>
            <Link to="/ia/precos">Preços dos modelos</Link>: cadastre o preço dos modelos do provedor; só modelo com preço vigente pode ser escolhido.
          </li>
          <li>
            <Link to="/ia/funcionalidades">Configuração de funcionalidades</Link>: escolha o provedor e o modelo de cada funcionalidade.
          </li>
        </ul>
      </Card>
    </>
  )
}
