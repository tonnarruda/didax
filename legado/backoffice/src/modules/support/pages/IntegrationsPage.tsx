import { useAsync } from '@/hooks/useAsync'
import { Card, ErrorState, LoadingState, PageHeader, PendingFeature, StatusBadge } from '@/components'
import { formatNumber, formatPercent } from '@/utils/format'
import { useOpsSummary } from '../hooks/useOpsSummary'
import { supportApi } from '../services/api'
import { AI_FAILURE_CODES } from '../types'

/**
 * Integrações (§3.8): o que a API já informa. Banco: verificação ativa no
 * resumo de saúde. IA: não há verificação ativa; o sinal vem das falhas
 * registradas (últimas 24 h) e da taxa de falha das chamadas (7 dias).
 */
export function IntegrationsPage() {
  const summary = useOpsSummary(24)
  const ai = useAsync(() => supportApi.aiQuality(7), [])

  const aiGroups = (summary.data?.groups ?? []).filter((g) => AI_FAILURE_CODES.includes(g.code))
  const aiFailures24h = aiGroups.reduce((n, g) => n + g.count, 0)

  return (
    <>
      <PageHeader title="Integrações" subtitle="Estado das integrações que a plataforma já monitora." />
      <Card title="Integrações monitoradas">
        {summary.error ? (
          <ErrorState message={summary.error} onRetry={summary.reload} />
        ) : !summary.data ? (
          <LoadingState />
        ) : (
          <div className="table-wrap">
            <table className="table" aria-label="Integrações">
              <thead>
                <tr>
                  <th>Integração</th>
                  <th>Situação</th>
                  <th>Como sabemos</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>Banco de dados</td>
                  <td>
                    {summary.data.database.ok ? <StatusBadge tone="ok">Disponível</StatusBadge> : <StatusBadge tone="danger">Indisponível</StatusBadge>}
                  </td>
                  <td>
                    Verificação ativa a cada consulta
                    {summary.data.database.ok && <span className="cell-sub">Latência de {formatNumber(summary.data.database.latency_ms)} ms</span>}
                  </td>
                </tr>
                <tr>
                  <td>Provedor de IA</td>
                  <td>
                    {aiFailures24h > 0 ? <StatusBadge tone="warn">Com falhas</StatusBadge> : <StatusBadge tone="ok">Sem falhas registradas</StatusBadge>}
                  </td>
                  <td>
                    {formatNumber(aiFailures24h)} falha(s) de indisponibilidade, demora ou resposta inválida nas últimas 24 h
                    <span className="cell-sub">
                      {ai.error
                        ? `Taxa de falha das chamadas indisponível: ${ai.error}`
                        : ai.data
                          ? `Taxa de falha das chamadas em 7 dias: ${formatPercent(ai.data.total?.failure_rate)} (${formatNumber(ai.data.total?.errors)} de ${formatNumber(ai.data.total?.calls)})`
                          : 'Carregando taxa de falha…'}
                    </span>
                    <span className="cell-sub">Sinal indireto: não há verificação ativa de disponibilidade do provedor.</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        )}
      </Card>
      <PendingFeature
        title="Verificação ativa das demais integrações"
        reason="Falta no backend uma rota que informe a disponibilidade de cada integração externa (provedor de IA, e-mail, armazenamento) com última verificação e último erro."
        phase="Fase 6 — Administração e suporte"
      />
      <PendingFeature
        title="Operações com contabilização pendente"
        reason="Falta no backend uma rota que liste as operações de IA cujo custo ou crédito ainda não foi contabilizado (chamadas sem preço, débitos não lançados)."
        phase="Fase 6 — Administração e suporte"
      />
    </>
  )
}
