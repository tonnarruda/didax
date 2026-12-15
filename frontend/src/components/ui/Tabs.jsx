import { useId, useRef } from 'react'

import { rovingIndex } from '../../lib/focus.js'
import { cx } from '../../lib/cx.js'
import './Tabs.css'

/**
 * Abas (padrão tabs da WAI-ARIA, ativação manual): setas e Home/End andam,
 * Enter/espaço ou clique escolhem. tabs: [{ id, label }]. children é o painel
 * da aba ativa.
 */
export function Tabs({ tabs, active, onChange, label, children }) {
  const base = useId()
  const refs = useRef([])
  const index = tabs.findIndex((t) => t.id === active)
  const disabled = tabs.map(() => false)

  const onKeyDown = (e, i) => {
    const next = rovingIndex(e.key, i, disabled, 'horizontal')
    if (next === null) return
    e.preventDefault()
    refs.current[next]?.focus()
  }

  return (
    <div className="tabs">
      <div className="tabs__list" role="tablist" aria-label={label}>
        {tabs.map((t, i) => (
          <button
            key={t.id}
            ref={(el) => (refs.current[i] = el)}
            type="button"
            role="tab"
            id={`${base}-tab-${t.id}`}
            aria-selected={i === index}
            aria-controls={`${base}-panel`}
            tabIndex={i === index ? 0 : -1}
            className={cx('tabs__tab', i === index && 'tabs__tab--active')}
            onClick={() => onChange(t.id)}
            onKeyDown={(e) => onKeyDown(e, i)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <div className="tabs__panel" role="tabpanel" id={`${base}-panel`} aria-labelledby={`${base}-tab-${active}`} tabIndex={0}>
        {children}
      </div>
    </div>
  )
}
