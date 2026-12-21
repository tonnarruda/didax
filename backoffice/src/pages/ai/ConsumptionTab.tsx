import { useMemo, useState } from 'react'
import { aiApi, type AIConsumption, type UsageLine } from '@/api/ai'
import { aiOpsApi } from '@/api/aiOps'
import { organizationsApi } from '@/api/organizations'
import { schoolsApi } from '@/api/schools'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { can } from '@/permissions/permissions'
import { Async, Card, ColumnChart, DataTable, DateFilter, FilterBar, Kpi, KpiGrid, SelectFilter, Tabs, type Column } from '@/ui'
import { formatCents, formatNumber, formatPercent } from '@/utils/format'
import { addDays, daysBetween, formatAvgCents, formatDay, formatFx, formatTokens, todayBRT } from './aiFormat'

type Segment = 'organizacao' | 'escola' | 'professor' | 'modelo' | 'funcionalidade'

const SEGMENTS: { key: Segment; label: string; field: keyof AIConsumption; name: string; extra?: string; features?: boolean }[] = [
  { key: 'organizacao', label: 'Por organização', field: 'by_organization', name: 'Organização', features: true },
  { key: 'escola', label: 'Por escola', field: 'by_school', name: 'Escola', extra: 'Organização', features: true },
  { key: 'professor', label: 'Por professor', field: 'by_teacher', name: 'Professor', extra: 'Escola', features: true },
  { key: 'modelo', label: 'Por provedor e modelo', field: 'by_model', name: 'Modelo', extra: 'Provedor' },
  { key: 'funcionalidade', label: 'Por funcionalidade', field: 'by_feature', name: 'Funcionalidade' },
]

/** Acima de 62 dias o gráfico agrupa por mês. */
const DAILY_LIMIT = 62

const monthLabel = (m: string) => {
  const [y, mm] = m.split('-').map(Number)
  if (!y || !mm) return m
  return new Date(y, mm - 1, 1).toLocaleDateString('pt-BR', { month: 'short', year: '2-digit' }).replace('.', '')
}

/** Consumo de IA (RF-007, D-14): totais diários por organização, escola, professor, modelo e funcionalidade. */
export function ConsumptionTab() {
  const { operator } = useAuth()
  const today = todayBRT()
  const [from, setFrom] = useState(addDays(today, -29))
  const [to, setTo] = useState(today)
  const [org, setOrg] = useState('')
  const [school, setSchool] = useState('')
  const [segment, setSegment] = useState<Segment>('organizacao')
  const [metric, setMetric] = useState<'cost' | 'ops'>('cost')

  const invalidRange = !!from && !!to && from > to
  const state = useAsync(
    () => (invalidRange ? Promise.reject(new Error('A data inicial precisa ser anterior à final.')) : aiApi.consumption({ from, to, organization_id: org, school_id: school })),
    [from, to, org, school, invalidRange],
  )
  const orgs = useAsync(() => (can(operator, 'organizacoes.ler') ? organizationsApi.list().then((r) => r.items) : Promise.resolve([])), [])
  const schools = useAsync(() => (can(operator, 'organizacoes.ler') ? schoolsApi.list() : Promise.resolve([])), [])
  const spend = useAsync(() => aiOpsApi.spend({ school }), [school])

  const schoolOptions = useMemo(
    () => (schools.data ?? []).filter((s) => !org || s.organization_id === org).map((s) => ({ value: s.id, label: s.name })),
    [schools.data, org],
  )

  return (
    <>
      <p className="notice">
        Custo interno da DIDAX com os provedores de IA, convertido em reais pelo câmbio indicado. <strong>Não é faturamento</strong> nem o valor cobrado das escolas.
      </p>
      <FilterBar>
        <DateFilter label="De" value={from} onChange={setFrom} />
        <DateFilter label="Até" value={to} onChange={setTo} />
        <SelectFilter
          label="Organização"
          value={org}
          onChange={(v) => {
            setOrg(v)
            setSchool('')
          }}
          options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))}
          allLabel="Todas"
        />
        <SelectFilter label="Escola" value={school} onChange={setSchool} options={schoolOptions} allLabel="Todas" />
      </FilterBar>
      <Async state={state}>
        {(c) => (
          <>
            <KpiGrid>
              <Kpi label="Operações" value={formatNumber(c.total.operations)} hint={`${formatNumber(c.total.errors)} com erro`} />
              <Kpi label="Custo no período" value={formatCents(c.total.cost_cents)} />
              <Kpi label="Custo médio por operação" value={formatAvgCents(c.total.cost_cents, c.total.operations)} />
              <Kpi
                label="Taxa de sucesso"
                value={c.total.operations ? formatPercent(c.total.success_rate / 100) : '—'}
                tone={c.total.operations && c.total.success_rate < 95 ? 'warn' : undefined}
              />
              <Kpi label="Tokens de entrada" value={formatTokens(c.total.input_tokens)} hint="Inclui leitura e escrita em cache" />
              <Kpi label="Tokens de saída" value={formatTokens(c.total.output_tokens)} />
              <Kpi label="Câmbio usado" value={formatFx(c.brl_per_usd_cents)} hint="Custo original em dólar" />
            </KpiGrid>
            <SeriesCard c={c} metric={metric} onMetric={setMetric} />
            <Card title="Detalhamento" subtitle={`${formatDay(c.from)} a ${formatDay(c.to)}`}>
              <div className="stack">
                <Tabs label="Visão do consumo" items={SEGMENTS.map((s) => ({ key: s.key, label: s.label }))} active={segment} onChange={(k) => setSegment(k as Segment)} />
                <SegmentTable c={c} segment={segment} />
                {segment === 'modelo' && <p className="muted small">Latência por chamada ainda não entra no consumo diário; a taxa de sucesso vem dos erros registrados.</p>}
              </div>
            </Card>
          </>
        )}
      </Async>
      {spend.data && spend.data.current && (
        <Card title="Mês corrente" subtitle={spend.data.school_name ? `Só ${spend.data.school_name}` : 'Todas as escolas'}>
          <dl className="dl">
            <dt>Gasto até agora</dt>
            <dd>{formatCents(spend.data.total.cost_cents)}</dd>
            <dt>Projeção do mês</dt>
            <dd>
              {formatCents(spend.data.projection_cents)}{' '}
              <span className="muted small">
                ({spend.data.days_elapsed} de {spend.data.days_in_month} dias)
              </span>
            </dd>
          </dl>
        </Card>
      )}
    </>
  )
}

