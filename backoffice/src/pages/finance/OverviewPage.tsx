import { financeApi } from '@/api/finance'
import { useAsync } from '@/hooks/useAsync'
import { Async, Card, ColumnChart, EmptyState, Kpi, KpiGrid } from '@/ui'
import { formatCents, formatNumber, formatPercent } from '@/utils/format'
import { monthShort } from './money'

/** Indicadores financeiros (RF-006): MRR, ARR, inadimplência, ticket, churn. */
export function OverviewPage() {
  const state = useAsync(() => financeApi.overview(), [])
  return (
    <Async state={state}>
      {(f) => (
        <div className="stack">
          <KpiGrid>
            <Kpi label="MRR" value={formatCents(f.mrr_cents)} hint="Mensalidade dos contratos vigentes" />
            <Kpi label="ARR" value={formatCents(f.arr_cents)} hint="MRR × 12" />
            <Kpi
              label="Inadimplência"
              value={formatCents(f.overdue_cents)}
              tone={f.overdue_cents > 0 ? 'danger' : 'ok'}
              hint={`${formatNumber(f.overdue_count)} cobrança(s) · ${formatNumber(f.overdue_schools)} escola(s)`}
              to="/financeiro/cobrancas?situacao=vencida"
            />
            <Kpi label="Ticket médio" value={formatCents(f.ticket_cents)} hint={`${formatNumber(f.paying_orgs)} organização(ões) pagante(s)`} />
            <Kpi label="Organizações pagantes" value={formatNumber(f.paying_orgs)} />
            <Kpi
              label="Churn de receita (mês)"
              value={formatPercent(f.churn_percent / 100)}
              tone={f.churn_percent > 0 ? 'warn' : undefined}
              hint={`${formatCents(f.churn_cents)} de MRR perdido`}
            />
            <Kpi label="Faturado no mês" value={formatCents(f.billed_month_cents)} />
            <Kpi label="Recebido no mês" value={formatCents(f.received_month_cents)} />
            <Kpi label="A vencer em 30 dias" value={formatCents(f.upcoming_cents)} hint={`${formatNumber(f.upcoming_count)} cobrança(s)`} to="/financeiro/cobrancas?situacao=a_vencer" />
            <Kpi
              label="Contratos vencendo"
              value={formatNumber(f.expiring_contracts)}
              tone={f.expiring_contracts > 0 ? 'warn' : undefined}
              hint="Nos próximos 30 dias"
              to="/contratos"
            />
            <Kpi label="Contratos vencidos" value={formatNumber(f.expired_contracts)} tone={f.expired_contracts > 0 ? 'danger' : undefined} to="/contratos?status=expired" />
          </KpiGrid>
          <Card title="MRR nos últimos 12 meses">
            {f.mrr_series.length ? (
              <ColumnChart title="MRR por mês" points={f.mrr_series.map((m) => ({ label: monthShort(m.month), value: m.cents }))} format={formatCents} />
            ) : (
              <EmptyState title="Sem histórico de MRR" message="O gráfico aparece quando houver contratos vigentes." />
            )}
          </Card>
          <p className="muted small">
            Cobranças pontuais não entram no MRR. Processamento automático de pagamento e emissão fiscal estão fora do escopo: os recebimentos são registrados em Cobranças.
          </p>
        </div>
      )}
    </Async>
  )
}
