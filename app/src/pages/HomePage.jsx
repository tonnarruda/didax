import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { request } from '../api/client.js'
import ClassAnalysis from '../components/ClassAnalysis.jsx'
import GreetingPanel from '../components/GreetingPanel.jsx'
import IndicatorsDashboard from '../components/IndicatorsDashboard.jsx'
import RecentContent from '../components/RecentContent.jsx'
import TucoTip from '../components/TucoTip.jsx'
import UpcomingEvents from '../components/UpcomingEvents.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { homeLayout } from '../lib/desk.js'
import { shortDate } from '../lib/contentPath.js'
import './HomeCoordinatorPage.css'
import './HomeStudentPage.css'

function recentItems(plans, assessments, materials) {
  const items = [
    ...(plans ?? []).map((item) => ({ type: 'plan', id: item.id, title: item.title, updated_at: item.updated_at })),
    ...(assessments ?? []).map((item) => ({ type: 'assessment', id: item.id, title: item.title, updated_at: item.updated_at })),
    ...(materials ?? []).map((item) => ({ type: 'material', id: item.id, title: item.title, updated_at: item.updated_at })),
  ]
  items.sort((a, b) => String(b.updated_at ?? '').localeCompare(String(a.updated_at ?? '')))
  return items.slice(0, 3)
}

