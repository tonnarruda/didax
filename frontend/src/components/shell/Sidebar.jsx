import { useEffect, useRef } from 'react'
import { NavLink, useLocation } from 'react-router-dom'

import { useSession } from '../../app/session.jsx'
import { cx } from '../../lib/cx.js'
import { isActive, navItems } from '../../lib/nav.js'
import { Button, Icon } from '../ui'
import './Sidebar.css'

/**
 * Menu lateral pelo papel (BR-56). A partir de 900 px fica fixo; abaixo, é uma
 * gaveta aberta pelo ☰ da barra superior: foco entra nela, Esc e o fundo fecham,
 * e escolher um item fecha.
 */
export function Sidebar({ open, onClose }) {
  const { role } = useSession()
  const { pathname } = useLocation()
  const closeRef = useRef(null)
  const items = navItems(role)

  useEffect(() => {
    if (!open) return undefined
    closeRef.current?.focus()
    const onKey = (e) => e.key === 'Escape' && onClose(false)
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [open, onClose])

  return (
    <>
      {open && <div className="sidebar-backdrop" onClick={() => onClose(false)} aria-hidden="true" />}
      <aside id="app-sidebar" className={cx('sidebar', open && 'sidebar--open')} aria-label="Menu principal">
        <div className="sidebar__top">
          <img className="sidebar__logo" src="/didax-logo.png" alt="Didax" width="112" height="34" />
          <span className="sidebar__close">
            <Button ref={closeRef} variant="ghost" icon="close" iconOnly aria-label="Fechar menu" onClick={() => onClose(false)} />
          </span>
        </div>
        <nav>
          <ul className="sidebar__list">
            {items.map((item) => (
              <li key={item.id}>
                <NavLink
                  to={item.to}
                  className={cx('sidebar__item', isActive(item, pathname) && 'sidebar__item--active')}
                  aria-current={isActive(item, pathname) ? 'page' : undefined}
                  onClick={() => onClose(true)}
                  end={item.to === '/'}
                >
                  <Icon name={item.icon} />
                  <span>{item.label}</span>
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>
      </aside>
    </>
  )
}
