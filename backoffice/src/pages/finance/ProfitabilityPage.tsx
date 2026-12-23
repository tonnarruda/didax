import { useState } from 'react'
import { Link } from 'react-router-dom'
import { monetizationApi, type SchoolProfit } from '@/api/finance'
import { useAsync } from '@/hooks/useAsync'
import { Async, Badge, Card, DataTable, FilterBar, Kpi, KpiGrid, type Column } from '@/ui'
import { currentMonth, formatCents, formatMonth, formatPercent } from '@/utils/format'

const money = (c: number) => (c / 100).toFixed(2)

/**
 * Rentabilidade por escola (DIDAX-COM-005 §10 e §12.4), em competência: a
 * receita é o faturado no mês mais o Letramento vendido; impostos, meio de
 * pagamento e inadimplência saem pelas premissas das Configurações.
 * Margem de contribuição não é lucro: o resultado operacional desconta os
 * custos fixos rateados, e o consolidado, o pró-labore.
 */
export function ProfitabilityPage() {
  const [period, setPeriod] = useState(currentMonth())
  const state = useAsync(() => monetizationApi.profitability(period), [period])

  const columns: Column<SchoolProfit>[] = [
    {
      key: 'school', header: 'Escola', primary: true, sort: (r) => r.school_name.toLowerCase(), csv: (r) => r.school_name,
      render: (r) => (
        <Link className="cell-title" to={`/contratos/escola/${encodeURIComponent(r.school_id)}`} onClick={(e) => e.stopPropagation()}>
          {r.school_name || r.school_id}
        </Link>
      ),
    },
    { key: 'revenue', header: 'Receita', align: 'right', sort: (r) => r.revenue_cents, csv: (r) => money(r.revenue_cents), render: (r) => formatCents(r.revenue_cents) },
    { key: 'deductions', header: 'Deduções', align: 'right', hideOnMobile: true,
      csv: (r) => money(r.tax_cents + r.payment_fee_cents + r.default_cents),
      render: (r) => (
        <span title="Impostos, meio de pagamento e provisão de inadimplência">
          {formatCents(r.tax_cents + r.payment_fee_cents + r.default_cents)}
          <span className="cell-sub">impostos, pagamento e inadimplência</span>
        </span>
      ) },
    { key: 'ai', header: 'IA', align: 'right', sort: (r) => r.ai_cost_cents + r.literacy_ai_cost_cents, csv: (r) => money(r.ai_cost_cents + r.literacy_ai_cost_cents),
      render: (r) => (
        <span title={`Licença ${formatCents(r.ai_cost_cents)} · Letramento ${formatCents(r.literacy_ai_cost_cents)}`}>
          {formatCents(r.ai_cost_cents + r.literacy_ai_cost_cents)}
          {r.ai_share_pct > 15 && <> <Badge tone="warn">{r.ai_share_pct}% do MRR</Badge></>}
        </span>
      ) },
    { key: 'other', header: 'Outros custos', align: 'right', hideOnMobile: true,
      sort: (r) => r.support_cents + r.commission_cents + r.setup_cost_cents,
      csv: (r) => money(r.support_cents + r.commission_cents + r.setup_cost_cents),
      render: (r) => (
        <span title={`Suporte ${formatCents(r.support_cents)} · comissão ${formatCents(r.commission_cents)} · implantação ${formatCents(r.setup_cost_cents)}`}>
          {formatCents(r.support_cents + r.commission_cents + r.setup_cost_cents)}
          <span className="cell-sub">
            Suporte {formatCents(r.support_cents)} · comissão {formatCents(r.commission_cents)}
            {r.setup_cost_cents ? ` · implantação ${formatCents(r.setup_cost_cents)}` : ''}
          </span>
        </span>
      ) },
    { key: 'contribution', header: 'Margem', align: 'right', sort: (r) => r.contribution_cents, csv: (r) => money(r.contribution_cents),
      render: (r) => (
        <span className={r.contribution_cents < 0 ? 'kpi__value--danger' : undefined} style={{ whiteSpace: 'nowrap' }}>
          {formatCents(r.contribution_cents)} <span className="muted small">{r.revenue_cents ? formatPercent(r.contribution_pct / 100) : ''}</span>
        </span>
      ) },
    { key: 'operating', header: 'Resultado', align: 'right', sort: (r) => r.operating_cents, csv: (r) => money(r.operating_cents),
      render: (r) => <span className={r.operating_cents < 0 ? 'kpi__value--danger' : undefined} style={{ whiteSpace: 'nowrap' }}>{formatCents(r.operating_cents)}</span> },
  ]

  return (
    <div className="stack">
      <FilterBar>
        <label className="filter">
          <span className="filter__label">Competência</span>
          <input type="month" className="input" value={period} onChange={(e) => e.target.value && setPeriod(e.target.value)} />
        </label>
      </FilterBar>
      <Async state={state}>
        {(rep) => (
          <>
            <KpiGrid>
              <Kpi label="Receita do mês" value={formatCents(rep.total.revenue_cents)} hint={`Recebido: ${formatCents(rep.total.received_cents)}`} />
              <Kpi
                label="Margem de contribuição"
                value={formatCents(rep.total.contribution_cents)}
                tone={rep.total.contribution_cents < 0 ? 'danger' : 'ok'}
                hint={rep.total.revenue_cents ? formatPercent(rep.total.contribution_pct / 100) + ' da receita' : undefined}
              />
              <Kpi label="IA" value={formatCents(rep.total.ai_cost_cents + rep.total.literacy_ai_cost_cents)} hint={`${rep.total.ai_share_pct}% do MRR (licença)`} tone={rep.total.ai_share_pct > 15 ? 'warn' : undefined} />
              <Kpi label="Resultado operacional" value={formatCents(rep.total.operating_cents)} tone={rep.total.operating_cents < 0 ? 'danger' : undefined} hint={`Custos fixos: ${formatCents(rep.params.fixed_costs_cents)}`} />
              <Kpi
                label="Após pró-labore"
                value={formatCents(rep.result_after_pro_labore_cents)}
                tone={rep.result_after_pro_labore_cents < 0 ? 'danger' : undefined}
                hint={rep.params.pro_labore_cents ? `Pró-labore: ${formatCents(rep.params.pro_labore_cents)}` : 'Pró-labore não configurado'}
              />
            </KpiGrid>
            <DataTable
              columns={columns}
              rows={rep.schools}
              rowKey={(r) => r.school_id}
              exportName={`rentabilidade-${rep.period}`}
              caption={`Rentabilidade · ${formatMonth(rep.period)}`}
              emptyTitle="Nenhuma escola com receita ou custo no mês"
            />
            <Card title="Premissas">
              <p className="muted small">
                Impostos {rep.params.tax_pct}% · meios de pagamento {rep.params.payment_fee_pct}% · inadimplência {rep.params.default_pct}% do faturado ·
                suporte {formatCents(rep.params.support_cents)} por escola · implantação {formatCents(rep.params.setup_cost_cents)} no mês de início do contrato novo ·
                custos fixos {formatCents(rep.params.fixed_costs_cents)} rateados entre as escolas com contrato. A comissão é a do recebido no mês. Os impostos são
                estimados pela premissa, não os efetivos: confirme o percentual com a contabilidade. Altere as premissas em{' '}
                <Link to="/configuracoes">Configurações › Rentabilidade</Link>.
              </p>
            </Card>
          </>
        )}
      </Async>
    </div>
  )
}
