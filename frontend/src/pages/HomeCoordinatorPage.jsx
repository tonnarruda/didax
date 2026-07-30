import { Link } from 'react-router-dom'

import { getCoordinatorHome } from '../api/coordinator.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import './HomePage.css'
import './HomeCoordinatorPage.css'

/** Página inicial da área do coordenador — visão agregada da escola. */
export default function HomeCoordinatorPage() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => getCoordinatorHome(signal))

  if (loading) return <PanelLoading rows={6} />
  if (error || !data) return <PanelError error={error} onRetry={reload} />

  const stats = data.stats ?? {}
  const analytics = data.analytics ?? {}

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

      <div className="coord-grid">
        <section className="card">
          <h2 className="module-section-title">Planos recentes</h2>
          {(data.recent_plans ?? []).length === 0 && (
            <p className="module-list__meta">Nenhum plano na escola ainda.</p>
          )}
          <ul className="coord-list">
            {(data.recent_plans ?? []).map((item) => (
              <li key={item.id}>
                <Link to={href(`/planos/${item.id}`)}>
                  <strong>{item.title}</strong>
                  <span>{[item.subject, item.grade].filter(Boolean).join(' • ')}</span>
                </Link>
              </li>
            ))}
          </ul>
        </section>

        <section className="card">
          <h2 className="module-section-title">Avaliações recentes</h2>
          {(data.recent_assessments ?? []).length === 0 && (
            <p className="module-list__meta">Nenhuma avaliação na escola ainda.</p>
          )}
          <ul className="coord-list">
            {(data.recent_assessments ?? []).map((item) => (
              <li key={item.id}>
                <Link to={href(`/avaliacoes/${item.id}`)}>
                  <strong>{item.title}</strong>
                  <span>{[item.subject, item.grade].filter(Boolean).join(' • ')}</span>
                </Link>
              </li>
            ))}
          </ul>
        </section>

        <section className="card">
          <h2 className="module-section-title">Analytics da escola</h2>
          <dl className="coord-analytics">
            <div>
              <dt>Média geral</dt>
              <dd>{Number(analytics.avg_score ?? 0).toFixed(1)}</dd>
            </div>
            <div>
              <dt>Alunos em risco</dt>
              <dd>{(analytics.at_risk_students ?? []).length}</dd>
            </div>
            <div>
              <dt>Tópicos difíceis</dt>
              <dd>{(analytics.hard_topics ?? []).length || '—'}</dd>
            </div>
          </dl>
          <Link className="btn btn--ghost" to={href('/relatorios')}>Ver relatórios</Link>
        </section>
      </div>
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
