import { useNavigate } from 'react-router-dom'

import { PanelEmpty } from './PanelState.jsx'
import { PlanIcon } from './PlanIcon.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import { contentHref, typeLabel } from '../lib/contentPath.js'
import { shortDate } from '../lib/format.js'
import './RecentContent.css'

/** 6.6 Conteúdo recente — itens mistos da Home API. */
export default function RecentContent({ items = [] }) {
  const navigate = useNavigate()

  return (
    <section className="card recents">
      <header className="panel-head">
        <h2 className="panel-head__title">Recentes</h2>
        <button type="button" className="panel-head__link" onClick={() => navigate('/biblioteca')}>
          Ver todos
        </button>
      </header>

      {items.length === 0 ? (
        <PanelEmpty
          message="Ainda não existem materiais."
          actionLabel="Criar primeiro plano"
          onAction={() => navigate('/planos/novo')}
        />
      ) : (
        <ul className="recents__list">
          {items.map((item) => (
            <li key={`${item.type}-${item.id}`}>
              <button
                type="button"
                className="recent"
                onClick={() => navigate(contentHref(item))}
              >
                <PlanIcon subject={item.subject} />
                <span className="recent__body">
                  <span className="recent__title">{item.title || 'Sem título'}</span>
                  <span className="recent__meta">
                    {typeLabel[item.type] || item.type}
                    {item.updated_at ? ` • ${shortDate(item.updated_at)}` : ''}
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
