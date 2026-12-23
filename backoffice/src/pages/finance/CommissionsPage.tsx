import { useState } from 'react'
import { Link } from 'react-router-dom'
import { monetizationApi, type CommissionLine } from '@/api/finance'
import { useAsync } from '@/hooks/useAsync'
import { Async, DataTable, FilterBar, Kpi, KpiGrid, type Column } from '@/ui'
import { currentMonth, formatCents, formatMonth } from '@/utils/format'

const money = (c: number) => (c / 100).toFixed(2)

/**
 * Comissão comercial (DIDAX-COM-005 §8): % do recebido nos primeiros meses
 * de cada contrato, pelo mês do pagamento. Fora da base: implantação,
 * impostos, estornos e o que ainda não foi pago. Renovação não tem comissão.
 */
export function CommissionsPage() {
  const [period, setPeriod] = useState(currentMonth())
  const state = useAsync(() => monetizationApi.commissions(period), [period])

  const columns: Column<CommissionLine>[] = [
    { key: 'rep', header: 'Responsável', primary: true, sort: (r) => r.sales_rep.toLowerCase(), csv: (r) => r.sales_rep, render: (r) => r.sales_rep || <span className="muted">Sem responsável</span> },
    {
      key: 'school', header: 'Escola', sort: (r) => r.school_name.toLowerCase(), csv: (r) => r.school_name,
      render: (r) => <Link to={`/contratos/escola/${encodeURIComponent(r.school_id)}`}>{r.school_name || r.school_id}</Link>,
    },
    { key: 'cond', header: 'Condição', hideOnMobile: true, csv: (r) => `${r.pct}% por ${r.months} meses`, render: (r) => `${r.pct}% por ${r.months} meses` },
    { key: 'received', header: 'Recebido elegível', align: 'right', sort: (r) => r.received_cents, csv: (r) => money(r.received_cents), render: (r) => formatCents(r.received_cents) },
    { key: 'tax', header: 'Impostos', align: 'right', hideOnMobile: true, csv: (r) => money(r.tax_cents), render: (r) => formatCents(r.tax_cents) },
    { key: 'base', header: 'Base', align: 'right', hideOnMobile: true, csv: (r) => money(r.base_cents), render: (r) => formatCents(r.base_cents) },
    { key: 'commission', header: 'Comissão', align: 'right', sort: (r) => r.commission_cents, csv: (r) => money(r.commission_cents), render: (r) => formatCents(r.commission_cents) },
  ]

  return (
    <div className="stack">
      <FilterBar>
        <label className="filter">
          <span className="filter__label">Mês do recebimento</span>
          <input type="month" className="input" value={period} onChange={(e) => e.target.value && setPeriod(e.target.value)} />
        </label>
      </FilterBar>
      <Async state={state}>
        {(rep) => (
          <>
            <KpiGrid>
              <Kpi label="Comissão do mês" value={formatCents(rep.total_cents)} hint={`${rep.lines.length} contrato(s)`} />
              {rep.by_rep
                .slice()
                .sort((a, b) => b.commission_cents - a.commission_cents)
                .map((r) => (
                  <Kpi key={r.sales_rep || '-'} label={r.sales_rep || 'Sem responsável'} value={formatCents(r.commission_cents)} />
                ))}
            </KpiGrid>
            <DataTable
              columns={columns}
              rows={rep.lines}
              rowKey={(r) => r.contract_id}
              exportName={`comissoes-${rep.period}`}
              caption={`Comissões · ${formatMonth(rep.period)}`}
              emptyTitle="Nenhuma comissão no mês"
              emptyMessage="A comissão aparece quando uma escola paga uma das primeiras mensalidades de um contrato novo."
            />
            <p className="muted small">
              Base = recebido nas mensalidades elegíveis, sem a implantação, menos {rep.tax_pct}% de impostos (premissa das Configurações). O responsável e a condição
              ficam no contrato; a condição padrão está nas condições comerciais.
            </p>
          </>
        )}
      </Async>
    </div>
  )
}
