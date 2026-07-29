import { useNavigate } from 'react-router-dom'

import { listPlans } from '../api/lessonPlans.js'
import { useAsync } from '../hooks/useAsync.js'
import { PanelEmpty, PanelError, PanelLoading } from './PanelState.jsx'
import { PlanIcon } from './PlanIcon.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import { shortDate } from '../lib/format.js'
import './RecentContent.css'

/**
 * 6.6 Conteúdo recente — dados reais do backend.
 *
 * Hoje traz só planos de aula: é o único módulo com API. Quando Avaliações e
 * Materiais existirem, esta lista passa a agregar os três.
 */
export default function RecentContent() {
  const navigate = useNavigate()
  const { data, error, loading, reload } = useAsync((signal) =>
    listPlans({ limit: 5 }, signal)
  )

  const items = data?.items ?? []

  return (
    <section className="card recents">
      <header className="panel-head">
        <h2 className="panel-head__title">Recentes</h2>
        <button type="button" className="panel-head__link" onClick={() => navigate('/planos')}>
          Ver todos
        </button>
      </header>

      {loading && <PanelLoading rows={3} label="Carregando conteúdo recente" />}

      {!loading && error && <PanelError error={error} onRetry={reload} />}

      {!loading && !error && items.length === 0 && (
        <PanelEmpty
          message="Ainda não existem materiais."
          actionLabel="Criar primeiro plano"
          onAction={() => navigate('/planos/novo')}
        />
      )}

      {!loading && !error && items.length > 0 && (
        <ul className="recents__list">
          {items.map((plan) => (
            <li key={plan.id}>
              <button
                type="button"
                className="recent"
                onClick={() => navigate(`/planos/${plan.id}`)}
              >
                <PlanIcon subject={plan.info.subject} size="sm" />
                <span className="recent__body">
                  <span className="recent__title">{plan.info.title}</span>
                  <span className="recent__meta">
                    {[plan.info.subject, plan.info.grade]
                      .filter(Boolean)
                      .map((part, i) => (
                        <span key={part}>
                          {i > 0 && <span className="dot">•</span>} {part}
                        </span>
                      ))}
                    <span className="dot">•</span> {shortDate(plan.updated_at)}
                  </span>
                </span>
                <IconChevronRight className="recent__chevron" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
