import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { Card, DataTable, ErrorState, LoadingState, MetricCard, PendingFeature, StatusBadge, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { usePermission } from '@/permissions/RequirePermission'
import { formatCents, formatDateTime, formatNumber, formatPercent } from '@/utils/format'
import { dashboardApi } from '../services/api'
import type { AttentionItem, Dashboard, DashboardSchool } from '../types'
import { ATTENTION_LABEL, ATTENTION_PERMISSION, featureLabel, formatMicroUSD, formatUptime } from '../utils/format'

export function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section aria-label={title}>
      <h2 className="section-title">{title}</h2>
      {children}
    </section>
  )
}

interface SectionProps {
  data: Partial<Dashboard>
  updatedAt: string
}

/** Só liga o indicador ao módulo se o perfil acessa o destino. */
function useLink(permission: Parameters<typeof usePermission>[0], to: string): string | undefined {
  return usePermission(permission) ? to : undefined
}

/** Comercial (§3.1): escolas e contratos. */
export function CommercialSection({ data, updatedAt }: SectionProps) {
  const schoolsLink = useLink('operacao', '/escolas')
  const contractsLink = useLink('comercial', '/comercial/contratos')
  return (
    <Section title="Comercial">
      <div className="grid grid--metrics">
        <MetricCard label="Escolas cadastradas" value={formatNumber(data.schools ?? 0)} to={schoolsLink} updatedAt={updatedAt} />
        <MetricCard label="Escolas ativas" value={formatNumber(data.active_schools ?? 0)} to={schoolsLink} updatedAt={updatedAt} />
        <MetricCard
          label="Escolas com contrato vigente"
          value={formatNumber(data.billing?.contracts ?? 0)}
          to={contractsLink}
          updatedAt={updatedAt}
        />
      </div>
      <PendingFeature
        title="Escolas em piloto e novas escolas no período"
        reason="O GET /dashboard não separa escolas em piloto nem conta escolas novas por período. Falta a API devolver esses dois números."
      />
    </Section>
  )
}

