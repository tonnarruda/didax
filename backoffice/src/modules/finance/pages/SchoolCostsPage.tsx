import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { Button, Card, DataTable, ErrorState, FilterBar, LoadingState, MonthPicker, PageHeader, SearchInput, Tabs, type Column } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { currentMonth, formatCents, formatNumber } from '@/utils/format'
import { EstimateNotice } from '../components/EstimateNotice'
import { FairUsePanel } from '../components/FairUsePanel'
import { OtherCostsPending } from '../components/OtherCostsPending'
import { financeApi } from '../services/api'
import { saveCsv } from '../utils/csv'
import { featureLabel } from '../utils/labels'
import { formatMicroUSD, spendBRL } from '../utils/money'
import { schoolCostsCsv, toSchoolRows, type SchoolCostRow } from '../utils/schoolRows'

const columns: Column<SchoolCostRow>[] = [
  {
    key: 'school',
    header: 'Escola',
    render: (s) => (
      <>
        <Link to={`/escolas/${encodeURIComponent(s.school_id)}`}>{s.school_name}</Link>
        {s.top_feature && <div className="cell-sub">Maior custo: {featureLabel(s.top_feature)}</div>}
      </>
    ),
    sortValue: (s) => s.school_name.toLowerCase(),
  },
  { key: 'revenue', header: 'Receita contratada', render: (s) => (s.revenue_cents > 0 ? formatCents(s.revenue_cents) : 'Sem contrato'), sortValue: (s) => s.revenue_cents, align: 'right' },
  {
    key: 'ai',
    header: 'Consumo de IA (estimado)',
    render: (s) => (
      <>
        {spendBRL(s.cost_cents, s.cost_micro_usd)}
        <div className="cell-sub">
          {formatMicroUSD(s.cost_micro_usd)} · {formatNumber(s.calls)} chamadas
        </div>
      </>
    ),
    sortValue: (s) => s.cost_cents,
    align: 'right',
  },
  { key: 'other', header: 'Outros custos variáveis', render: () => <span className="muted">Não disponível</span> },
  { key: 'variable', header: 'Custo variável total (estimado)', render: (s) => spendBRL(s.cost_cents, s.cost_micro_usd), sortValue: (s) => s.cost_cents, align: 'right' },
  {
    key: 'margin',
    header: 'Margem de contribuição (estimada)',
    render: (s) => (s.margin_cents == null ? <span className="muted">—</span> : formatCents(s.margin_cents)),
    sortValue: (s) => s.margin_cents ?? Number.NEGATIVE_INFINITY,
    align: 'right',
  },
]

/** Custos por escola (§3.6) e uso justo por pessoa. */
export function SchoolCostsPage() {
  const [tab, setTab] = useState('costs')
  const [period, setPeriod] = useState(currentMonth())
  const [q, setQ] = useState('')
  const spend = useAsync(() => financeApi.aiSpend(period), [period])
  const rows = useMemo(() => {
    const all = toSchoolRows(spend.data?.schools ?? [])
    const term = q.trim().toLowerCase()
    return term ? all.filter((r) => r.school_name.toLowerCase().includes(term)) : all
  }, [spend.data, q])

  return (
    <>
      <PageHeader title="Custos por escola" subtitle="Receita contratada, consumo de IA e margem de contribuição estimada por escola." />
      <FilterBar
        actions={
          tab === 'costs' && (
            <Button disabled={!spend.data || rows.length === 0} onClick={() => spend.data && saveCsv(schoolCostsCsv(spend.data.period, rows), `custos-por-escola-${spend.data.period}.csv`)}>
              Exportar CSV
            </Button>
          )
        }
      >
        <MonthPicker value={period} onChange={(v) => v && setPeriod(v)} />
        {tab === 'costs' && <SearchInput value={q} onChange={setQ} label="Buscar escola" placeholder="Nome da escola" />}
      </FilterBar>
      <Tabs
        tabs={[
          { id: 'costs', label: 'Custos por escola' },
          { id: 'fair', label: 'Uso justo' },
        ]}
        active={tab}
        onChange={setTab}
      >
        {tab === 'costs' ? (
          <>
            <EstimateNotice />
            {spend.loading && !spend.data ? (
              <LoadingState />
            ) : spend.error ? (
              <ErrorState message={spend.error} onRetry={spend.reload} />
            ) : (
              <Card>
                <p className="muted">
                  Filtro por funcionalidade: veja <Link to="/financeiro/funcionalidades">Custos por funcionalidade</Link> com a escola escolhida; a API não abre a
                  escola por funcionalidade nesta tabela. Filtro por provedor não se aplica: há um provedor integrado.
                </p>
                <DataTable columns={columns} rows={rows} rowKey={(s) => s.school_id} empty={q ? 'Nenhuma escola com esse nome.' : 'Nenhuma escola no mês.'} />
              </Card>
            )}
            <OtherCostsPending />
          </>
        ) : (
          <FairUsePanel period={period} />
        )}
      </Tabs>
    </>
  )
}
