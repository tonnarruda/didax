import { useState } from 'react'
import { AI_SHARE_ALERT_PCT, AI_SHARE_EXCEPTIONAL_PCT, aiOpsApi, type SpendSchool } from '@/api/aiOps'
import { useAsync } from '@/hooks/useAsync'
import { Async, Badge, Card, DataTable, FilterBar, Kpi, KpiGrid, SelectFilter, type Column } from '@/ui'
import { formatCents, formatMonth, formatNumber } from '@/utils/format'
import { featureLabel } from './aiFormat'

/** Faixa do custo de IA sobre o contrato (DIDAX-COM-001 §8.3 e §8.4). */
export function shareLevel(s: Pick<SpendSchool, 'share_pct' | 'revenue_cents'>): 'sem_contrato' | 'ok' | 'alerta' | 'excepcional' {
  if (!s.revenue_cents) return 'sem_contrato'
  if (s.share_pct > AI_SHARE_EXCEPTIONAL_PCT) return 'excepcional'
  if (s.share_pct > AI_SHARE_ALERT_PCT) return 'alerta'
  return 'ok'
}

export function ShareBadge({ s }: { s: Pick<SpendSchool, 'share_pct' | 'revenue_cents'> }) {
  switch (shareLevel(s)) {
    case 'sem_contrato':
      return <Badge>Sem contrato</Badge>
    case 'excepcional':
      return <Badge tone="danger">Uso excepcional ({s.share_pct}%)</Badge>
    case 'alerta':
      return <Badge tone="warn">Acima de {AI_SHARE_ALERT_PCT}% ({s.share_pct}%)</Badge>
    default:
      return <Badge tone="ok">{s.share_pct}%</Badge>
  }
}

const columns: Column<SpendSchool>[] = [
  { key: 'school', header: 'Escola', primary: true, sort: (s) => s.school_name.toLowerCase(), csv: (s) => s.school_name, render: (s) => <span className="cell-title">{s.school_name || s.school_id}</span> },
  { key: 'calls', header: 'Chamadas', align: 'right', sort: (s) => s.calls, csv: (s) => s.calls, render: (s) => formatNumber(s.calls), hideOnMobile: true },
  { key: 'cost', header: 'Custo de IA', align: 'right', sort: (s) => s.cost_cents, csv: (s) => (s.cost_cents / 100).toFixed(2), render: (s) => formatCents(s.cost_cents) },
  { key: 'revenue', header: 'Contrato/mês', align: 'right', sort: (s) => s.revenue_cents, csv: (s) => (s.revenue_cents / 100).toFixed(2), render: (s) => (s.revenue_cents ? formatCents(s.revenue_cents) : '—') },
  { key: 'share', header: '% do contrato', sort: (s) => (s.revenue_cents ? s.share_pct : -1), csv: (s) => (s.revenue_cents ? s.share_pct : ''), render: (s) => <ShareBadge s={s} /> },
  { key: 'top', header: 'Maior custo', csv: (s) => featureLabel(s.top_feature), render: (s) => featureLabel(s.top_feature), hideOnMobile: true },
]

/**
 * Custo de IA por escola no mês contra o valor mensal do contrato. Acima de
 * 15% a DIDAX recebe alerta; acima de 20% por dois meses seguidos, conversa
 * com a coordenação (cláusula de uso excepcional). O professor nunca vê isso.
 */
export function SchoolSpendTab() {
  const [period, setPeriod] = useState('')
  const state = useAsync(() => aiOpsApi.spend({ period: period || undefined }), [period])
  return (
    <Async state={state}>
      {(d) => {
        const alert = d.schools.filter((s) => shareLevel(s) === 'alerta').length
        const exceptional = d.schools.filter((s) => shareLevel(s) === 'excepcional').length
        const rows = [...d.schools].sort((a, b) => b.share_pct - a.share_pct || b.cost_cents - a.cost_cents)
        return (
          <>
            <p className="notice">
              Custo interno da DIDAX com IA, sem o Letramento (pago pelos pacotes de correções). Acima de {AI_SHARE_ALERT_PCT}% do contrato no mês a escola entra no painel de
              atenção; acima de {AI_SHARE_EXCEPTIONAL_PCT}% por dois meses seguidos, vale a cláusula de uso excepcional.
            </p>
            <FilterBar>
              <SelectFilter label="Mês" value={period || d.period} onChange={setPeriod} options={(d.periods ?? [d.period]).map((p) => ({ value: p, label: formatMonth(p) }))} allLabel={null} />
            </FilterBar>
            <KpiGrid>
              <Kpi label="Custo de IA no mês" value={formatCents(d.total.cost_cents)} hint={`${formatNumber(d.total.calls)} chamadas`} />
              {d.current && <Kpi label="Projeção do mês" value={formatCents(d.projection_cents)} hint={`${d.days_elapsed} de ${d.days_in_month} dias`} />}
              <Kpi label={`Acima de ${AI_SHARE_ALERT_PCT}%`} value={formatNumber(alert)} tone={alert ? 'warn' : undefined} hint="Escolas no mês" />
              <Kpi label={`Acima de ${AI_SHARE_EXCEPTIONAL_PCT}%`} value={formatNumber(exceptional)} tone={exceptional ? 'danger' : undefined} hint="Uso excepcional" />
            </KpiGrid>
            <Card title="Custo por escola" subtitle={d.current ? 'Mês em andamento: o percentual sobe até o fim do mês.' : formatMonth(d.period)}>
              <DataTable columns={columns} rows={rows} rowKey={(s) => s.school_id} exportName={`custo-ia-escolas-${d.period}`} emptyTitle="Nenhuma escola usou IA no mês" />
            </Card>
          </>
        )
      }}
    </Async>
  )
}
