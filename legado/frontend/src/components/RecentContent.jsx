import { useNavigate } from 'react-router-dom'

import { PanelEmpty } from './PanelState.jsx'
import { ContentTypeIcon } from './ContentTypeIcon.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import { useRole } from '../hooks/useRole.jsx'
import { contentHref, typeLabel } from '../lib/contentPath.js'
import { shortDate } from '../lib/format.js'
import './RecentContent.css'

/** Conteúdo recente — Home do professor e do coordenador. */
export default function RecentContent({
  items = [],
  title = 'Recentes',
  emptyMessage = 'Ainda não existem materiais.',
}) {
  const navigate = useNavigate()
  const { readOnly, href } = useRole()

  return (
    <section className="card recents">
      <header className="panel-head">
        <h2 className="panel-head__title">{title}</h2>
        <button type="button" className="panel-head__link" onClick={() => navigate(href('/biblioteca'))}>
          Ver todos
        </button>
      </header>

      {items.length === 0 ? (
        <PanelEmpty
          message={emptyMessage}
          actionLabel={readOnly ? undefined : 'Criar primeiro plano'}
          onAction={readOnly ? undefined : () => navigate(href('/planos/novo'))}
        />
      ) : (
        <ul className="recents__list">
          {items.map((item) => (
            <li key={`${item.type}-${item.id}`}>
              <button
                type="button"
                className="recent"
                onClick={() => navigate(href(contentHref(item)))}
              >
                <ContentTypeIcon type={item.type} />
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
