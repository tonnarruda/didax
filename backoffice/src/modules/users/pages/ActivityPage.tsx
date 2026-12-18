import { Link } from 'react-router-dom'
import { Card, DataTable, ErrorState, LoadingState, MetricCard, PageHeader, PendingFeature, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDate, formatDateTime, formatNumber, formatPercent } from '@/utils/format'
import { usersApi } from '../services/api'
import type { ActivityFeature, ActivitySchool, ExpiringInvite } from '../types'
import { AI_FEATURE_LABEL, ROLE_LABEL } from '../utils/labels'

const featureColumns: Column<ActivityFeature>[] = [
  { key: 'feature', header: 'Funcionalidade', sortValue: (f) => AI_FEATURE_LABEL[f.feature] ?? f.feature, render: (f) => AI_FEATURE_LABEL[f.feature] ?? f.feature },
  { key: 'count', header: 'Chamadas', align: 'right', sortValue: (f) => f.count, render: (f) => formatNumber(f.count) },
  { key: 'errors', header: 'Erros', align: 'right', sortValue: (f) => f.errors, render: (f) => formatNumber(f.errors) },
]

const schoolColumns: Column<ActivitySchool>[] = [
  { key: 'name', header: 'Escola', sortValue: (s) => s.name.toLowerCase(), render: (s) => <Link to={`/escolas/${s.id}`}>{s.name}</Link> },
  { key: 'active7', header: 'Acessos (7 dias)', align: 'right', sortValue: (s) => s.active_7d, render: (s) => formatNumber(s.active_7d) },
  { key: 'last', header: 'Último acesso', sortValue: (s) => s.last_access ?? '', render: (s) => (s.last_access ? formatDateTime(s.last_access) : <span className="muted">Nunca</span>) },
  { key: 'activation', header: 'Ativação', align: 'right', sortValue: (s) => s.activation_rate, render: (s) => formatPercent(s.activation_rate) },
  { key: 'ai7', header: 'IA (7 dias)', align: 'right', sortValue: (s) => s.ai_7d, render: (s) => formatNumber(s.ai_7d) },
  { key: 'ai30', header: 'IA (30 dias)', align: 'right', sortValue: (s) => s.ai_30d, render: (s) => formatNumber(s.ai_30d) },
]

const inviteColumns: Column<ExpiringInvite>[] = [
  {
    key: 'name',
    header: 'Pessoa',
    render: (i) => (
      <>
        {i.name}
        <div className="cell-sub">{ROLE_LABEL[i.role] ?? i.role}</div>
      </>
    ),
  },
  { key: 'school', header: 'Escola', render: (i) => <Link to={`/escolas/${i.school_id}?aba=usuarios`}>{i.school_name}</Link> },
  { key: 'expires', header: 'Vence em', render: (i) => formatDateTime(i.expires_at) },
]

/**
 * Atividade da plataforma (§2, Operação): uso das funcionalidades e atividade
 * por escola, a partir de GET /dashboard. Não há feed de eventos na API.
 */
export function ActivityPage() {
  const { data, error, loading, reload } = useAsync(() => usersApi.activity(), [])
  const updatedAt = formatDateTime(data?.generated_at)
  const days = (data?.ai_by_day ?? []).slice(-14)
  const max = Math.max(1, ...days.map((d) => d.count))

  return (
    <>
      <PageHeader title="Atividade da plataforma" subtitle={data ? `Atualizado em ${updatedAt}` : 'Uso das funcionalidades e atividade recente'} />
      {loading && !data ? (
        <LoadingState />
      ) : error ? (
        <ErrorState message={error} onRetry={reload} />
      ) : data ? (
        <>
          <div className="grid grid--metrics">
            <MetricCard label="Pessoas que acessaram (7 dias)" value={formatNumber(data.active_7d ?? 0)} updatedAt={updatedAt} />
            <MetricCard label="Chamadas de IA (7 dias)" value={formatNumber(data.ai_7d ?? 0)} updatedAt={updatedAt} />
            <MetricCard label="Chamadas de IA (30 dias)" value={formatNumber(data.ai_30d ?? 0)} updatedAt={updatedAt} />
          </div>
          <div className="grid grid--2">
            <Card title="Uso das funcionalidades (30 dias)">
              <DataTable columns={featureColumns} rows={data.ai_by_feature ?? []} rowKey={(f) => f.feature} pageSize={10} empty="Nenhuma chamada de IA nos últimos 30 dias." />
            </Card>
            <Card title="Chamadas de IA por dia (14 dias)">
              {days.length ? (
                <table className="table" aria-label="Chamadas de IA por dia">
                  <tbody>
                    {days.map((d) => (
                      <tr key={d.day}>
                        <td style={{ width: 90 }}>{formatDate(d.day)}</td>
                        <td>
                          <span
                            aria-hidden
                            style={{ display: 'inline-block', height: 10, width: `${(d.count / max) * 100}%`, minWidth: d.count ? 2 : 0, background: 'var(--didax-primary)', borderRadius: 2 }}
                          />
                        </td>
                        <td className="num" style={{ width: 70 }}>
                          {formatNumber(d.count)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              ) : (
                <p className="muted">Sem dados.</p>
              )}
            </Card>
          </div>
          <Card title="Atividade por escola">
            <DataTable columns={schoolColumns} rows={data.per_school ?? []} rowKey={(s) => s.id} empty="Nenhuma escola cadastrada." />
          </Card>
          <Card title="Convites vencendo (72 h)">
            <DataTable columns={inviteColumns} rows={data.expiring_invites ?? []} rowKey={(i) => i.user_id} empty="Nenhum convite vencendo." />
          </Card>
          <PendingFeature
            title="Atividade recente detalhada"
            reason="Não há API com o feed de eventos da plataforma (logins, ações por usuário, funcionalidades além da IA). Hoje só existem os totais do painel e o histórico de cada escola."
          />
        </>
      ) : null}
    </>
  )
}
