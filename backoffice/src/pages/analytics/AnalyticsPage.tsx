import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { analyticsApi, HEALTH_LABELS, type Analytics, type SchoolHealth } from '@/api/analytics'
import { organizationsApi } from '@/api/organizations'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { Async, BarList, Card, DataTable, EmptyState, FilterBar, Kpi, KpiGrid, matches, Modal, PageHeader, SearchInput, SelectFilter, type Column } from '@/ui'
import { formatDate, formatNumber } from '@/utils/format'
import { HEALTH_ORDER, HealthScore, variation, variationShort } from './health'
import './analytics.css'

const PERIODS = [
  { value: '7', label: 'Últimos 7 dias' },
  { value: '30', label: 'Últimos 30 dias' },
  { value: '90', label: 'Últimos 90 dias' },
]

const WEIGHT_LABELS: { key: keyof Analytics['weights']; label: string }[] = [
  { key: 'professores', label: 'Professores ativos' },
  { key: 'frequencia', label: 'Frequência de utilização' },
  { key: 'diversidade', label: 'Diversidade de funcionalidades' },
  { key: 'evolucao', label: 'Evolução da utilização' },
]

/** Analytics e utilização (RF-008): adoção e Health Score por escola. */
export function AnalyticsPage() {
  const canOrgs = useCan('organizacoes.ler')
  const [days, setDays] = useState('30')
  const [org, setOrg] = useState('')
  const state = useAsync(() => analyticsApi.get({ days: Number(days), organization_id: org || undefined }), [days, org])
  const orgs = useAsync(() => (canOrgs ? organizationsApi.list().then((r) => r.items) : Promise.resolve([])), [canOrgs])

  return (
    <>
      <PageHeader
        title="Analytics"
        subtitle="Adoção do DIDAX pelas escolas. O Health Score mede a saúde operacional (uso da plataforma), não o desempenho de aprendizagem dos alunos."
      />
      <FilterBar>
        <SelectFilter label="Período" value={days} onChange={setDays} options={PERIODS} allLabel={null} />
        {canOrgs && (
          <SelectFilter label="Organização" value={org} onChange={setOrg} allLabel="Todas" options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))} />
        )}
      </FilterBar>
      <Async state={state}>{(a) => <AnalyticsBody data={a} />}</Async>
    </>
  )
}

function AnalyticsBody({ data: a }: { data: Analytics }) {
  const teachersVar = variation(a.teachers_active, a.teachers_active_prev)
  const opsVar = variation(a.ai_operations, a.ai_operations_prev)
  const distribution = HEALTH_ORDER.map((c) => ({ label: HEALTH_LABELS[c], value: a.distribution?.[c] ?? 0 }))
  const ranking = (a.feature_ranking ?? []).map((l) => ({ label: l.label || l.key, value: l.operations, extra: l.errors ? `${formatNumber(l.errors)} com erro` : undefined }))
  return (
    <div className="stack">
      <p className="muted small">
        Período de {formatDate(a.from)} a {formatDate(a.to)}, comparado com o mesmo número de dias imediatamente anterior.
      </p>
      <KpiGrid>
        <Kpi label="Professores cadastrados" value={formatNumber(a.teachers_registered)} />
        <Kpi label="Professores ativos" value={formatNumber(a.teachers_active)} hint={`${formatNumber(a.teachers_active_prev)} antes · ${teachersVar.text}`} tone={teachersVar.tone} />
        <Kpi label="Alunos cadastrados" value={formatNumber(a.students_registered)} />
        <Kpi label="Operações de IA" value={formatNumber(a.ai_operations)} hint={`${formatNumber(a.ai_operations_prev)} antes · ${opsVar.text}`} tone={opsVar.tone} />
        <Kpi label="Avaliações criadas" value={formatNumber(a.assessments)} />
        <Kpi label="Questões geradas" value={formatNumber(a.questions)} />
        <Kpi label="Planos de aula criados" value={formatNumber(a.lesson_plans)} />
        <Kpi label="Redações corrigidas" value={formatNumber(a.essays_corrected)} />
        <Kpi label="Atividades adaptadas" value={formatNumber(a.adapted)} />
        <Kpi label="Correções" value={formatNumber(a.corrections)} />
      </KpiGrid>
      <p className="notice">
        Avaliações, questões, planos, redações, atividades e correções contam as operações de IA concluídas com sucesso em cada funcionalidade no período, não os documentos salvos pelas escolas.
      </p>
      <div className="grid-2">
        <Card title="Escolas por classe de saúde" subtitle="Escolas em implantação ou sem dados ficam sem nota; ausência de uso não vira nota zero.">
          <BarList title="Distribuição do Health Score" items={distribution} format={formatNumber} />
        </Card>
        <Card title="Funcionalidades mais usadas" subtitle="Operações de IA no período.">
          {ranking.length ? <BarList title="Ranking de funcionalidades" items={ranking} format={formatNumber} /> : <EmptyState title="Nenhuma operação no período" />}
        </Card>
      </div>
      <Card title="Pesos do Health Score em vigor" actions={<Link to="/configuracoes">Alterar em Configurações</Link>}>
        <dl className="dl">
          {WEIGHT_LABELS.map((w) => (
            <WeightRow key={w.key} label={w.label} value={a.weights?.[w.key] ?? 0} />
          ))}
        </dl>
        <p className="muted small analytics__weights-note">Dimensão sem base na escola (por exemplo, sem professor) sai do cálculo e o peso dela é redistribuído entre as demais.</p>
      </Card>
      <SchoolsHealth schools={a.schools ?? []} />
    </div>
  )
}

