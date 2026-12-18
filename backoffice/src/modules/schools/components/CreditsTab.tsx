import { useState } from 'react'
import { Card, DataTable, ErrorState, LoadingState, MetricCard, SelectFilter, StatusBadge } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { schoolsApi } from '../services/api'
import { CreditsConfigCard } from './CreditsConfigCard'
import { AI_FEATURE_LABEL, CREDITS_MODE, GRANT_REASON, ROLE_LABEL, formatMicroUSD, monthLabel } from '../utils/labels'

/**
 * Aba Consumo de IA (permissão financeiro): saldo de créditos do mês, margem
 * estimada e extrato por mês (GET /credits e /credits/statement). Custos de IA
 * são estimados e aparecem marcados assim.
 */
export function CreditsTab({ schoolId }: { schoolId: string }) {
  const credits = useAsync(() => schoolsApi.credits(schoolId), [schoolId])
  const [period, setPeriod] = useState('')
  const statement = useAsync(() => schoolsApi.statement(schoolId, period || undefined), [schoolId, period])

  if (credits.loading && !credits.data) return <LoadingState />
  if (credits.error || !credits.data) return <ErrorState message={credits.error} onRetry={credits.reload} />
  const { balance: b, margin, grants } = credits.data

  return (
    <>
      <div className="grid grid--metrics">
        <MetricCard label={`Franquia de ${monthLabel(b.period)}`} value={formatNumber(b.allowance)} hint={CREDITS_MODE[b.mode] ?? b.mode} />
        <MetricCard label="Créditos usados" value={formatNumber(b.used)} />
        <MetricCard label="Disponível" value={formatNumber(b.available)} hint={b.blocked ? <StatusBadge tone="danger">Bloqueada sem saldo</StatusBadge> : undefined} />
        {margin && (
          <>
            <MetricCard label="Receita do contrato no mês" value={formatCents(margin.revenue_cents)} hint="Valor contratado, não recebido" />
            <MetricCard label="Custo de IA no mês" value={formatCents(margin.cost_cents)} estimated hint={formatMicroUSD(margin.cost_micro_usd)} />
            <MetricCard label="Margem da IA no mês" value={formatCents(margin.margin_cents)} estimated />
          </>
        )}
      </div>

      <CreditsConfigCard key={`${b.allowance}|${b.mode}`} schoolId={schoolId} allowance={b.allowance} mode={b.mode} onSaved={credits.reload} />

      <Card
        title="Extrato do mês"
        actions={
          statement.data?.periods?.length ? (
            <SelectFilter
              label="Mês"
              value={period}
              onChange={setPeriod}
              allLabel="Mês corrente"
              options={statement.data.periods.map((p) => ({ value: p, label: monthLabel(p) }))}
            />
          ) : undefined
        }
      >
        {statement.loading && !statement.data ? (
          <LoadingState />
        ) : statement.error || !statement.data ? (
          <ErrorState message={statement.error} onRetry={statement.reload} />
        ) : (
          <>
            <dl className="dl">
              <div>
                <dt>Usos</dt>
                <dd>{formatNumber(statement.data.summary.uses)}</dd>
              </div>
              <div>
                <dt>Créditos usados</dt>
                <dd>{formatNumber(statement.data.summary.used)}</dd>
              </div>
              <div>
                <dt>Da franquia</dt>
                <dd>{formatNumber(statement.data.summary.from_allowance)}</dd>
              </div>
              <div>
                <dt>De pacotes</dt>
                <dd>{formatNumber(statement.data.summary.from_packages)}</dd>
              </div>
              <div>
                <dt>Sem saldo</dt>
                <dd>{formatNumber(statement.data.summary.overage)}</dd>
              </div>
            </dl>
            <div className="grid grid--2" style={{ marginTop: 16 }}>
              <DataTable
                columns={[
                  { key: 'feature', header: 'Funcionalidade', render: (f) => AI_FEATURE_LABEL[f.feature] ?? f.feature },
                  { key: 'uses', header: 'Usos', align: 'right', render: (f) => formatNumber(f.uses) },
                  { key: 'credits', header: 'Créditos', align: 'right', sortValue: (f) => f.credits, render: (f) => formatNumber(f.credits) },
                ]}
                rows={statement.data.by_feature ?? []}
                rowKey={(f) => f.feature}
                pageSize={10}
                empty="Nenhum uso de IA neste mês."
              />
              <DataTable
                columns={[
                  {
                    key: 'name',
                    header: 'Pessoa',
                    render: (u) => (
                      <>
                        {u.name || 'Sem usuário'}
                        <div className="cell-sub">{ROLE_LABEL[u.role] ?? u.role}</div>
                      </>
                    ),
                  },
                  { key: 'uses', header: 'Usos', align: 'right', render: (u) => formatNumber(u.uses) },
                  { key: 'credits', header: 'Créditos', align: 'right', sortValue: (u) => u.credits, render: (u) => formatNumber(u.credits) },
                ]}
                rows={statement.data.by_user ?? []}
                rowKey={(u) => u.user_id || 'sem-usuario'}
                pageSize={10}
                empty="Ninguém usou IA neste mês."
              />
            </div>
          </>
        )}
      </Card>

      <Card title="Créditos liberados">
        <DataTable
          columns={[
            { key: 'created', header: 'Liberado em', render: (g) => formatDate(g.created_at) },
            { key: 'reason', header: 'Motivo', render: (g) => (g.note ? `${GRANT_REASON[g.reason] ?? g.reason} · ${g.note}` : (GRANT_REASON[g.reason] ?? g.reason)) },
            { key: 'credits', header: 'Créditos', align: 'right', render: (g) => formatNumber(g.credits) },
            { key: 'remaining', header: 'Restante', align: 'right', render: (g) => formatNumber(g.remaining) },
            { key: 'expires', header: 'Vale até', render: (g) => (g.usable ? formatDate(g.expires_at) : <span className="muted">Expirado</span>) },
          ]}
          rows={grants ?? []}
          rowKey={(g) => g.id}
          pageSize={10}
          empty="Nenhum crédito extra liberado."
        />
      </Card>
    </>
  )
}
