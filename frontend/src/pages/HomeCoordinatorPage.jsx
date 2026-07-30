import { Link } from 'react-router-dom'

import { getCoordinatorHome } from '../api/coordinator.js'
import ClassAnalytics from '../components/ClassAnalytics.jsx'
import RecentContent from '../components/RecentContent.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './HomePage.css'
import './HomeCoordinatorPage.css'

/** Página inicial da área do coordenador — visão agregada da escola. */
export default function HomeCoordinatorPage() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => getCoordinatorHome(signal))

  if (loading) {
    return (
      <div className="home home--coordinator">
        <section className="card" style={{ padding: 24 }}>
          <PanelLoading rows={6} label="Carregando visão da escola" />
        </section>
      </div>
    )
  }

  if (error || !data) {
    return (
      <div className="home home--coordinator">
        <section className="card" style={{ padding: 24 }}>
          <PanelError error={error} onRetry={reload} />
        </section>
      </div>
    )
  }

  const stats = data.stats ?? {}
  const recentPlans = (data.recent_plans ?? []).map((item) => ({
    type: 'plan',
    id: item.id,
    title: item.title,
    subject: item.subject,
    grade: item.grade,
    updated_at: item.updated_at,
  }))
  const recentAssessments = (data.recent_assessments ?? []).map((item) => ({
    type: 'assessment',
    id: item.id,
    title: item.title,
    subject: item.subject,
    grade: item.grade,
    updated_at: item.updated_at,
  }))

  return (
    <div className="home home--coordinator">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Visão da escola</h1>
          <p className="page-head__subtitle">Acompanhe planos, avaliações e indicadores do tenant.</p>
        </div>
      </header>

      <section className="coord-stats" aria-label="Indicadores">
        <Stat label="Planos" value={stats.plans ?? 0} to={href('/planos')} />
        <Stat label="Avaliações" value={stats.assessments ?? 0} to={href('/avaliacoes')} />
        <Stat label="Turmas" value={stats.classes ?? 0} to={href('/turmas')} />
        <Stat label="Materiais" value={stats.materials ?? 0} to={href('/materiais')} />
        <Stat label="Professores ativos" value={stats.professors_active ?? 0} />
      </section>

      <div className="home__row home__row--mid">
        <RecentContent
          title="Planos recentes"
          items={recentPlans}
          emptyMessage="Nenhum plano na escola ainda."
        />
        <RecentContent
          title="Avaliações recentes"
          items={recentAssessments}
          emptyMessage="Nenhuma avaliação na escola ainda."
        />
      </div>

      <ClassAnalytics analytics={data.analytics} title="Análise da escola" />
    </div>
  )
}

function Stat({ label, value, to }) {
  const body = (
    <>
      <span className="coord-stat__value">{value}</span>
      <span className="coord-stat__label">{label}</span>
    </>
  )
  if (to) return <Link className="coord-stat card" to={to}>{body}</Link>
  return <div className="coord-stat card">{body}</div>
}
