import { NavLink } from 'react-router-dom'
import Logo from './Logo.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import { menu, professor } from '../data/mock.js'
import './Sidebar.css'

/** 6.2 Menu lateral — o item ativo vem da rota, não de estado local. */
export default function Sidebar() {
  return (
    <aside className="sidebar">
      <div className="sidebar__brand">
        <NavLink to="/" aria-label="Início">
          <Logo />
        </NavLink>
      </div>

      <nav className="sidebar__nav" aria-label="Navegação principal">
        <ul>
          {menu.map(({ id, label, to, Icon }) => (
            <li key={id}>
              <NavLink
                to={to}
                end={to === '/'}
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
        <button type="button" className="profile">
          <img className="profile__avatar" src={professor.avatar} alt="" />
          <span className="profile__info">
            <span className="profile__name">{professor.nomeCompleto}</span>
            <span className="profile__link">Ver perfil</span>
          </span>
          <IconChevronRight className="profile__chevron" />
        </button>
      </div>
    </aside>
  )
}
