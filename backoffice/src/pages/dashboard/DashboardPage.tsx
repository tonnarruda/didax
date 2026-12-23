import { useState } from 'react'
import { Link } from 'react-router-dom'
import { commercialApi } from '@/api/commercial'
import { dashboardApi, type DashAlert, type Overview } from '@/api/dashboard'
import { organizationsApi } from '@/api/organizations'
import { useAuth } from '@/auth/AuthProvider'
import { useAsync } from '@/hooks/useAsync'
import { can } from '@/permissions/permissions'
import { Async, Badge, BarList, Card, ColumnChart, EmptyState, FilterBar, Kpi, KpiGrid, PageHeader, SelectFilter } from '@/ui'
import { formatCents, formatDateTime, formatNumber } from '@/utils/format'

const PERIODS = [
  { value: '7', label: 'Últimos 7 dias' },
  { value: '30', label: 'Últimos 30 dias' },
  { value: '90', label: 'Últimos 90 dias' },
  { value: '365', label: 'Últimos 12 meses' },
]

const ALERT_LINKS: Record<string, string> = {
  analytics: '/analytics',
  financeiro: '/financeiro',
  contratos: '/contratos',
  ia: '/ia',
  monitoramento: '/monitoramento',
}

const month = (m: string) => {
  const [y, mm] = m.split('-').map(Number)
  return new Date(y, mm - 1, 1).toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '')
}

/** Dashboard geral (RF-001): indicadores, gráficos e alertas, com filtros. */
export function DashboardPage() {
  const { operator } = useAuth()
  const [days, setDays] = useState('30')
  const [org, setOrg] = useState('')
  const [status, setStatus] = useState('')
  const [plan, setPlan] = useState('')
  const state = useAsync(() => dashboardApi.overview({ days: Number(days), organization_id: org, status, plan_id: plan }), [days, org, status, plan])
  const orgs = useAsync(() => (can(operator, 'organizacoes.ler') ? organizationsApi.list().then((r) => r.items) : Promise.resolve([])), [])
  const plans = useAsync(() => (can(operator, 'contratos.ler') ? commercialApi.plans().then((r) => r.items) : Promise.resolve([])), [])
  const financeFirst = operator?.role === 'financeiro'
  const techFirst = operator?.role === 'tecnico'

  return (
    <>
      <PageHeader title={`Olá, ${operator?.name.split(' ')[0] ?? ''}`} subtitle="Visão geral da plataforma." />
      <FilterBar>
        <SelectFilter label="Período" value={days} onChange={setDays} options={PERIODS} allLabel={null} />
        <SelectFilter label="Organização" value={org} onChange={setOrg} options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))} allLabel="Todas" />
        <SelectFilter
          label="Situação da escola"
          value={status}
          onChange={setStatus}
          allLabel="Todas"
          options={[
            { value: 'active', label: 'Ativas' },
            { value: 'onboarding', label: 'Em implantação' },
            { value: 'suspended', label: 'Suspensas' },
          ]}
        />
        <SelectFilter label="Plano" value={plan} onChange={setPlan} options={(plans.data ?? []).map((p) => ({ value: p.id, label: p.name }))} allLabel="Todos" />
      </FilterBar>
      <Async state={state}>
        {(ov) => (
          <>
            <Alerts alerts={ov.alerts} />
            {financeFirst ? (
              <>
                <FinanceKpis ov={ov} />
                <OperationKpis ov={ov} />
              </>
            ) : (
              <>
                <OperationKpis ov={ov} />
                <FinanceKpis ov={ov} />
              </>
            )}
            <Charts ov={ov} techFirst={techFirst} />
            <p className="muted small">
              Período de {ov.from.split('-').reverse().join('/')} a {ov.to.split('-').reverse().join('/')} · atualizado em {formatDateTime(ov.generated_at)} (os números ficam até 1 minuto em cache).
            </p>
          </>
        )}
      </Async>
    </>
  )
}

function OperationKpis({ ov }: { ov: Overview }) {
  return (
    <KpiGrid>
      <Kpi label="Organizações ativas" value={formatNumber(ov.orgs_active)} to="/organizacoes" />
      <Kpi label="Escolas ativas" value={formatNumber(ov.schools_active)} hint={`${ov.schools_total} no total`} to="/escolas" />
      <Kpi label="Escolas em implantação" value={formatNumber(ov.schools_onboarding)} to="/escolas" />
      <Kpi label="Escolas suspensas" value={formatNumber(ov.schools_suspended)} tone={ov.schools_suspended ? 'warn' : undefined} to="/escolas" />
      <Kpi label="Professores" value={formatNumber(ov.teachers_registered)} hint={`${formatNumber(ov.teachers_active)} ativos no período`} to="/analytics" />
      <Kpi label="Alunos cadastrados" value={formatNumber(ov.students_registered)} to="/analytics" />
    </KpiGrid>
  )
}

