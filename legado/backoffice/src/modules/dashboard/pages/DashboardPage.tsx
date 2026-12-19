import { ErrorState, LoadingState, PageHeader, PendingFeature } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { usePermission } from '@/permissions/RequirePermission'
import { formatDateTime } from '@/utils/format'
import { CommercialSection, FinanceSection, OperationSection, TechSection } from '../components/Sections'
import { dashboardApi } from '../services/api'

/**
 * Dashboard (DIDAX-BACKOFFICE-001 §3.1): visão resumida por área. Mostra só o
 * que GET /dashboard devolve; financeiro exige a permissão `financeiro` e
 * tecnologia, `suporte`.
 */
export function DashboardPage() {
  const { data, error, loading, reload } = useAsync(() => dashboardApi.get(), [])
  const canFinance = usePermission('financeiro')
  const canSupport = usePermission('suporte')

  const updatedAt = formatDateTime(data?.generated_at)
  return (
    <>
      <PageHeader title="Dashboard" subtitle={data ? `Atualizado em ${updatedAt}` : 'Visão resumida da operação DIDAX'} />
      {loading && !data ? (
        <LoadingState />
      ) : error ? (
        <ErrorState message={error} onRetry={reload} />
      ) : data ? (
        <>
          <PendingFeature
            title="Filtro por período"
            reason="O GET /dashboard não aceita período: os números usam janelas fixas (últimos 7 e 30 dias e o mês corrente). O filtro depende de a API receber o intervalo."
          />
          <CommercialSection data={data} updatedAt={updatedAt} />
          <OperationSection data={data} updatedAt={updatedAt} />
          {canFinance && <FinanceSection data={data} updatedAt={updatedAt} />}
          {canSupport && <TechSection data={data} />}
        </>
      ) : null}
    </>
  )
}
