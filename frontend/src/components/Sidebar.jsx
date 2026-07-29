import Logo from './Logo.jsx'
import { IconChevronRight } from './icons/Icons.jsx'
import { menu, professor } from '../data/mock.js'
import './Sidebar.css'

export default function Sidebar({ ativo = 'inicio', onSelect = () => {} }) {
  return (
    <aside className="sidebar">
      <div className="sidebar__brand">
        <Logo />
      </div>

      <nav className="sidebar__nav" aria-label="Navegação principal">
        <ul>
          {menu.map(({ id, label, Icon }) => {
            const isActive = id === ativo
            return (
              <li key={id}>
                <button
                  type="button"
                  className={`nav-item${isActive ? ' nav-item--active' : ''}`}
                  aria-current={isActive ? 'page' : undefined}
                  onClick={() => onSelect(id)}
                >
                  <span className="nav-item__icon">
                    <Icon solid={isActive} />
                  </span>
                  <span className="nav-item__label">{label}</span>
                </button>
              </li>
            )
          })}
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
