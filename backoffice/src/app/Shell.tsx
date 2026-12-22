import { useEffect, useState } from 'react'
import { Link, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '@/auth/AuthProvider'
import { can } from '@/permissions/permissions'
import { ROLE_LABELS } from '@/types/auth'
import { Button } from '@/ui'
import { BriefcaseIcon, ChevronRightIcon, CloseIcon, CpuIcon, LayoutDashboardIcon, LogOutIcon, MenuIcon } from '@/ui/icons'
import { activeItem, NAVIGATION } from './navigation'

const GROUP_ICONS: Record<string, () => JSX.Element> = {
  Operação: () => <LayoutDashboardIcon />,
  Negócio: () => <BriefcaseIcon />,
  Tecnologia: () => <CpuIcon />,
}

/**
 * Layout do backoffice: o menu lateral mostra só as áreas (§4.1: Operação,
 * Negócio, Tecnologia); as páginas da área ficam como abas no topo do conteúdo.
 */
export function Shell() {
  const { operator, logout } = useAuth()
  const { pathname } = useLocation()
  const [open, setOpen] = useState(false)
  const groups = NAVIGATION.map((g) => ({ ...g, items: g.items.filter((i) => can(operator, i.permission)) })).filter((g) => g.items.length)
  const current = activeItem(pathname, groups)
  const group = groups.find((g) => current && g.items.includes(current)) ?? groups[0]
  useEffect(() => setOpen(false), [pathname])

  return (
    <div className={`shell ${open ? 'shell--nav-open' : ''}`}>
      <a href="#conteudo" className="sr-only">
        Pular para o conteúdo
      </a>
      <aside className="sidebar" aria-label="Menu principal">
        <div className="sidebar__brand">
          <img src="/didax-logo.png" alt="DIDAX" className="sidebar__logo" />
          <span className="sidebar__tag">Backoffice</span>
          <button type="button" className="icon-btn sidebar__close" aria-label="Fechar menu" onClick={() => setOpen(false)}>
            <CloseIcon />
          </button>
        </div>
        <span className="sidebar__caption">Gerenciamento</span>
        <nav className="sidebar__nav" aria-label="Áreas do backoffice">
          {groups.map((g) => {
            const icon = GROUP_ICONS[g.label]
            return (
              <Link key={g.label} to={g.items[0].to} className={`nav-item ${group === g ? 'is-active' : ''}`} aria-current={group === g ? 'page' : undefined}>
                {icon && <span className="nav-item__icon">{icon()}</span>}
                <span>{g.label}</span>
                <ChevronRightIcon className="nav-item__chevron" />
              </Link>
            )
          })}
        </nav>
      </aside>
      <div className="scrim" onClick={() => setOpen(false)} aria-hidden />
      <div className="shell__main">
        <header className="topbar">
          <button type="button" className="icon-btn topbar__menu" aria-label="Abrir menu" aria-expanded={open} onClick={() => setOpen((o) => !o)}>
            <MenuIcon />
          </button>
          {group && current && (
            <div className="topbar__context">
              <span>{group.label}</span>
              <strong>{current.label}</strong>
            </div>
          )}
          <div className="topbar__spacer" />
          {operator && (
            <div className="topbar__user">
              <span className="avatar" aria-hidden>
                {operator.name.slice(0, 1).toUpperCase()}
              </span>
              <div className="topbar__who">
                <strong className="ellipsis">{operator.name}</strong>
                <span className="ellipsis">{ROLE_LABELS[operator.role] ?? operator.role}</span>
              </div>
              <Button variant="ghost" size="sm" onClick={() => void logout()}>
                <LogOutIcon />
                Sair
              </Button>
            </div>
          )}
        </header>
        <main className="content" id="conteudo">
          {group && (
            <nav className="tabs section-tabs" aria-label={`Páginas de ${group.label}`}>
              {group.items.map((i) => (
                <Link key={i.to} to={i.to} className={`tabs__tab ${current === i ? 'is-active' : ''}`} aria-current={current === i ? 'page' : undefined}>
                  {i.label}
                </Link>
              ))}
            </nav>
          )}
          <Outlet />
        </main>
      </div>
    </div>
  )
}
