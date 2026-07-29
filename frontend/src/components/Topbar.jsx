import {
  IconBell,
  IconChevronDown,
  IconSearch,
} from './icons/Icons.jsx'
import { professor } from '../data/mock.js'
import './Topbar.css'

export default function Topbar() {
  return (
    <header className="topbar">
      <div className="search">
        <input
          className="search__input"
          type="search"
          placeholder="Buscar..."
          aria-label="Buscar"
        />
        <IconSearch className="search__icon" />
      </div>

      <div className="topbar__actions">
        <button type="button" className="bell" aria-label="Notificações">
          <IconBell />
          {professor.notificacoes > 0 && (
            <span className="bell__badge">{professor.notificacoes}</span>
          )}
        </button>

        <button type="button" className="account">
          <img className="account__avatar" src={professor.avatar} alt="" />
          <IconChevronDown className="account__chevron" />
        </button>
      </div>
    </header>
  )
}