function WeightRow({ label, value }: { label: string; value: number }) {
  return (
    <>
      <dt>{label}</dt>
      <dd>{value}%</dd>
    </>
  )
}

function SchoolsHealth({ schools }: { schools: SchoolHealth[] }) {
  const [q, setQ] = useState('')
  const [cls, setCls] = useState('')
  const [open, setOpen] = useState<SchoolHealth | null>(null)
  const rows = useMemo(() => schools.filter((s) => (!cls || s.class === cls) && matches(q, s.school_name, s.organization_name)), [schools, q, cls])

  const columns: Column<SchoolHealth>[] = [
    {
      key: 'school', header: 'Escola', primary: true, sort: (s) => s.school_name.toLowerCase(), csv: (s) => s.school_name,
      render: (s) => (
        <>
          <span className="cell-title">{s.school_name}</span>
          <span className="cell-sub">{s.organization_name || '—'}</span>
        </>
      ),
    },
    { key: 'org', header: 'Organização', hideOnMobile: true, sort: (s) => s.organization_name.toLowerCase(), csv: (s) => s.organization_name, render: (s) => s.organization_name || '—' },
    {
      key: 'score', header: 'Health Score', sort: (s) => s.score,
      csv: (s) => (s.score < 0 ? HEALTH_LABELS[s.class] ?? s.class : `${s.score} (${HEALTH_LABELS[s.class] ?? s.class})`),
      render: (s) => <HealthScore score={s.score} value={s.class} />,
    },
    {
      key: 'teachers', header: 'Professores ativos', align: 'right', sort: (s) => s.teachers_active, csv: (s) => `${s.teachers_active}/${s.teachers_total}`,
      render: (s) => `${formatNumber(s.teachers_active)} de ${formatNumber(s.teachers_total)}`,
    },
    { key: 'days', header: 'Dias com uso', align: 'right', sort: (s) => s.days_active, csv: (s) => s.days_active, render: (s) => formatNumber(s.days_active) },
    {
      key: 'ops', header: 'Operações', align: 'right', sort: (s) => s.operations, csv: (s) => `${s.operations} (${variationShort(s.operations, s.operations_prev)})`,
      render: (s) => (
        <>
          <span className="cell-title">{formatNumber(s.operations)}</span>
          <span className="cell-sub">{variationShort(s.operations, s.operations_prev)}</span>
        </>
      ),
    },
    { key: 'last', header: 'Última atividade', hideOnMobile: true, sort: (s) => s.last_activity_day || '0', csv: (s) => s.last_activity_day, render: (s) => (s.last_activity_day ? formatDate(s.last_activity_day) : 'Nunca usou') },
  ]
  return (
    <Card title="Health Score por escola" subtitle="Abra uma escola para ver os fatores que formaram a nota.">
      <DataTable
        columns={columns}
        rows={rows}
        rowKey={(s) => s.school_id}
        onRowClick={setOpen}
        exportName="health-score-escolas"
        emptyTitle={q || cls ? 'Nenhuma escola com esses filtros' : 'Nenhuma escola no período'}
        toolbar={
          <>
            <SearchInput value={q} onChange={setQ} placeholder="Escola ou organização" />
            <SelectFilter label="Classe" value={cls} onChange={setCls} allLabel="Todas" options={HEALTH_ORDER.map((c) => ({ value: c, label: HEALTH_LABELS[c] }))} />
          </>
        }
      />
      {open && <HealthPanel school={open} onClose={() => setOpen(null)} />}
    </Card>
  )
}

