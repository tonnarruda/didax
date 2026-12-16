import { useEffect, useRef, useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import {
  IconBell,
  IconMenu,
  IconSearch,
  IconSparkles,
} from './icons/Icons.jsx'
import { listNotifications, markNotificationRead } from '../api/notifications.js'
import { isExternalLink, notificationTarget, notificationWhen } from '../lib/notifications.js'
import { useAsync } from '../hooks/useAsync.js'
import { useRole } from '../hooks/useRole.jsx'
import { useAICredits } from '../hooks/useAICredits.jsx'
import { costLabel, teacherBalance } from '../lib/aiCredits.js'
import './Topbar.css'

/**
 * Header fixo: busca global (Biblioteca), créditos de IA e notificações.
 */
export default function Topbar({ menuOpen = false, onOpenMenu }) {
  const navigate = useNavigate()
  const { pathname, search } = useLocation()
  const { href } = useRole()
  const credits = teacherBalance(useAICredits().data)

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
    navigate(q ? `${href('/biblioteca')}?q=${encodeURIComponent(q)}` : href('/biblioteca'))
  }

  return (
    <header className="topbar">
      <button
        type="button"
        className="topbar__menu"
        aria-label="Abrir menu"
        aria-expanded={menuOpen}
        aria-controls="app-sidebar"
        onClick={onOpenMenu}
      >
        <IconMenu aria-hidden="true" />
      </button>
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
        {/* "Novo plano" fica só no cabeçalho da lista de planos. */}
        {credits && (
          <span
            className={`ai-chip${credits.total > 0 && credits.remaining <= credits.total * 0.2 ? ' ai-chip--low' : ''}`}
            role="status"
            title="Seus créditos de IA restantes neste mês. O detalhe e o custo de cada ação estão em Configurações."
          >
            <IconSparkles aria-hidden="true" />
            <span className="ai-chip__label">IA ·</span> {costLabel(credits.remaining)}
          </span>
        )}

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
                    className={`notif-panel__item${n.read ? ' notif-panel__item--read' : ''}`}
                    onClick={() => {
                      if (!n.read) {
                        markNotificationRead(n.id).then(() => notifs.reload()).catch(() => {})
                      }
                      setOpenNotifs(false)
                      const target = notificationTarget(n)
                      if (isExternalLink(target)) window.open(target, '_blank', 'noopener,noreferrer')
                      else if (target) navigate(href(target))
                    }}
                  >
                    <strong>{n.title}</strong>
                    <span>{n.body}</span>
                    {n.reason && <span className="notif-panel__reason">{n.reason}</span>}
                    <time className="notif-panel__when" dateTime={n.created_at}>{notificationWhen(n.created_at)}</time>
                  </button>
                ))}
            </div>
          )}
        </div>
      </div>
    </header>
  )
}
