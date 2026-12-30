import { useState } from 'react'
import { Link } from 'react-router-dom'

import { getCoordinatorHome } from '../api/coordinator.js'
import { approvePlan, returnPlan } from '../api/lessonPlans.js'
import AIBudgetCard from '../components/AIBudgetCard.jsx'
import IndicatorsDashboard from '../components/IndicatorsDashboard.jsx'
import GreetingPanel from '../components/GreetingPanel.jsx'
import RecentContent from '../components/RecentContent.jsx'
import { PanelError, PanelLoading } from '../components/PanelState.jsx'
import { Banner, Field, Modal } from '../components/ui.jsx'
import LetramentoShortcut from '../components/LetramentoShortcut.jsx'
import PendingInterventions from '../components/PendingInterventions.jsx'
import { useAsync } from '../hooks/useAsync.js'
import { useModules } from '../hooks/useModules.js'
import { Module } from '../lib/modules.js'
import { useRole } from '../hooks/useRole.jsx'
import { shortDate } from '../lib/format.js'
import './HomePage.css'
import './HomeCoordinatorPage.css'

/** Página inicial da área do coordenador — visão agregada da escola. */
export default function HomeCoordinatorPage() {
  const { href } = useRole()
  // Cada bloco é de um recurso: plano avulso não mostra o que não comprou (DIDAX-COM-004).
  const { hasModule } = useModules()
  const plansOn = hasModule(Module.planejamento)
  const assessmentsOn = hasModule(Module.avaliacoes)
  const panelsOn = hasModule(Module.paineis)
  const { data, error, loading, reload } = useAsync((signal) => getCoordinatorHome(signal))
  const [review, setReview] = useState(null)
  const [comment, setComment] = useState('')
  const [busy, setBusy] = useState(false)
  const [reviewError, setReviewError] = useState(null)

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
      <GreetingPanel actions={[]} subtitle={plansOn || panelsOn ? 'Veja como está a sua escola hoje: fila de aprovação, planos recentes e indicadores.' : 'Veja como está a sua escola hoje.'} />

      {/* Franquia de IA do mês secando (DIDAX-COM-003 §6); some sem franquia. */}
      <AIBudgetCard />

      <PendingInterventions />

      {(plansOn || assessmentsOn || stats.materials !== undefined) && (
        <section className="coord-stats" aria-label="Conteúdo da escola">
          {plansOn && <Stat label="Planos" value={stats.plans ?? 0} to={href('/planos')} />}
          {assessmentsOn && <Stat label="Avaliações" value={stats.assessments ?? 0} to={href('/avaliacoes')} />}
          {/* Sem Materiais a API não manda materials (SPEC-022 MD-22). */}
          {stats.materials !== undefined && <Stat label="Materiais" value={stats.materials} to={href('/materiais')} />}
        </section>
      )}

      {/* F1-10: contagens reais, por turma e disciplina, distribuição e atenção. */}
      {panelsOn && <IndicatorsDashboard variant="coordinator" title="Desempenho da escola" />}

      <LetramentoShortcut />

      {plansOn && <section className="card coord-panel" aria-label="Fila de aprovação">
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
                  <button type="button" className="btn btn--ghost" onClick={() => { setReview(item); setComment(item.review_comment || ''); setReviewError(null) }}>
                    Revisar
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </section>}

      {(plansOn || assessmentsOn) && (
        <div className="home__row home__row--mid">
          {plansOn && <RecentContent title="Planos recentes" items={recentPlans} emptyMessage="Nenhum plano na escola ainda." />}
          {assessmentsOn && <RecentContent title="Avaliações recentes" items={recentAssessments} emptyMessage="Nenhuma avaliação na escola ainda." />}
        </div>
      )}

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
                  try {
                    setReviewError(null)
                    await returnPlan(review.id, { comment: comment.trim() })
                    setReview(null)
                    await reload()
                  } catch (err) {
                    // Sem isto o modal ficava aberto sem mensagem (M7).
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
                  try {
                    setReviewError(null)
                    await approvePlan(review.id, { comment: comment.trim() })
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
          {reviewError && <Banner tone="error" onClose={() => setReviewError(null)}>{reviewError}</Banner>}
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
