import { useState } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '@/auth/AuthProvider'
import { Button } from '@/components'
import { can } from '@/permissions/permissions'
import { ROLE_LABELS } from '@/types/auth'
import { activeGroup, matchItem, NAVIGATION } from '../navigation'

/**
 * Layout administrativo (§4.1). O menu lateral mostra só as áreas; as páginas
 * de cada área aparecem como abas no topo do conteúdo.
 */
export function AdminLayout() {
  const { operator, logout } = useAuth()
  const { pathname } = useLocation()
  const [open, setOpen] = useState(false)
  const groups = NAVIGATION.map((g) => ({ ...g, items: g.items.filter((i) => can(operator, i.permission)) })).filter((g) => g.items.length)
  const current = activeGroup(pathname, groups)
  const currentTab = current ? matchItem(pathname, current.items) : undefined

  return (
    <div className={`shell ${open ? 'shell--nav-open' : ''}`}>
      <aside className="sidebar" aria-label="Navegação principal">
        <div className="sidebar__brand">
          <img src="/didax-logo.png" alt="DIDAX" className="sidebar__logo" />
          <span className="sidebar__tag">Backoffice</span>
        </div>
        <nav className="sidebar__nav" onClick={() => setOpen(false)}>
          {groups.map((g) => (
            <Link
              key={g.label}
              to={g.items[0].to}
              className={`nav-item ${current === g ? 'is-active' : ''}`}
              aria-current={current === g ? 'page' : undefined}
            >
              {g.label}
            </Link>
          ))}
        </nav>
      </aside>
      <div className="shell__main">
        <header className="topbar">
          <button type="button" className="topbar__menu" aria-label="Abrir menu" onClick={() => setOpen((o) => !o)}>
            ☰
          </button>
          <div className="topbar__spacer" />
          {operator && (
            <div className="topbar__user">
              <span className="avatar" aria-hidden>
                {operator.name.slice(0, 1).toUpperCase()}
              </span>
              <div className="topbar__who">
                <strong>{operator.name}</strong>
                <span>
                  {ROLE_LABELS[operator.role] ?? operator.role} · {operator.email}
                </span>
              </div>
              <Button variant="ghost" onClick={() => void logout()}>
                Sair
              </Button>
            </div>
          )}
        </header>
        <main className="content" id="conteudo">
          {current && current.items.length > 1 && (
            <nav className="section-tabs" aria-label={`Páginas de ${current.label}`}>
              {current.items.map((i) => (
                <NavLink
                  key={i.to}
                  to={i.to}
                  className={`section-tabs__tab ${currentTab === i ? 'is-active' : ''}`}
                  aria-current={currentTab === i ? 'page' : undefined}
                >
                  {i.label}
                </NavLink>
              ))}
            </nav>
          )}
          <Outlet />
        </main>
      </div>
    </div>
  )
}
