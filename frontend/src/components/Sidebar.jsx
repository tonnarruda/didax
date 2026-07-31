import { Link, NavLink } from 'react-router-dom'

import { getDevIdentity } from '../api/client.js'
import Logo from './Logo.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import {
  coordinator,
  coordinatorMenu,
  menu,
  professor,
  student,
  studentMenu,
} from '../data/mock.js'
import { useRole } from '../hooks/useRole.jsx'
import './Sidebar.css'

/** Menu lateral — itens e perfil mudam por área (professor / coordenador / aluno). */
export default function Sidebar() {
  const { area, isCoordinator, isStudent } = useRole()
  const items = isStudent ? studentMenu : isCoordinator ? coordinatorMenu : menu
  const profile = isStudent ? student : isCoordinator ? coordinator : professor
  const identity = getDevIdentity()
  const displayName = identity['X-Didax-Name'] || profile.nomeCompleto
  const homeTo = isStudent ? '/aluno' : isCoordinator ? '/coordenador' : '/'
  const { switchTo, switchLabel } = areaSwitch(area)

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

/** Ciclo professor → coordenador → aluno → professor. */
function areaSwitch(area) {
  if (area === 'coordenador') {
    return { switchTo: '/aluno', switchLabel: 'Área do aluno' }
  }
  if (area === 'aluno') {
    return { switchTo: '/', switchLabel: 'Área do professor' }
  }
  return { switchTo: '/coordenador', switchLabel: 'Área do coordenador' }
}
