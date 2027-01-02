import { useEffect, useRef } from 'react'
import { NavLink, useLocation } from 'react-router-dom'

import './SectionNav.css'

/**
 * Seções de um módulo, cada uma com o próprio endereço (link, aviso e
 * "voltar" continuam valendo). sections: [{ to, label, end? }].
 */
export default function SectionNav({ label, sections }) {
  const { pathname } = useLocation()
  const listRef = useRef(null)
  // No celular a barra rola: a seção ativa entra na tela, só na horizontal
  // (mesma regra das abas, components/Tabs.jsx).
  useEffect(() => {
    const list = listRef.current
    const link = list?.querySelector('.section-nav__link--active')
    if (!list || !link || list.scrollWidth <= list.clientWidth) return
    const left = link.offsetLeft - list.offsetLeft
    if (left < list.scrollLeft) list.scrollLeft = left
    else if (left + link.offsetWidth > list.scrollLeft + list.clientWidth) list.scrollLeft = left + link.offsetWidth - list.clientWidth
  }, [pathname])
  if (sections.length < 2) return null
  return (
    <nav className="section-nav" aria-label={label}>
      <ul ref={listRef} className="section-nav__list">
        {sections.map((s) => (
          <li key={s.to}>
            <NavLink to={s.to} end={s.end} className={({ isActive }) => `section-nav__link${isActive ? ' section-nav__link--active' : ''}`}>
              {s.label}
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  )
}
