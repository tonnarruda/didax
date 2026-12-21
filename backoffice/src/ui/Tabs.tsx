import { NavLink } from 'react-router-dom'

export interface TabItem {
  key: string
  label: string
  /** Com `to`, a aba é um link (rota); sem, é estado local. */
  to?: string
  hidden?: boolean
}

export function Tabs({ items, active, onChange, label }: { items: TabItem[]; active?: string; onChange?: (key: string) => void; label: string }) {
  const visible = items.filter((i) => !i.hidden)
  return (
    <nav className="tabs" aria-label={label}>
      {visible.map((i) =>
        i.to ? (
          <NavLink key={i.key} to={i.to} end className={({ isActive }) => `tabs__tab ${isActive ? 'is-active' : ''}`}>
            {i.label}
          </NavLink>
        ) : (
          <button
            key={i.key}
            type="button"
            className={`tabs__tab ${active === i.key ? 'is-active' : ''}`}
            aria-current={active === i.key ? 'page' : undefined}
            onClick={() => onChange?.(i.key)}
          >
            {i.label}
          </button>
        ),
      )}
    </nav>
  )
}