function FinanceKpis({ ov }: { ov: Overview }) {
  return (
    <KpiGrid>
      <Kpi label="Receita recorrente (MRR)" value={formatCents(ov.mrr_cents)} to="/financeiro" />
      <Kpi label="Custo de IA no período" value={formatCents(ov.ai_cost_cents)} to="/ia" />
      <Kpi label="Margem estimada" value={formatCents(ov.margin_cents)} tone={ov.margin_cents < 0 ? 'danger' : undefined} hint={`MRR − IA dos últimos 30 dias (${formatCents(ov.ai_cost_30d_cents)})`} to="/financeiro" />
      <Kpi label="Operações de IA" value={formatNumber(ov.ai_operations)} to="/ia" />
    </KpiGrid>
  )
}

function Alerts({ alerts }: { alerts: DashAlert[] }) {
  const [all, setAll] = useState(false)
  if (!alerts.length) return null
  const shown = all ? alerts : alerts.slice(0, 6)
  return (
    <Card title="Alertas operacionais" subtitle={`${alerts.length} ${alerts.length === 1 ? 'alerta' : 'alertas'}`}>
      <ul className="alert-list">
        {shown.map((a, i) => (
          <li key={`${a.kind}-${i}`} className="alert-item">
            <Badge tone={a.severity === 'critico' ? 'danger' : a.severity === 'aviso' ? 'warn' : 'info'}>{a.severity === 'critico' ? 'Crítico' : a.severity === 'aviso' ? 'Aviso' : 'Info'}</Badge>
            <span className="alert-item__text">
              <strong>{a.title}</strong>
              {a.detail && <span className="muted">{a.detail}</span>}
            </span>
            {a.kind === 'franquia_ia' && a.school_id ? (
              <Link to={`/contratos/escola/${encodeURIComponent(a.school_id)}`}>Ver franquia</Link>
            ) : a.kind === 'alunos_faturaveis' && a.school_id ? (
              <Link to={`/contratos/escola/${encodeURIComponent(a.school_id)}`}>Decidir contagem</Link>
            ) : a.kind === 'saldo_provedor' ? (
              <Link to="/financeiro/saldo-provedor">Ver saldo</Link>
            ) : a.school_id ? (
              <Link to={`/escolas/${a.school_id}`}>Ver escola</Link>
            ) : (
              a.link && ALERT_LINKS[a.link] && <Link to={ALERT_LINKS[a.link]}>Ver</Link>
            )}
          </li>
        ))}
      </ul>
      {alerts.length > 6 && (
        <button type="button" className="btn btn--ghost btn--sm" onClick={() => setAll((v) => !v)}>
          {all ? 'Mostrar menos' : `Ver todos os ${alerts.length}`}
        </button>
      )}
    </Card>
  )
}

function Charts({ ov, techFirst }: { ov: Overview; techFirst: boolean }) {
  const pts = (list: { month: string; cents: number }[]) => list.map((m) => ({ label: month(m.month), value: m.cents }))
  const count = (v: number) => formatNumber(v)
  const cards = [
    <Card key="orgs">
      <ColumnChart title="Organizações ativas" points={pts(ov.orgs_series)} format={count} />
    </Card>,
    <Card key="schools">
      <ColumnChart title="Escolas cadastradas" points={pts(ov.schools_series)} format={count} />
    </Card>,
    <Card key="mrr">
      <ColumnChart title="Receita recorrente (MRR)" points={pts(ov.mrr_series)} format={formatCents} />
    </Card>,
    <Card key="ai">
      <ColumnChart title="Custo de IA por mês" points={pts(ov.ai_cost_series)} format={formatCents} />
    </Card>,
    <Card key="cmp">
      <ColumnChart
        title="Receita × custo de IA"
        points={pts(ov.mrr_series)}
        secondary={pts(ov.ai_cost_series)}
        primaryLabel="Receita (MRR)"
        secondaryLabel="Custo de IA"
        format={formatCents}
      />
    </Card>,
    <Card key="feat">
      {ov.features.length ? (
        <BarList title="Funcionalidades mais usadas" items={ov.features.slice(0, 8).map((f) => ({ label: f.label, value: f.operations }))} format={count} />
      ) : (
        <EmptyState title="Sem uso de IA no período" />
      )}
    </Card>,
  ]
  const ordered = techFirst ? [cards[3], cards[5], cards[0], cards[1], cards[2], cards[4]] : cards
  return <div className="grid-2">{ordered}</div>
}
