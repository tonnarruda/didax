import { useEffect, useId, useRef, useState } from 'react'

import { rovingIndex } from '../../lib/focus.js'
import { cx } from '../../lib/cx.js'
import { Button } from './Button.jsx'
import './Menu.css'

/**
 * Menu de ações (padrão menu button da WAI-ARIA): Enter, espaço ou seta abrem;
 * setas, Home e End andam; Esc e clique fora fecham e devolvem o foco ao botão.
 * items: [{ label, onSelect, disabled?, danger? }].
 */
export function Menu({ label, icon = 'more', iconOnly = true, items, align = 'end' }) {
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)
  const buttonRef = useRef(null)
  const listRef = useRef(null)
  const id = useId()
  const disabled = items.map((i) => Boolean(i.disabled))

  useEffect(() => {
    if (!open) return undefined
    listRef.current?.querySelectorAll('[role="menuitem"]')[active]?.focus()
    const onDown = (e) => {
      if (!listRef.current?.contains(e.target) && !buttonRef.current?.contains(e.target)) setOpen(false)
    }
    document.addEventListener('mousedown', onDown)
    return () => document.removeEventListener('mousedown', onDown)
  }, [open, active])

  const openAt = (index) => {
    setActive(index ?? rovingIndex('Home', 0, disabled) ?? 0)
    setOpen(true)
  }
  const close = () => {
    setOpen(false)
    buttonRef.current?.focus()
  }
  const choose = (item) => {
    if (item.disabled) return
    close()
    item.onSelect()
  }

  const onButtonKey = (e) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      openAt(rovingIndex(e.key === 'ArrowDown' ? 'Home' : 'End', 0, disabled))
    }
  }
  const onListKey = (e) => {
    if (e.key === 'Escape' || e.key === 'Tab') {
      e.preventDefault()
      close()
      return
    }
    const next = rovingIndex(e.key, active, disabled)
    if (next !== null) {
      e.preventDefault()
      setActive(next)
    }
  }

  return (
    <div className="menu">
      <Button
        ref={buttonRef}
        variant="ghost"
        icon={icon}
        iconOnly={iconOnly}
        iconEnd={!iconOnly}
        aria-label={iconOnly ? label : undefined}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={() => (open ? close() : openAt())}
        onKeyDown={onButtonKey}
      >
        {!iconOnly && label}
      </Button>
      {open && (
        <ul id={id} ref={listRef} className={cx('menu__list', `menu__list--${align}`)} role="menu" aria-label={label} onKeyDown={onListKey}>
          {items.map((item, i) => (
            <li
              key={item.label}
              role="menuitem"
              tabIndex={i === active ? 0 : -1}
              aria-disabled={item.disabled || undefined}
              className={cx('menu__item', item.danger && 'menu__item--danger')}
              onClick={() => choose(item)}
              onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), choose(item))}
            >
              {item.label}
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