function SeriesCard({ c, metric, onMetric }: { c: AIConsumption; metric: 'cost' | 'ops'; onMetric: (m: 'cost' | 'ops') => void }) {
  const monthly = daysBetween(c.from, c.to) > DAILY_LIMIT
  const lines = monthly ? c.by_month : c.by_day
  const points = lines.map((l) => ({
    label: monthly ? monthLabel(l.key) : formatDay(l.key).slice(0, 5),
    value: metric === 'cost' ? l.cost_cents : l.operations,
  }))
  const title = `${metric === 'cost' ? 'Custo' : 'Operações'} por ${monthly ? 'mês' : 'dia'}`
  return (
    <Card
      title={title}
      actions={
        <SelectFilter
          label="Mostrar"
          value={metric}
          onChange={(v) => onMetric(v as 'cost' | 'ops')}
          allLabel={null}
          options={[
            { value: 'cost', label: 'Custo (R$)' },
            { value: 'ops', label: 'Operações' },
          ]}
        />
      }
    >
      {points.length ? (
        <ColumnChart title={title} points={points} format={metric === 'cost' ? formatCents : formatNumber} />
      ) : (
        <p className="muted">Sem uso de IA no período.</p>
      )}
    </Card>
  )
}

function SegmentTable({ c, segment }: { c: AIConsumption; segment: Segment }) {
  const seg = SEGMENTS.find((s) => s.key === segment)!
  const rows = c[seg.field] as UsageLine[]
  const columns: Column<UsageLine>[] = [
    {
      key: 'label', header: seg.name, primary: true, sort: (l) => l.label.toLowerCase(), csv: (l) => l.label,
      render: (l) => <span className="cell-title">{l.label || '—'}</span>,
    },
    { key: 'ops', header: 'Operações', align: 'right', sort: (l) => l.operations, csv: (l) => l.operations, render: (l) => formatNumber(l.operations) },
    {
      key: 'success', header: 'Sucesso', align: 'right', sort: (l) => l.success_rate, csv: (l) => l.success_rate.toFixed(1),
      render: (l) => formatPercent(l.success_rate / 100), hideOnMobile: true,
    },
    { key: 'in', header: 'Tokens entrada', align: 'right', sort: (l) => l.input_tokens, csv: (l) => l.input_tokens, render: (l) => formatTokens(l.input_tokens), hideOnMobile: true },
    { key: 'out', header: 'Tokens saída', align: 'right', sort: (l) => l.output_tokens, csv: (l) => l.output_tokens, render: (l) => formatTokens(l.output_tokens), hideOnMobile: true },
    ...(seg.features
      ? [{ key: 'features', header: 'Funcionalidades', align: 'right', sort: (l: UsageLine) => l.features, csv: (l: UsageLine) => l.features, render: (l: UsageLine) => formatNumber(l.features), hideOnMobile: true } as Column<UsageLine>]
      : []),
    { key: 'cost', header: 'Custo', align: 'right', sort: (l) => l.cost_cents, csv: (l) => (l.cost_cents / 100).toFixed(2), render: (l) => formatCents(l.cost_cents) },
    {
      key: 'avg', header: 'Custo médio', align: 'right', sort: (l) => (l.operations ? l.cost_cents / l.operations : 0),
      csv: (l) => (l.operations ? (l.cost_cents / l.operations / 100).toFixed(4) : ''), render: (l) => formatAvgCents(l.cost_cents, l.operations),
    },
  ]
  if (seg.extra) {
    columns.splice(1, 0, { key: 'extra', header: seg.extra, sort: (l) => (l.extra ?? '').toLowerCase(), csv: (l) => l.extra, render: (l) => l.extra || '—' })
  }
  return (
    <DataTable
      columns={columns}
      rows={rows}
      rowKey={(l) => l.key || l.label}
      exportName={`consumo-ia-${segment}-${c.from}-a-${c.to}`}
      emptyTitle="Sem uso de IA no período"
      emptyMessage="Mude o período ou os filtros."
    />
  )
}
