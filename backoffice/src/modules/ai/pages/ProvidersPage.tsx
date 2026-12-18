import { Card, DataTable, ErrorState, LoadingState, MetricCard, PageHeader, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatNumber } from '@/utils/format'
import { RF001Pending } from '../components/RF001Pending'
import { ScopeLimits } from '../components/ScopeLimits'
import { aiApi } from '../services/api'
import type { AIProvider } from '../types'
import { formatMicroUSD } from '../utils/format'
import { providerOf } from '../utils/labels'

const columns: Column<AIProvider>[] = [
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
]

/** Provedores de IA (§3.5): catálogo somente leitura e uso real do integrado. */
export function ProvidersPage() {
  const catalog = useAsync(() => aiApi.catalog(), [])
  const usage = useAsync(() => aiApi.dashboard(), [])
  const anthropic = (usage.data?.ai_by_model ?? []).filter((m) => providerOf(m.model) === 'Anthropic')
  const calls = anthropic.reduce((n, m) => n + m.count, 0)
  const errors = anthropic.reduce((n, m) => n + m.errors, 0)

  return (
    <>
      <PageHeader title="Provedores" subtitle="Provedores de IA do DIDAX. Estar no catálogo não significa estar integrado." />
      <ScopeLimits />
      <Card title="Catálogo">
        {catalog.loading && !catalog.data ? (
          <LoadingState />
        ) : catalog.error ? (
          <ErrorState message={catalog.error} onRetry={catalog.reload} />
        ) : (
          <DataTable columns={columns} rows={catalog.data?.providers} rowKey={(p) => p.id} empty="Nenhum provedor no catálogo." />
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
      <RF001Pending title="Cadastrar, editar, ativar e desativar provedores; configurar credenciais" what="Não há API de escrita para provedores nem cofre de credenciais no backoffice." />
    </>
  )
}
