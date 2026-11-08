import { useState } from 'react'
import { Link } from 'react-router-dom'

import { getCoordinatorHome } from '../api/coordinator.js'
import { approvePlan, returnPlan } from '../api/lessonPlans.js'
import ClassAnalytics from '../components/ClassAnalytics.jsx'
import RecentContent from '../components/RecentContent.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal } from '../components/ui.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { shortDate } from '../lib/format.js'
import './HomePage.css'
import './HomeCoordinatorPage.css'

/** Página inicial da área do coordenador — visão agregada da escola. */
export default function HomeCoordinatorPage() {
  const { href } = useRole()
  const { data, error, loading, reload } = useAsync((signal) => getCoordinatorHome(signal))
  const [review, setReview] = useState(null)
  const [comment, setComment] = useState('')
  const [busy, setBusy] = useState(false)
  const [reviewError, setReviewError] = useState('')
  const [done, setDone] = useState('')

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
  const pending = data.pending_approvals ?? []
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
          <p className="page-head__subtitle">Fila de aprovação, planos recentes e indicadores da escola.</p>
        </div>
      </header>

      {done && (
        <Banner tone="success" onClose={() => setDone('')} autoCloseMs={5000}>
          {done}
        </Banner>
      )}

      <section className="coord-stats" aria-label="Indicadores">
        <Stat label="Planos" value={stats.plans ?? 0} to={href('/planos')} />
        <Stat label="Avaliações" value={stats.assessments ?? 0} to={href('/avaliacoes')} />
        <Stat label="Turmas" value={stats.classes ?? 0} to={href('/turmas')} />
        <Stat label="Materiais" value={stats.materials ?? 0} to={href('/materiais')} />
        <Stat label="Professores ativos" value={stats.professors_active ?? 0} />
      </section>

      <section className="card coord-panel" aria-label="Fila de aprovação">
        <header className="panel-head">
          <h2 className="panel-head__title">Fila de aprovação</h2>
          <Link className="panel-head__link" to={href('/planos')}>Ver planos</Link>
        </header>
        {pending.length === 0 ? (
          <p className="coord-panel__empty">Nenhum rascunho aguardando revisão.</p>
        ) : (
          <ul className="coord-queue">
            {pending.map((item) => (
              <li key={item.id} className="coord-queue__item">
                <Link to={href(`/planos/${item.id}`)}>
                  <strong>{item.title || 'Sem título'}</strong>
                  <span>
                    {[item.subject, item.grade].filter(Boolean).join(' · ')}
                    {item.updated_at ? ` · ${shortDate(item.updated_at)}` : ''}
                  </span>
                  {item.review_comment ? <span>Devolutiva: {item.review_comment}</span> : null}
                  {item.review_due_at ? <span>Prazo: {shortDate(item.review_due_at)}</span> : null}
                </Link>
                <div className="coord-queue__actions">
                  <button type="button" className="btn btn--ghost" onClick={() => { setReview(item); setReviewError(''); setComment(item.review_comment || '') }}>
                    Revisar
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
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

      {review && (
        <Modal
          title={`Revisar: ${review.title || 'plano'}`}
          onClose={() => !busy && setReview(null)}
          footer={
            <>
              <button type="button" className="btn btn--ghost" disabled={busy} onClick={() => setReview(null)}>Cancelar</button>
              <button
                type="button"
                className="btn btn--ghost"
                disabled={busy || !comment.trim()}
                onClick={async () => {
                  setBusy(true)
                  setReviewError('')
                  try {
                    await returnPlan(review.id, { comment: comment.trim() })
                    setDone(`Plano “${review.title || 'sem título'}” devolvido ao professor.`)
                    setReview(null)
                    await reload()
                  } catch (err) {
                    // BACKLOG P0-5: a recusa da API aparece no modal, não some.
                    setReviewError(err.userMessage || err.message)
                  } finally {
                    setBusy(false)
                  }
                }}
              >
                Devolver
              </button>
              <button
                type="button"
                className="btn btn--primary"
                disabled={busy}
                onClick={async () => {
                  setBusy(true)
                  setReviewError('')
                  try {
                    await approvePlan(review.id, { comment: comment.trim() })
                    setDone(`Plano “${review.title || 'sem título'}” aprovado e publicado.`)
                    setReview(null)
                    await reload()
                  } catch (err) {
                    setReviewError(err.userMessage || err.message)
                  } finally {
                    setBusy(false)
                  }
                }}
              >
                Aprovar
              </button>
            </>
          }
        >
          {reviewError && (
            <p className="review-error" role="alert">
              {reviewError}
            </p>
          )}
          <Field label="Comentário pedagógico">
            <textarea className="input" rows={4} value={comment} onChange={(e) => setComment(e.target.value)} />
          </Field>
        </Modal>
      )}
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
