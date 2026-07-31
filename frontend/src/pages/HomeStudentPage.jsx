import { Link } from 'react-router-dom'

import { getStudentHome } from '../api/student.js'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { shortDate } from '../lib/format.js'
import './HomePage.css'
import './HomeStudentPage.css'

/** Página inicial da área do aluno — turmas, avaliações e notas. */
export default function HomeStudentPage() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => getStudentHome(signal))

  if (loading) {
    return (
      <div className="home home--student">
        <section className="card" style={{ padding: 24 }}>
          <PanelLoading rows={6} label="Carregando sua área" />
        </section>
      </div>
    )
  }

  if (error || !data) {
    return (
      <div className="home home--student">
        <section className="card" style={{ padding: 24 }}>
          <PanelError error={error} onRetry={reload} />
        </section>
      </div>
    )
  }

  const stats = data.stats ?? {}
  const assessments = data.recent_assessments ?? []
  const grades = data.recent_grades ?? []
  const events = data.upcoming_events ?? []

  return (
    <div className="home home--student">
      <header className="page-head">
        <div>
          <h1 className="page-head__title">Minha área</h1>
          <p className="page-head__subtitle">Acompanhe turmas, avaliações e suas notas.</p>
        </div>
      </header>

      <section className="stu-stats" aria-label="Indicadores">
        <Stat label="Turmas" value={stats.classes ?? 0} to={href('/turmas')} />
        <Stat label="Avaliações" value={stats.assessments ?? 0} to={href('/avaliacoes')} />
        <Stat label="Notas" value={stats.grades ?? 0} to={href('/correcoes')} />
      </section>

      <div className="home__row home__row--mid">
        <section className="card stu-panel">
          <header className="panel-head">
            <h2 className="panel-head__title">Avaliações recentes</h2>
            <Link className="panel-head__link" to={href('/avaliacoes')}>Ver todas</Link>
          </header>
          {assessments.length === 0 ? (
            <p className="stu-panel__empty">Nenhuma avaliação publicada nas suas turmas.</p>
          ) : (
            <ul className="stu-list">
              {assessments.map((item) => (
                <li key={item.id}>
                  <Link to={href(`/avaliacoes/${item.id}`)}>
                    <strong>{item.title || 'Sem título'}</strong>
                    <span>
                      {[item.subject, item.grade].filter(Boolean).join(' · ')}
                      {item.updated_at ? ` · ${shortDate(item.updated_at)}` : ''}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="card stu-panel">
          <header className="panel-head">
            <h2 className="panel-head__title">Notas recentes</h2>
            <Link className="panel-head__link" to={href('/correcoes')}>Ver todas</Link>
          </header>
          {grades.length === 0 ? (
            <p className="stu-panel__empty">Nenhuma nota disponível ainda.</p>
          ) : (
            <ul className="stu-list">
              {grades.map((item) => (
                <li key={item.id}>
                  <Link to={href('/correcoes')}>
                    <strong>Nota {Number(item.score).toFixed(1)}</strong>
                    <span>
                      {item.assessment_title || item.assessment_id}
                      {item.updated_at ? ` · ${shortDate(item.updated_at)}` : ''}
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>

      <section className="card stu-panel">
        <header className="panel-head">
          <h2 className="panel-head__title">Próximos eventos</h2>
          <Link className="panel-head__link" to={href('/calendario')}>Calendário</Link>
        </header>
        {events.length === 0 ? (
          <p className="stu-panel__empty">Nenhum evento nos próximos 7 dias.</p>
        ) : (
          <ul className="stu-list">
            {events.map((item) => (
              <li key={item.id}>
                <span>
                  <strong>{item.title || 'Evento'}</strong>
                  <span className="stu-list__meta">
                    {item.starts_at ? shortDate(item.starts_at) : ''}
                  </span>
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}

function Stat({ label, value, to }) {
  const body = (
    <>
      <span className="stu-stat__value">{value}</span>
      <span className="stu-stat__label">{label}</span>
    </>
  )
  if (to) return <Link className="stu-stat card" to={to}>{body}</Link>
  return <div className="stu-stat card">{body}</div>
}
