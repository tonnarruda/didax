import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import {
  IconBell,
  IconPlus,
  IconSearch,
  IconSparkles,
} from './icons/Icons.jsx'
import { listNotifications } from '../api/notifications.js'
import { useAsync } from '../hooks/useAsync.js'
import './Topbar.css'

/**
 * Header fixo: busca global (Biblioteca), criar plano, IA Didax e notificações.
 */
export default function Topbar() {
  const navigate = useNavigate()
  const { pathname, search } = useLocation()

  const inPlans = pathname === '/planos' || pathname.startsWith('/planos/')
  const [term, setTerm] = useState(() => {
    if (pathname.startsWith('/biblioteca')) {
      return new URLSearchParams(search).get('q') || ''
    }
    return ''
  })
  const [openNotifs, setOpenNotifs] = useState(false)
  const inputRef = useRef(null)

  const notifs = useAsync((signal) => listNotifications(signal))
  const items = notifs.data?.items ?? []
  const unread = items.filter((n) => !n.read).length

  useEffect(() => {
    const onKey = (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        inputRef.current?.focus()
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [])

  const submit = (e) => {
    e.preventDefault()
    const q = term.trim()
    navigate(q ? `/biblioteca?q=${encodeURIComponent(q)}` : '/biblioteca')
  }

  return (
    <header className="topbar">
      <form className="search" onSubmit={submit} role="search">
        <IconSearch className="search__icon" />
        <input
          ref={inputRef}
          className="search__input"
          type="search"
          value={term}
          onChange={(e) => setTerm(e.target.value)}
          placeholder="Buscar planos, avaliações, materiais…"
          aria-label="Buscar"
        />
        <kbd className="search__kbd" aria-hidden="true">
          ⌘K
        </kbd>
      </form>

      <div className="topbar__actions">
        {inPlans && (
          <button
            type="button"
            className="btn btn--primary"
            onClick={() => navigate('/planos/novo')}
          >
            <IconPlus /> Novo plano
          </button>
        )}

        <button
          type="button"
          className="btn btn--ai"
          onClick={() => navigate('/ia-didax')}
        >
          <IconSparkles /> IA Didax
        </button>

        <div className="bell-wrap">
          <button
            type="button"
            className="bell"
            aria-label="Notificações"
            aria-expanded={openNotifs}
            onClick={() => setOpenNotifs((v) => !v)}
          >
            <IconBell />
            {unread > 0 && <span className="bell__badge">{unread}</span>}
          </button>
          {openNotifs && (
            <div className="notif-panel" role="dialog" aria-label="Notificações">
              {notifs.loading && <p className="notif-panel__empty">Carregando…</p>}
              {!notifs.loading && items.length === 0 && (
                <p className="notif-panel__empty">Nenhuma notificação.</p>
              )}
              {!notifs.loading &&
                items.map((n) => (
                  <button
                    key={n.id}
                    type="button"
                    className="notif-panel__item"
                    onClick={() => {
                      setOpenNotifs(false)
                      if (n.id.startsWith('event-')) navigate('/calendario')
                      else if (n.id.includes('correction')) navigate('/correcoes')
                    }}
                  >
                    <strong>{n.title}</strong>
                    <span>{n.body}</span>
                  </button>
                ))}
            </div>
          )}
        </div>
      </div>
    </header>
  )
}