function HealthPanel({ school: s, onClose }: { school: SchoolHealth; onClose: () => void }) {
  return (
    <Modal side title={s.school_name} onClose={onClose}>
      <div className="stack">
        <div className="row">
          <HealthScore score={s.score} value={s.class} />
        </div>
        {s.score < 0 && (
          <p className="notice">
            {s.class === 'implantacao'
              ? `Escola cadastrada há ${formatNumber(s.created_days_ago)} dias: fica sem nota até terminar o período de implantação.`
              : 'Sem dados suficientes para calcular a nota. Isso não significa nota zero.'}
          </p>
        )}
        <dl className="dl">
          <dt>Organização</dt>
          <dd>{s.organization_name || '—'}</dd>
          <dt>Professores ativos</dt>
          <dd>
            {formatNumber(s.teachers_active)} de {formatNumber(s.teachers_total)}
          </dd>
          <dt>Alunos</dt>
          <dd>{formatNumber(s.students)}</dd>
          <dt>Dias com uso</dt>
          <dd>{formatNumber(s.days_active)}</dd>
          <dt>Operações de IA</dt>
          <dd>
            {formatNumber(s.operations)} ({formatNumber(s.operations_prev)} no período anterior · {variationShort(s.operations, s.operations_prev)})
          </dd>
          <dt>Funcionalidades usadas</dt>
          <dd>{formatNumber(s.features)}</dd>
          <dt>Última atividade</dt>
          <dd>{s.last_activity_day ? formatDate(s.last_activity_day) : 'Nunca usou'}</dd>
        </dl>
        <section className="stack stack--sm">
          <h3 className="form-section">Fatores da nota</h3>
          {s.factors?.length ? (
            <ul className="health-factors">
              {s.factors.map((f) => (
                <li key={f.key} className="health-factors__item">
                  <div className="row row--between">
                    <span className="strong">{f.label}</span>
                    <span className="muted small">{f.weight > 0 ? `peso efetivo ${f.weight}%` : 'fora do cálculo'}</span>
                  </div>
                  <div className="row row--between">
                    <span>{f.score < 0 ? 'Sem base' : `Nota ${f.score}`}</span>
                  </div>
                  {f.detail && <span className="muted small">{f.detail}</span>}
                </li>
              ))}
            </ul>
          ) : (
            <EmptyState title="Sem fatores calculados" />
          )}
        </section>
        <section className="stack stack--sm">
          <h3 className="form-section">Funcionalidades mais usadas</h3>
          {s.top_features?.length ? (
            <ol className="health-top">
              {s.top_features.map((f) => (
                <li key={f}>{f}</li>
              ))}
            </ol>
          ) : (
            <span className="muted">Nenhuma no período.</span>
          )}
        </section>
        <p className="muted small">Saúde operacional da escola no DIDAX; não mede desempenho de aprendizagem.</p>
      </div>
    </Modal>
  )
}
