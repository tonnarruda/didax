import { useEffect, useId, useRef, useState } from 'react'
import { IconChevronDown, IconClose } from './icons/Icons.jsx'

export function Button({ children, type = 'button', block = false, ghost = false, ...props }) {
  const className = ['btn', block ? 'btn-block' : '', ghost ? 'btn-ghost' : ''].filter(Boolean).join(' ')
  return (
    <button type={type} className={className} {...props}>
      {children}
    </button>
  )
}

export function Field({ id, label, ...props }) {
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <input id={id} {...props} />
    </div>
  )
}

export function Banner({ tone = 'info', children }) {
  return <div className={`banner banner-${tone}`}>{children}</div>
}

export function List({ items, renderItem }) {
  return (
    <ul className="list">
      {items.map((item) => (
        <li key={item.id}>{renderItem(item)}</li>
      ))}
    </ul>
  )
}

export function Empty({ title, text }) {
  return (
    <div className="empty">
      <strong>{title}</strong>
      <p>{text}</p>
    </div>
  )
}

export function Spinner({ label = 'Carregando' }) {
  return <span className="spinner" role="status" aria-label={label} />
}

export function Loading({ text = 'Carregando…' }) {
  return <div className="loading">{text}</div>
}

export function ErrorState({ text }) {
  return <div className="error-state">{text}</div>
}

function useDismiss(ref, onDismiss, active) {
  useEffect(() => {
    if (!active) return undefined
    const onPointer = (e) => {
      if (ref.current && !ref.current.contains(e.target)) onDismiss()
    }
    const onKey = (e) => {
      if (e.key === 'Escape') onDismiss()
    }
    document.addEventListener('mousedown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [ref, onDismiss, active])
}

export function Menu({ label = 'Ações', items, align = 'right' }) {
  const [open, setOpen] = useState(false)
  const ref = useRef(null)
  useDismiss(ref, () => setOpen(false), open)
  return (
    <div className="menu" ref={ref}>
      <button type="button" className="menu__trigger" aria-label={label} aria-expanded={open} onClick={() => setOpen((v) => !v)}>
        <span aria-hidden="true">•••</span>
      </button>
      {open ? (
        <ul className={`menu__list menu__list--${align}`} role="menu">
          {items.filter((item) => !item.hidden).map((item) => (
            <li key={item.label} role="none">
              <button
                type="button"
                role="menuitem"
                className={`menu__item${item.danger ? ' menu__item--danger' : ''}`}
                disabled={item.disabled}
                onClick={() => {
                  setOpen(false)
                  item.onSelect()
                }}
              >
                {item.label}
              </button>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}

export function FilterSelect({ label, options, value, onChange, multiple = false }) {
  const [open, setOpen] = useState(false)
  const ref = useRef(null)
  useDismiss(ref, () => setOpen(false), open)
  const selected = multiple ? value ?? [] : value ? [value] : []
  const summary = selected.length === 0 ? label : selected.length === 1
    ? options.find((o) => o.value === selected[0])?.label ?? label
    : `${label} (${selected.length})`
  const toggle = (optionValue) => {
    if (!multiple) {
      onChange(value === optionValue ? '' : optionValue)
      setOpen(false)
      return
    }
    const next = selected.includes(optionValue) ? selected.filter((v) => v !== optionValue) : [...selected, optionValue]
    onChange(next)
  }
  return (
    <div className="filter" ref={ref}>
      <button type="button" className={`filter__trigger${selected.length ? ' filter__trigger--active' : ''}`} aria-expanded={open} onClick={() => setOpen((v) => !v)}>
        {summary}
        <IconChevronDown className="filter__caret" />
      </button>
      {open ? (
        <div className="filter__panel">
          {options.map((option) => (
            <label key={option.value} className="filter__option">
              <input type={multiple ? 'checkbox' : 'radio'} checked={selected.includes(option.value)} onChange={() => toggle(option.value)} />
              <span>{option.label}</span>
            </label>
          ))}
          {selected.length > 0 ? (
            <button type="button" className="filter__clear" onClick={() => { onChange(multiple ? [] : ''); setOpen(false) }}>Limpar</button>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}

export function Modal({ title, children, onClose, footer, wide = false }) {
  const titleId = useId()
  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKey)
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = previous
    }
  }, [onClose])
  return (
    <div className="overlay" role="presentation" onClick={onClose}>
      <div className={`modal${wide ? ' modal--wide' : ''}`} role="dialog" aria-modal="true" aria-labelledby={titleId} onClick={(event) => event.stopPropagation()}>
        <header className="modal__head">
          <h2 className="modal__title" id={titleId}>{title}</h2>
          <button type="button" className="modal__close" aria-label="Fechar" onClick={onClose}><IconClose /></button>
        </header>
        <div className="modal__body">{children}</div>
        {footer ? <footer className="modal__foot">{footer}</footer> : null}
      </div>
    </div>
  )
}