/** Operação (§3.1): usuários, uso das funcionalidades e atividade recente. */
export function OperationSection({ data, updatedAt }: SectionProps) {
  const usersLink = useLink('operacao', '/usuarios')
  const activityLink = useLink('operacao', '/atividade')
  const features = (data.ai_by_feature ?? []).slice(0, 5)
  return (
    <Section title="Operação">
      <div className="grid grid--metrics">
        <MetricCard label="Usuários" value={formatNumber(data.users ?? 0)} hint={`${formatNumber(data.pending_users ?? 0)} aguardando senha`} to={usersLink} updatedAt={updatedAt} />
        <MetricCard label="Usuários ativos" value={formatNumber(data.active_users ?? 0)} hint={`Ativação ${formatPercent(data.activation_rate ?? 0)}`} to={usersLink} updatedAt={updatedAt} />
        <MetricCard label="Acessaram nos últimos 7 dias" value={formatNumber(data.active_7d ?? 0)} to={activityLink} updatedAt={updatedAt} />
        <MetricCard label="Chamadas de IA (7 dias)" value={formatNumber(data.ai_7d ?? 0)} hint={`${formatNumber(data.ai_30d ?? 0)} em 30 dias`} to={activityLink} updatedAt={updatedAt} />
      </div>
      <div className="grid grid--2">
        <Card title="Funcionalidades mais usadas (30 dias)" actions={activityLink && <Link to={activityLink}>Ver atividade</Link>}>
          {features.length ? (
            <table className="table">
              <thead>
                <tr>
                  <th>Funcionalidade</th>
                  <th className="num">Chamadas</th>
                  <th className="num">Erros</th>
                </tr>
              </thead>
              <tbody>
                {features.map((f) => (
                  <tr key={f.feature}>
                    <td>{featureLabel(f.feature)}</td>
                    <td className="num">{formatNumber(f.count)}</td>
                    <td className="num">{formatNumber(f.errors)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <p className="muted">Nenhuma chamada de IA nos últimos 30 dias.</p>
          )}
        </Card>
        <AttentionCard items={data.attention ?? []} />
      </div>
      <PendingFeature
        title="Professores ativos e estudantes ativos"
        reason="O GET /dashboard conta usuários ativos sem separar por papel. Falta a API devolver ativos por professor e por estudante."
      />
    </Section>
  )
}

/** "Precisa de atenção": itens financeiros só para quem tem a permissão. */
function AttentionCard({ items }: { items: AttentionItem[] }) {
  const canFinance = usePermission('financeiro')
  const canCommercial = usePermission('comercial')
  const canOperate = usePermission('operacao')
  const visible = items.filter((i) => {
    const p = ATTENTION_PERMISSION[i.kind]
    return !p || (p === 'financeiro' ? canFinance : canCommercial)
  })
  return (
    <Card title="Precisa de atenção">
      {visible.length ? (
        <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'grid', gap: 10 }}>
          {visible.slice(0, 8).map((i) => (
            <li key={`${i.school_id}-${i.kind}`}>
              <StatusBadge tone={i.kind === 'cobranca_vencida' || i.kind === 'margem_negativa' ? 'danger' : 'warn'}>{ATTENTION_LABEL[i.kind] ?? i.kind}</StatusBadge>{' '}
              {canOperate ? <Link to={`/escolas/${i.school_id}`}>{i.school_name}</Link> : i.school_name}
              <div className="cell-sub">{i.detail}</div>
            </li>
          ))}
        </ul>
      ) : (
        <p className="muted">Nenhuma escola pedindo ação.</p>
      )}
    </Card>
  )
}

const costColumns: Column<DashboardSchool>[] = [
  { key: 'name', header: 'Escola', render: (s) => s.name },
  { key: 'cost', header: 'Custo de IA no mês (estimado)', align: 'right', render: (s) => formatMicroUSD(s.cost_month_micro_usd) },
  {
    key: 'margin',
    header: 'Margem no mês (estimada)',
    align: 'right',
    render: (s) => (s.margin_month_cents == null ? <span className="muted">sem contrato</span> : formatCents(s.margin_month_cents)),
  },
]

/** Financeiro (§3.1). Estimado nunca aparece como recebido. */
export function FinanceSection({ data, updatedAt }: SectionProps) {
  const b = data.billing
  const top = [...(data.per_school ?? [])]
    .filter((s) => (s.cost_month_micro_usd ?? 0) > 0)
    .sort((a, b2) => b2.cost_month_micro_usd - a.cost_month_micro_usd)
    .slice(0, 5)
  return (
    <Section title="Financeiro">
      <div className="grid grid--metrics">
        <MetricCard label="Receita contratada no mês" value={formatCents(b?.due_month_cents ?? 0)} hint="Soma das mensalidades do mês" to="/financeiro" updatedAt={updatedAt} />
        <MetricCard label="Recebido no mês" value={formatCents(b?.paid_month_cents ?? 0)} hint="Pagamentos registrados" to="/financeiro" updatedAt={updatedAt} />
        <MetricCard label="Em atraso" value={formatCents(b?.overdue_cents ?? 0)} to="/financeiro" updatedAt={updatedAt} />
        <MetricCard label="Previsão dos próximos 3 meses" value={formatCents(b?.forecast_cents ?? 0)} estimated to="/financeiro" updatedAt={updatedAt} />
        <MetricCard
          label="Custo de IA no mês"
          value={formatMicroUSD(data.cost_month_micro_usd ?? 0)}
          estimated
          hint={data.unpriced_30d ? `${formatNumber(data.unpriced_30d)} chamadas sem preço em 30 dias (fora da soma)` : undefined}
          to="/financeiro/consumo"
          updatedAt={updatedAt}
        />
      </div>
      <Card title="Escolas com maior custo de IA no mês" actions={<Link to="/financeiro/escolas">Custos por escola</Link>}>
        <DataTable columns={costColumns} rows={top} rowKey={(s) => s.id} empty="Nenhum custo de IA neste mês." />
      </Card>
      <PendingFeature
        title="Custo variável por escola e margem de contribuição consolidada"
        reason="O GET /dashboard traz custo e margem por escola, mas não o consolidado. A consolidação deve vir da API (Financeiro e Custos), não ser somada na tela."
      />
    </Section>
  )
}

/** Tecnologia (§3.1): saúde da API e erros (GET /ops/summary, permissão suporte). */
export function TechSection({ data }: { data: Partial<Dashboard> }) {
  const ops = useAsync(() => dashboardApi.opsSummary(24), [])
  const models = (data.ai_by_model ?? []).filter((m) => m.count > 0)
  return (
    <Section title="Tecnologia">
      {ops.loading && !ops.data ? (
        <LoadingState />
      ) : ops.error ? (
        <ErrorState message={ops.error} onRetry={ops.reload} />
      ) : ops.data ? (
        <div className="grid grid--metrics">
          <MetricCard
            label="Banco de dados"
            value={ops.data.database?.ok ? <StatusBadge tone="ok">No ar</StatusBadge> : <StatusBadge tone="danger">Fora do ar</StatusBadge>}
            hint={ops.data.database?.ok ? `${ops.data.database.latency_ms} ms` : ops.data.database?.error}
            to="/suporte/saude"
            updatedAt={formatDateTime(ops.data.now)}
          />
          <MetricCard label="API" value={`No ar há ${formatUptime(ops.data.uptime_seconds)}`} hint={ops.data.version ? `Versão ${ops.data.version}` : undefined} to="/suporte/saude" updatedAt={formatDateTime(ops.data.now)} />
          <MetricCard label={`Erros 5xx (${ops.data.window_hours} h)`} value={formatNumber(ops.data.errors_total)} to="/suporte/erros" updatedAt={formatDateTime(ops.data.now)} />
          <MetricCard label={`Erros 4xx (${ops.data.window_hours} h)`} value={formatNumber(ops.data.client_errors_total)} to="/suporte/erros" updatedAt={formatDateTime(ops.data.now)} />
        </div>
      ) : null}
      <Card title="Chamadas de IA por modelo (30 dias)">
        {models.length ? (
          <table className="table">
            <thead>
              <tr>
                <th>Modelo</th>
                <th className="num">Chamadas</th>
                <th className="num">Erros</th>
              </tr>
            </thead>
            <tbody>
              {models.map((m) => (
                <tr key={m.model}>
                  <td>{m.model || 'sem modelo'}</td>
                  <td className="num">{formatNumber(m.count)}</td>
                  <td className="num">{formatNumber(m.errors)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <p className="muted">Nenhuma chamada de IA nos últimos 30 dias.</p>
        )}
      </Card>
      <PendingFeature
        title="Status dos provedores de IA e falhas de integração"
        reason="Não há API que consulte a situação dos provedores (Anthropic) nem que registre falhas de integração. Os erros por modelo acima são das chamadas feitas pela plataforma."
      />
    </Section>
  )
}