export default function HomePage({ name, role, support, modules = [] }) {
  const navigate = useNavigate()
  const [home, setHome] = useState(null)
  const [plans, setPlans] = useState([])
  const [assessments, setAssessments] = useState([])
  const [materials, setMaterials] = useState([])
  const [events, setEvents] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const layout = homeLayout(role, support)

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      try {
        const data = await request('/v1/home')
        if (!cancelled) {
          setHome(data)
          setError('')
        }
        const jobs = []
        if (layout !== 'student' && layout !== 'director') {
          jobs.push(request('/v1/lesson-plans').then((res) => { if (!cancelled) setPlans(res.items ?? []) }).catch(() => {}))
          jobs.push(request('/v1/assessments').then((res) => { if (!cancelled) setAssessments(res.items ?? []) }).catch(() => {}))
        }
        if (layout === 'teacher' || layout === 'student' || layout === 'coordinator') {
          jobs.push(request('/v1/materials').then((res) => { if (!cancelled) setMaterials(res.items ?? []) }).catch(() => {}))
        }
        if (layout === 'student') {
          jobs.push(request('/v1/assessments').then((res) => { if (!cancelled) setAssessments(res.items ?? []) }).catch(() => {}))
        }
        if (layout === 'teacher' || layout === 'student') {
          const from = new Date()
          const to = new Date(from.getTime() + 7 * 24 * 60 * 60 * 1000)
          jobs.push(request(`/v1/calendar/events?from=${encodeURIComponent(from.toISOString())}&to=${encodeURIComponent(to.toISOString())}`).then((res) => { if (!cancelled) setEvents(res.items ?? []) }).catch(() => {}))
        }
        await Promise.all(jobs)
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => {
      cancelled = true
    }
  }, [layout])

  const onQuickAction = (id) => {
    if (id === 'criar-plano') navigate('/planos/novo')
    else if (id === 'gerar-avaliacao') navigate('/avaliacoes/novo?gerar=1')
    else if (id === 'criar-slides') navigate('/materiais')
    else navigate('/biblioteca')
  }

  const onTipCta = () => {
    const path = home?.tip?.path
    if (path?.startsWith('/')) navigate(path)
    else navigate('/planos/novo')
  }

  if (loading) {
    return (
      <div className="home">
        <section className="card" style={{ padding: 24 }}>
          <PanelLoading rows={6} label="Carregando início" />
        </section>
      </div>
    )
  }

  if (error) {
    return (
      <div className="home">
        <section className="card" style={{ padding: 24 }}>
          <PanelError error={{ userMessage: error }} onRetry={() => window.location.reload()} />
        </section>
      </div>
    )
  }

  if (layout === 'director') {
    return (
      <div className="home home--coordinator">
        <GreetingPanel name={name} actions={[]} subtitle="A escola em números: evolução no ano, séries, disciplinas e turmas que precisam de atenção." />
        <IndicatorsDashboard title="Visão da escola" />
      </div>
    )
  }

  if (layout === 'coordinator') {
    const pending = home?.pending_approvals ?? []
    return (
      <div className="home home--coordinator">
        <GreetingPanel name={name} actions={[]} subtitle="Veja como está a sua escola hoje: fila de aprovação, planos recentes e indicadores." />
        <section className="coord-stats" aria-label="Conteúdo da escola">
          <Link className="coord-stat card" to="/planos"><span className="coord-stat__value">{plans.length}</span><span className="coord-stat__label">Planos</span></Link>
          <Link className="coord-stat card" to="/avaliacoes"><span className="coord-stat__value">{assessments.length}</span><span className="coord-stat__label">Avaliações</span></Link>
          {modules.includes('gestao') ? (
            <Link className="coord-stat card" to="/materiais"><span className="coord-stat__value">{materials.length}</span><span className="coord-stat__label">Materiais</span></Link>
          ) : null}
        </section>
        <IndicatorsDashboard variant="coordinator" title="Desempenho da escola" />
        <section className="card coord-panel" aria-label="Fila de aprovação">
          <header className="panel-head">
            <h2 className="panel-head__title">Fila de aprovação</h2>
            <Link className="panel-head__link" to="/planos">Ver planos</Link>
          </header>
          {pending.length === 0 ? (
            <p className="coord-panel__empty">Nenhum rascunho aguardando revisão.</p>
          ) : (
            <ul className="coord-queue">
              {pending.map((item) => (
                <li key={item.id} className="coord-queue__item">
                  <Link to={item.path || `/planos/${item.id}`}>
                    <strong>{item.title || 'Sem título'}</strong>
                    <span>{item.when || ''}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
        <div className="home__row home__row--mid">
          <RecentContent title="Planos recentes" items={plans.slice(0, 3).map((item) => ({ type: 'plan', ...item }))} emptyMessage="Nenhum plano na escola ainda." readOnly />
          <RecentContent title="Avaliações recentes" items={assessments.slice(0, 3).map((item) => ({ type: 'assessment', ...item }))} emptyMessage="Nenhuma avaliação na escola ainda." readOnly />
        </div>
      </div>
    )
  }

  if (layout === 'student') {
    const classes = home?.classes ?? []
    const today = home?.today ?? []
    return (
      <div className="home home--student">
        <GreetingPanel name={name} actions={[]} subtitle="Pronto para aprender hoje? Veja o que você tem para hoje, avaliações e notas." />
        <section className="stu-stats" aria-label="Indicadores">
          <Link className="stu-stat card" to="/turmas"><span className="stu-stat__value">{classes.length}</span><span className="stu-stat__label">Turmas</span></Link>
          <Link className="stu-stat card" to="/avaliacoes"><span className="stu-stat__value">{assessments.length}</span><span className="stu-stat__label">Avaliações</span></Link>
          <Link className="stu-stat card" to="/correcoes"><span className="stu-stat__value">0</span><span className="stu-stat__label">Notas</span></Link>
        </section>
        <section className="card stu-panel">
          <header className="panel-head"><h2 className="panel-head__title">O que tenho para hoje</h2></header>
          {today.length === 0 ? <p className="stu-panel__empty">Nada para hoje nas suas turmas.</p> : (
            <ul className="stu-list">
              {today.map((item) => (
                <li key={item.id}><span><strong>{item.title}</strong><span>{item.when}</span></span></li>
              ))}
            </ul>
          )}
        </section>
        {modules.includes('gestao') ? (
          <section className="card stu-panel">
            <header className="panel-head"><h2 className="panel-head__title">Materiais</h2></header>
            {materials.length === 0 ? <p className="stu-panel__empty">Nenhum material publicado nas suas turmas.</p> : (
              <ul className="stu-list">
                {materials.map((item) => (
                  <li key={item.id}>
                    <Link to={`/materiais/${item.id}`}>
                      <strong>{item.title || 'Material'}</strong>
                      <span>Material · {[item.subject, item.grade].filter(Boolean).join(' · ')}{item.updated_at ? ` · ${shortDate(item.updated_at)}` : ''}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </section>
        ) : null}
        <div className="home__row home__row--mid">
          <section className="card stu-panel">
            <header className="panel-head">
              <h2 className="panel-head__title">Avaliações recentes</h2>
              <Link className="panel-head__link" to="/avaliacoes">Ver todas</Link>
            </header>
            {assessments.length === 0 ? <p className="stu-panel__empty">Nenhuma avaliação publicada nas suas turmas.</p> : (
              <ul className="stu-list">
                {assessments.slice(0, 5).map((item) => (
                  <li key={item.id}>
                    <Link to={`/avaliacoes/${item.id}`}>
                      <strong>{item.title || 'Sem título'}</strong>
                      <span>{[item.subject, item.grade].filter(Boolean).join(' · ')}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </section>
          <section className="card stu-panel">
            <header className="panel-head">
              <h2 className="panel-head__title">Notas recentes</h2>
              <Link className="panel-head__link" to="/correcoes">Ver todas</Link>
            </header>
            <p className="stu-panel__empty">Nenhuma nota disponível ainda.</p>
          </section>
        </div>
        <section className="card stu-panel">
          <header className="panel-head">
            <h2 className="panel-head__title">Próximos eventos</h2>
            <Link className="panel-head__link" to="/calendario">Calendário</Link>
          </header>
          {events.length === 0 ? <p className="stu-panel__empty">Nenhum evento nos próximos 7 dias.</p> : (
            <ul className="stu-list">
              {events.slice(0, 5).map((item) => (
                <li key={item.id}>
                  <Link to="/calendario">
                    <strong>{item.title}</strong>
                    <span>{item.starts_at ? shortDate(item.starts_at) : ''}</span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    )
  }

  return (
    <div className="home">
      <div className="home__row home__row--top">
        <GreetingPanel name={name} onAction={onQuickAction} modules={modules} />
        <UpcomingEvents events={events} />
      </div>
      <div className="home__row home__row--mid">
        <RecentContent items={recentItems(plans, assessments, materials)} />
        <ClassAnalysis classes={home?.classes ?? []} />
      </div>
      {home?.tip ? <TucoTip tip={home.tip} onCta={onTipCta} /> : <TucoTip onCta={onTipCta} />}
    </div>
  )
}
