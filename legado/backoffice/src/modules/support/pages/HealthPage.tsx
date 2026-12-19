import { useState } from 'react'
import { Button, Card, ErrorState, FilterBar, LoadingState, MetricCard, PageHeader, StatusBadge } from '@/components'
import { formatDateTime, formatNumber } from '@/utils/format'
import { PeriodSelect } from '../components/PeriodSelect'
import { useOpsSummary } from '../hooks/useOpsSummary'
import { formatUptime } from '../services/format'
import { WINDOWS } from '../types'

/** Saúde dos serviços (§3.8): API e banco respondendo, sem acesso ao servidor. */
export function HealthPage() {
  const [hours, setHours] = useState('24')
  const summary = useOpsSummary(Number(hours))
  const data = summary.data
  const windowLabel = WINDOWS.find((w) => w.value === hours)?.label.toLowerCase() ?? ''

  return (
    <>
      <PageHeader title="Saúde dos serviços" subtitle="Estado da API e do banco de dados, e volume de falhas na janela escolhida." />
      <FilterBar
        actions={
          <Button onClick={summary.reload} busy={summary.loading && !!data}>
            Atualizar
          </Button>
        }
      >
        <PeriodSelect label="Janela" value={hours} onChange={setHours} options={WINDOWS} />
      </FilterBar>

      {summary.error ? (
        // Sem dado velho na tela: com o banco fora, o resumo antigo diria "respondendo".
        <ErrorState title="Não foi possível consultar a saúde dos serviços" message={summary.error} onRetry={summary.reload} />
      ) : !data ? (
        <LoadingState />
      ) : (
        <>
          <Card title="Estado atual" actions={<span className="muted">Consultado em {formatDateTime(data.now)}</span>}>
            <div className="table-wrap">
              <table className="table" aria-label="Estado dos serviços">
                <thead>
                  <tr>
                    <th>Serviço</th>
                    <th>Situação</th>
                    <th>Detalhe</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td>API</td>
                    <td>
                      <StatusBadge tone="ok">Respondendo</StatusBadge>
                    </td>
                    <td>
                      No ar há {formatUptime(data.uptime_seconds)}
                      {data.version && <span className="cell-sub">Versão {data.version.slice(0, 7)}</span>}
                    </td>
                  </tr>
                  <tr>
                    <td>Banco de dados</td>
                    <td>{data.database.ok ? <StatusBadge tone="ok">Respondendo</StatusBadge> : <StatusBadge tone="danger">Sem resposta</StatusBadge>}</td>
                    <td>{data.database.ok ? `Latência de ${formatNumber(data.database.latency_ms)} ms` : data.database.error || 'O banco não respondeu.'}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </Card>

          {data.dropped_events > 0 && (
            <p className="notice" role="alert">
              {formatNumber(data.dropped_events)} falha(s) não chegaram ao registro desde o último deploy: os números abaixo estão incompletos.
            </p>
          )}

          <div className="grid grid--metrics">
            <MetricCard label="Falhas da API (5xx)" value={formatNumber(data.errors_total)} hint={windowLabel} to="/suporte/erros" />
            <MetricCard label="Causas distintas" value={formatNumber(data.groups?.length ?? 0)} hint={windowLabel} to="/suporte/erros" />
            <MetricCard
              label="Pedidos recusados (4xx)"
              value={data.client_errors === null ? 'Não contado' : formatNumber(data.client_errors_total)}
              hint={windowLabel}
            />
            <MetricCard label="No ar desde" value={formatDateTime(data.started_at)} hint={`há ${formatUptime(data.uptime_seconds)}`} />
          </div>
        </>
      )}
    </>
  )
}
