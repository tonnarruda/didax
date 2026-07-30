import { Link, NavLink } from 'react-router-dom'

import { getDevIdentity } from '../api/client.js'
import Logo from './Logo.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import { coordinator, coordinatorMenu, menu, professor } from '../data/mock.js'
import { useRole } from '../hooks/useRole.jsx'
import './Sidebar.css'

/** Menu lateral — itens e perfil mudam na área do coordenador. */
export default function Sidebar() {
  const { isCoordinator } = useRole()
  const items = isCoordinator ? coordinatorMenu : menu
  const profile = isCoordinator ? coordinator : professor
  const identity = getDevIdentity()
  const displayName = identity['X-Didax-Name'] || profile.nomeCompleto
  const homeTo = isCoordinator ? '/coordenador' : '/'
  const switchTo = isCoordinator ? '/' : '/coordenador'
  const switchLabel = isCoordinator ? 'Área do professor' : 'Área do coordenador'

  return (
    <aside className="sidebar">
      <div className="sidebar__brand">
        <NavLink to={homeTo} aria-label="Início">
          <Logo />
        </NavLink>
      </div>

      <nav className="sidebar__nav" aria-label="Navegação principal">
        <ul>
          {items.map(({ id, label, to, Icon }) => (
            <li key={id}>
              <NavLink
                to={to}
                end={to === '/' || to === '/coordenador'}
                className={({ isActive }) =>
                  `nav-item${isActive ? ' nav-item--active' : ''}`
                }
              >
                {({ isActive }) => (
                  <>
                    <span className="nav-item__icon">
                      <Icon solid={isActive} />
                    </span>
                    <span className="nav-item__label">{label}</span>
                  </>
                )}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>

      <div className="sidebar__footer">
        <Link className="profile" to={switchTo}>
          <img className="profile__avatar" src={profile.avatar} alt="" />
          <span className="profile__info">
            <span className="profile__name">{displayName}</span>
            <span className="profile__link">{switchLabel}</span>
          </span>
          <IconChevronRight className="profile__chevron" />
        </Link>
      </div>
    </aside>
  )
}
