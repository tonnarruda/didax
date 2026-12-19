import type { ReactNode } from 'react'

export interface TabItem {
  id: string
  label: string
  hidden?: boolean
}

export function Tabs({ tabs, active, onChange, children }: { tabs: TabItem[]; active: string; onChange: (id: string) => void; children?: ReactNode }) {
  const visible = tabs.filter((t) => !t.hidden)
  return (
    <div className="tabs">
      <div role="tablist" className="tabs__list">
        {visible.map((t) => (
          <button
            key={t.id}
            role="tab"
            type="button"
            aria-selected={t.id === active}
            className={`tabs__tab ${t.id === active ? 'is-active' : ''}`}
            onClick={() => onChange(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <div role="tabpanel" className="tabs__panel">
        {children}
      </div>
    </div>
  )
}
