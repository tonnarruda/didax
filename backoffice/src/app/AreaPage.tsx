import { NavLink, Navigate, useLocation } from 'react-router-dom'
import { EmptyState, ErrorState } from '@/ui'
import { activeSubTab, activeTab, type Area, type Tab } from './navigation'

/**
 * Página de uma área. Com abas, mostra a barra de abas e o conteúdo da
 * ativa; sem abas, uma página única. Por enquanto todo conteúdo está em
 * construção.
 */
export function AreaPage({ area }: { area: Area }) {
  const { pathname } = useLocation()
  const tabs = area.tabs ?? []
  const tab = activeTab(area, pathname)
  const sub = tab?.tabs ? activeSubTab(area, tab, pathname) : undefined
  const current: Tab | undefined = sub ?? tab
  const missing = (tabs.length > 0 && !tab) || (!!tab?.tabs && !sub)

  if (tabs.length && pathname.replace(/\/$/, '') === area.to) return <Navigate to={`${area.to}/${tabs[0].path}`} replace />

  return (
    <section className="stack" aria-labelledby="area-title">
      <div className="page-head">
        <div className="page-head__text">
          <h1 id="area-title" className="page-head__title">
            {area.label}
          </h1>
          <p className="page-head__subtitle">{current?.description ?? area.description}</p>
        </div>
      </div>
      {tabs.length > 0 && (
        <nav className="tabs section-tabs" aria-label={`Abas de ${area.label}`}>
          {tabs.map((t) => (
            <NavLink key={t.path} to={`${area.to}/${t.path}`} className={({ isActive }) => `tabs__tab ${isActive ? 'is-active' : ''}`}>
              {t.label}
            </NavLink>
          ))}
        </nav>
      )}
      {tab?.tabs && (
        <nav className="subtabs" aria-label={`Abas de ${tab.label}`}>
          {tab.tabs.map((t) => (
            <NavLink
              key={t.path}
              to={`${area.to}/${tab.path}${t.path ? '/' + t.path : ''}`}
              end
              className={({ isActive }) => `subtabs__tab ${isActive ? 'is-active' : ''}`}
            >
              {t.label}
            </NavLink>
          ))}
        </nav>
      )}
      {missing ? (
        <ErrorState title="Página não encontrada" message="Escolha uma das abas acima." />
      ) : (
        <EmptyState title="Em construção" message={current ? `A aba ${current.label} está sendo redesenhada.` : 'As telas desta área estão sendo redesenhadas.'} />
      )}
    </section>
  )
}
