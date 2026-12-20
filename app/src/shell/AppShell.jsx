import { useEffect, useState } from 'react'
import { NavLink, useLocation, useNavigate } from 'react-router-dom'
import { request } from '../api/client.js'
import Logo from '../components/Logo.jsx'
import {
  IconAssessment,
  IconBell,
  IconBookText,
  IconCalendar,
  IconClasses,
  IconClose,
  IconCorrections,
  IconHistory,
  IconHome,
  IconLessonPlan,
  IconLibrary,
  IconLogout,
  IconMaterials,
  IconMenu,
  IconQuestionBank,
  IconReports,
  IconSearch,
  IconSettings,
  IconStudents,
  IconTarget,
  IconTeachers,
  IconTrendUp,
} from '../components/icons/Icons.jsx'
import { canSearch, searchHref } from '../lib/desk.js'
import { initials, roleLabel } from '../lib/session.js'

const ICONS = {
  inicio: IconHome,
  planos: IconLessonPlan,
  avaliacoes: IconAssessment,
  banco: IconQuestionBank,
  materiais: IconMaterials,
  letramento: IconBookText,
  turmas: IconClasses,
  alunos: IconStudents,
  professores: IconTeachers,
  periodo: IconCalendar,
  virada: IconHistory,
  correcoes: IconCorrections,
  relatorios: IconReports,
  diagnostico: IconTarget,
  gestao: IconReports,
  intervencoes: IconTrendUp,
  biblioteca: IconLibrary,
  calendario: IconCalendar,
  historico: IconHistory,
  configuracoes: IconSettings,
  boletim: IconReports,
}

export default function AppShell({
  items,
  searchPlaceholder,
  extra,
  onLogout,
  role,
  support = false,
  userName = '',
  children,
}) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const [noticeOpen, setNoticeOpen] = useState(false)
  const [notices, setNotices] = useState([])
  const [query, setQuery] = useState('')
  const showSearch = Boolean(searchPlaceholder) && canSearch(role, support)
  const unread = notices.filter((item) => !item.read).length
  const papel = support ? 'Suporte Didax' : roleLabel(role)

  useEffect(() => {
    setMenuOpen(false)
  }, [pathname])

  useEffect(() => {
    if (!menuOpen) return undefined
    const onKey = (event) => event.key === 'Escape' && setMenuOpen(false)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [menuOpen])

  useEffect(() => {
    if (!showSearch) return undefined
    const onKey = (event) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        document.querySelector('.search__input')?.focus()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [showSearch])

  useEffect(() => {
    let cancelled = false
    request('/v1/notifications')
      .then((data) => {
        if (!cancelled) setNotices(data.items ?? [])
      })
      .catch(() => {
        if (!cancelled) setNotices([])
      })
    return () => {
      cancelled = true
    }
  }, [])

  async function markRead(id) {
    await request(`/v1/notifications/${id}/read`, { method: 'PATCH', body: {} })
    setNotices((current) => current.map((item) => (item.id === id ? { ...item, read: true } : item)))
  }

  return (
    <div className={`app${menuOpen ? ' app--menu-open' : ''}`}>
      {menuOpen ? <div className="app__backdrop" onClick={() => setMenuOpen(false)} aria-hidden="true" /> : null}
      <aside id="app-sidebar" className={`sidebar${menuOpen ? ' sidebar--open' : ''}`} aria-label="Menu">
        <div className="sidebar__brand">
          <NavLink to="/" aria-label="Início" className="sidebar__logo">
            <Logo />
          </NavLink>
          <button type="button" className="sidebar__iconbtn sidebar__close" aria-label="Fechar menu" onClick={() => setMenuOpen(false)}>
            <IconClose aria-hidden="true" />
          </button>
        </div>
        <nav className="sidebar__nav" aria-label="Navegação principal">
          <ul>
            {items.map((item) => {
              const Icon = ICONS[item.id] ?? IconHome
              return (
                <li key={item.id}>
                  <NavLink
                    to={item.to}
                    end={item.to === '/'}
                    className={({ isActive }) => `nav-item${isActive ? ' nav-item--active' : ''}`}
                  >
                    {({ isActive }) => (
                      <>
                        <span className="nav-item__icon">
                          <Icon solid={isActive} />
                        </span>
                        <span className="nav-item__label">{item.label}</span>
                      </>
                    )}
                  </NavLink>
                </li>
              )
            })}
          </ul>
        </nav>
        <div className="sidebar__footer">
          <div className="profile">
            <span className="profile__avatar" aria-hidden="true">{initials(userName)}</span>
            <span className="profile__info">
              <span className="profile__name" title={userName}>{userName}</span>
              {papel ? <span className="profile__role">{papel}</span> : null}
            </span>
            <button type="button" className="sidebar__iconbtn profile__logout" title="Sair" aria-label="Sair" onClick={onLogout}>
              <IconLogout aria-hidden="true" />
            </button>
          </div>
        </div>
      </aside>
      <div className="app__main">
        <header className="topbar">
          <button
            type="button"
            className="topbar__menu"
            aria-label="Abrir menu"
            aria-expanded={menuOpen}
            aria-controls="app-sidebar"
            onClick={() => setMenuOpen(true)}
          >
            <IconMenu aria-hidden="true" />
          </button>
          {extra}
          {showSearch ? (
            <form
              className="search"
              role="search"
              onSubmit={(event) => {
                event.preventDefault()
                navigate(searchHref(query))
              }}
            >
              <IconSearch className="search__icon" />
              <input
                className="search__input"
                type="search"
                placeholder={searchPlaceholder}
                aria-label="Buscar"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
              />
              <kbd className="search__kbd" aria-hidden="true">⌘K</kbd>
            </form>
          ) : <div className="search" />}
          <div className="topbar__actions">
            <div className="bell-wrap">
              <button
                type="button"
                className="bell"
                aria-label="Notificações"
                aria-expanded={noticeOpen}
                onClick={() => setNoticeOpen((open) => !open)}
              >
                <IconBell />
                {unread > 0 ? <span className="bell__badge">{unread}</span> : null}
              </button>
              {noticeOpen ? (
                <div className="notif-panel" role="dialog" aria-label="Notificações">
                  {notices.length === 0 ? (
                    <p className="notif-panel__empty">Nenhuma notificação.</p>
                  ) : (
                    notices.map((item) => (
                      <button
                        key={item.id}
                        type="button"
                        className={`notif-panel__item${item.read ? ' notif-panel__item--read' : ''}`}
                        onClick={() => {
                          if (!item.read) markRead(item.id).catch(() => {})
                        }}
                      >
                        <strong>{item.title}</strong>
                        <span>{item.body}</span>
                        {item.reason ? <span className="notif-panel__reason">{item.reason}</span> : null}
                        {!item.read ? <span>Marcar como lida</span> : <span>Lida</span>}
                      </button>
                    ))
                  )}
                </div>
              ) : null}
            </div>
          </div>
        </header>
        <main className="app__content">{children}</main>
      </div>
    </div>
  )
}
