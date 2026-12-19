import { useState } from 'react'
import { Button, EmptyState, ErrorState, FilterBar, LoadingState, PageHeader, PendingFeature, Tabs } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatNumber, formatPercent } from '@/utils/format'
import { AIFailuresTable } from '../components/AIFailuresTable'
import { ClientErrorsTable } from '../components/ClientErrorsTable'
import { ErrorGroupsTable } from '../components/ErrorGroupsTable'
import { PeriodSelect } from '../components/PeriodSelect'
import { useOpsSummary } from '../hooks/useOpsSummary'
import { supportApi } from '../services/api'
import { AI_PERIODS, WINDOWS } from '../types'

const TABS = [
  { id: 'api', label: 'Falhas da API' },
  { id: 'refused', label: 'Pedidos recusados' },
  { id: 'ai', label: 'Falhas de IA' },
]

/**
 * Erros recentes (§3.8): falhas agrupadas por causa, com ocorrências e código
 * da requisição; pedidos recusados; e falhas nas chamadas de IA.
 */
export function ErrorsPage() {
  const [tab, setTab] = useState('api')
  return (
    <>
      <PageHeader
        title="Erros"
        subtitle="O código da requisição é o mesmo que a pessoa vê na mensagem de erro do app. Corpo e parâmetros das requisições não são registrados."
      />
      <Tabs tabs={TABS} active={tab} onChange={setTab}>
        {tab === 'ai' ? <AIFailures /> : <ApiFailures refused={tab === 'refused'} />}
      </Tabs>
    </>
  )
}

function ApiFailures({ refused }: { refused: boolean }) {
  const [hours, setHours] = useState('24')
  const summary = useOpsSummary(Number(hours))
  const data = summary.data
  return (
    <>
      <FilterBar actions={<Button onClick={summary.reload}>Atualizar</Button>}>
        <PeriodSelect label="Janela" value={hours} onChange={setHours} options={WINDOWS} />
      </FilterBar>
      {summary.error ? (
        <ErrorState message={summary.error} onRetry={summary.reload} />
      ) : !data ? (
        <LoadingState />
      ) : refused ? (
        <ClientErrorsTable rows={data.client_errors} />
      ) : (
        <>
          {data.dropped_events > 0 && (
            <p className="notice" role="alert">
              {formatNumber(data.dropped_events)} falha(s) não chegaram ao registro desde o último deploy: a lista está incompleta.
            </p>
          )}
          {data.groups?.length ? (
            <>
              <p className="muted">
                {formatNumber(data.errors_total)} falha(s) em {formatNumber(data.groups.length)} causa(s).
              </p>
              <ErrorGroupsTable groups={data.groups} hours={Number(hours)} />
            </>
          ) : (
            <EmptyState title="Nenhuma falha da API" message="Nenhuma falha 5xx registrada na janela escolhida." />
          )}
          <PendingFeature
            title="Busca direta por código de requisição"
            reason="Falta no backend uma rota de consulta por request_id (ex.: GET /ops/events?request_id=). Hoje o código aparece na causa e nas ocorrências acima."
          />
        </>
      )}
    </>
  )
}

function AIFailures() {
  const [days, setDays] = useState('7')
  const state = useAsync(() => supportApi.aiQuality(Number(days)), [days])
  const t = state.data?.total
  return (
    <>
      <FilterBar actions={<Button onClick={state.reload}>Atualizar</Button>}>
        <PeriodSelect label="Período" value={days} onChange={setDays} options={AI_PERIODS} />
      </FilterBar>
      {state.error ? (
        <ErrorState message={state.error} onRetry={state.reload} />
      ) : !state.data ? (
        <LoadingState />
      ) : (
        <>
          {t && (
            <p className="muted">
              {formatNumber(t.errors)} falha(s) em {formatNumber(t.calls)} chamada(s) · taxa de falha {formatPercent(t.failure_rate)}
            </p>
          )}
          <AIFailuresTable rows={state.data.rows ?? []} />
        </>
      )}
    </>
  )
}
