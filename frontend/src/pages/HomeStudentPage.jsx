import { Link } from 'react-router-dom'

import { getStudentHome } from '../api/student.js'
import GreetingPanel from '../components/GreetingPanel.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { scoreLabel, shortDate } from '../lib/format.js'
import MyActivities from '../components/radar/MyActivities.jsx'
import LetramentoShortcut from '../components/LetramentoShortcut.jsx'
import { Module, hasModule } from '../lib/modules.js'
import './HomePage.css'
import './HomeStudentPage.css'

/** Página inicial da área do aluno — turmas, avaliações e notas. */
export default function HomeStudentPage() {
  const { href } = useRole()
  const { user } = useAuth()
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
  const materials = data.materials ?? []
  // Sem Materiais, o painel de materiais some (SPEC-022).
  const engagement = hasModule(user, Module.materiais)
  // Plano avulso (DIDAX-COM-004): sem avaliações ou correção, os blocos delas somem.
  const assessmentsOn = hasModule(user, Module.avaliacoes)
  const gradesOn = hasModule(user, Module.correcao)
  const today = data.today ?? {}
  const todayPlans = today.plans ?? []
  const todayHomework = today.homework ?? []
  const todayAssessments = today.assessments ?? []
  const todayEvents = today.events ?? []

  return (
    <div className="home home--student">
      <GreetingPanel actions={[]} subtitle="Pronto para aprender hoje? Veja o que você tem para hoje, avaliações e notas." />
      <MyActivities />
      <LetramentoShortcut />

      <section className="stu-stats" aria-label="Indicadores">
        <Stat label="Turmas" value={stats.classes ?? 0} to={href('/turmas')} />
        {assessmentsOn && <Stat label="Avaliações" value={stats.assessments ?? 0} to={href('/avaliacoes')} />}
        {gradesOn && <Stat label="Notas" value={stats.grades ?? 0} to={href('/correcoes')} />}
      </section>

      <section className="card stu-panel">
        <header className="panel-head">
          <h2 className="panel-head__title">O que tenho para hoje</h2>
        </header>
        {todayPlans.length === 0 && todayHomework.length === 0 && todayAssessments.length === 0 && todayEvents.length === 0 ? (
          <p className="stu-panel__empty">Nada para hoje nas suas turmas.</p>
        ) : (
          <ul className="stu-list">
            {todayPlans.map((item) => (
              <li key={`plan-${item.id}`}>
                <span>
                  <strong>{item.title || 'Aula'}</strong>
                  <span>Plano · {[item.subject, item.grade].filter(Boolean).join(' · ')}</span>
                </span>
              </li>
            ))}
            {todayHomework.map((item) => (
              <li key={`hw-${item.plan_id}`}>
                <span>
                  <strong>Tarefa de casa · {item.title || 'Aula'}</strong>
                  <span>{item.homework}</span>
                </span>
              </li>
            ))}
            {todayAssessments.map((item) => (
              <li key={`asm-${item.id}`}>
                <Link to={href(`/avaliacoes/${item.id}`)}>
                  <strong>{item.title || 'Avaliação'}</strong>
                  <span>Prova · {[item.subject, item.grade].filter(Boolean).join(' · ')}</span>
                </Link>
              </li>
            ))}
            {todayEvents.map((item) => (
              <li key={`evt-${item.id}`}>
                <span>
                  <strong>{item.title || 'Evento'}</strong>
                  <span className="stu-list__meta">{item.starts_at ? shortDate(item.starts_at) : ''}</span>
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>

      {engagement && (
      <section className="card stu-panel">
        <header className="panel-head">
          <h2 className="panel-head__title">Materiais</h2>
        </header>
        {materials.length === 0 ? (
          <p className="stu-panel__empty">Nenhum material publicado nas suas turmas.</p>
        ) : (
          <ul className="stu-list">
            {materials.map((item) => (
              <li key={`mat-${item.id}`}>
                <Link to={href(`/materiais/${item.id}`)}>
                  <strong>{item.title || 'Material'}</strong>
                  <span>
                    Material · {[item.subject, item.grade].filter(Boolean).join(' · ')}
                    {item.updated_at ? ` · ${shortDate(item.updated_at)}` : ''}
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </section>
      )}

      {(assessmentsOn || gradesOn) && (
        <div className="home__row home__row--mid">
          {assessmentsOn && (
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
          )}
          {gradesOn && (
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
                      <strong>Nota {scoreLabel(item.score)}</strong>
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
          )}
        </div>
      )}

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
