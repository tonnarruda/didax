import { NavLink } from 'react-router-dom'

import Logo from './Logo.jsx'
import {
  coordinator,
  coordinatorMenu,
  menu,
  professor,
  student,
  studentMenu,
} from '../data/mock.js'
import { useAuth } from '../hooks/useAuth.jsx'
import { useRole } from '../hooks/useRole.jsx'
import './Sidebar.css'

/** Menu lateral — itens e perfil mudam por papel da sessão. */
export default function Sidebar() {
  const { isCoordinator, isStudent } = useRole()
  const { user, logout } = useAuth()
  const fluencyEnabled = import.meta.env.VITE_FLUENCY_ENABLED === 'true' || !import.meta.env.PROD
  const raw = isStudent ? studentMenu : isCoordinator ? coordinatorMenu : menu
  const items = fluencyEnabled ? raw : raw.filter((item) => item.id !== 'fluencia')
  const profile = isStudent ? student : isCoordinator ? coordinator : professor
  const displayName = user?.name || profile.nomeCompleto
  const homeTo = isStudent ? '/aluno' : isCoordinator ? '/coordenador' : '/'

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
                end={to === '/' || to === '/coordenador' || to === '/aluno'}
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
        <div className="profile">
          <img className="profile__avatar" src={profile.avatar} alt="" />
          <span className="profile__info">
            <span className="profile__name">{displayName}</span>
            <button type="button" className="profile__link" onClick={() => logout()}>
              Sair
            </button>
          </span>
        </div>
      </div>
    </aside>
  )
}
