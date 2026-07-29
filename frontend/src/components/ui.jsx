import { useEffect, useId, useRef, useState } from 'react'
import { IconChevronDown, IconClose } from './icons/Icons.jsx'
import './ui.css'

/** Peças de interface reaproveitadas pelas telas do módulo. */

export function StatusBadge({ status }) {
  const label = {
    draft: 'Rascunho',
    published: 'Publicado',
    archived: 'Arquivado',
    trashed: 'Na lixeira',
  }[status]
  return <span className={`badge badge--${status}`}>{label ?? status}</span>
}

export function Chip({ children, tone = 'neutral', onClick, title }) {
  const Tag = onClick ? 'button' : 'span'
  return (
    <Tag
      className={`chip chip--${tone}`}
      onClick={onClick}
      title={title}
      type={onClick ? 'button' : undefined}
    >
      {children}
    </Tag>
  )
}

export function Spinner({ label = 'Carregando' }) {
  return <span className="spinner" role="status" aria-label={label} />
}

/**
 * Banner de feedback. Some sozinho quando é sucesso; erro fica até o professor
 * fechar, porque uma mensagem de erro que desaparece rouba a informação de quem
 * olhou a tela um segundo depois.
 */
export function Banner({ tone = 'info', children, onClose, autoCloseMs }) {
  useEffect(() => {
    if (!autoCloseMs || !onClose) return undefined
    const id = setTimeout(onClose, autoCloseMs)
    return () => clearTimeout(id)
  }, [autoCloseMs, onClose])

  return (
    <div className={`banner banner--${tone}`} role={tone === 'error' ? 'alert' : 'status'}>
      <span className="banner__text">{children}</span>
      {onClose && (
        <button type="button" className="banner__close" onClick={onClose} aria-label="Fechar">
          <IconClose />
        </button>
      )}
    </div>
  )
}

/** Fecha o popover em clique fora ou Escape. */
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

/** Menu de ações ("..."). */
export function Menu({ label = 'Ações', items, align = 'right' }) {
  const [open, setOpen] = useState(false)
  const ref = useRef(null)
  useDismiss(ref, () => setOpen(false), open)

  return (
    <div className="menu" ref={ref}>
      <button
        type="button"
        className="menu__trigger"
        aria-label={label}
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <span aria-hidden="true">•••</span>
      </button>
      {open && (
        <ul className={`menu__list menu__list--${align}`} role="menu">
          {items
            .filter((item) => !item.hidden)
            .map((item) => (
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
      )}
    </div>
  )
}

/**
 * Filtro suspenso com múltipla escolha (Disciplinas, Séries, Turmas) ou escolha
 * única (Status).
 */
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
    const next = selected.includes(optionValue)
      ? selected.filter((v) => v !== optionValue)
      : [...selected, optionValue]
    onChange(next)
  }

  return (
    <div className="filter" ref={ref}>
      <button
        type="button"
        className={`filter__trigger${selected.length ? ' filter__trigger--active' : ''}`}
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        {summary}
        <IconChevronDown className="filter__caret" />
      </button>
      {open && (
        <div className="filter__panel">
          {options.map((option) => (
            <label key={option.value} className="filter__option">
              <input
                type={multiple ? 'checkbox' : 'radio'}
                checked={selected.includes(option.value)}
                onChange={() => toggle(option.value)}
              />
              <span>{option.label}</span>
            </label>
          ))}
          {selected.length > 0 && (
            <button
              type="button"
              className="filter__clear"
              onClick={() => {
                onChange(multiple ? [] : '')
                setOpen(false)
              }}
            >
              Limpar
            </button>
          )}
        </div>
      )}
    </div>
  )
}

/** Diálogo modal. */
export function Modal({ title, children, onClose, footer, wide = false }) {
  const titleId = useId()

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKey)
    // Trava o scroll do fundo enquanto o diálogo está aberto.
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = previous
    }
  }, [onClose])

  return (
    <div className="overlay" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div
        className={`modal${wide ? ' modal--wide' : ''}`}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
      >
        <header className="modal__head">
          <h2 className="modal__title" id={titleId}>
            {title}
          </h2>
          <button type="button" className="modal__close" onClick={onClose} aria-label="Fechar">
            <IconClose />
          </button>
        </header>
        <div className="modal__body">{children}</div>
        {footer && <footer className="modal__foot">{footer}</footer>}
      </div>
    </div>
  )
}

/** Campo de texto rotulado. */
export function Field({ label, hint, error, children, htmlFor }) {
  return (
    <div className={`field${error ? ' field--error' : ''}`}>
      <label className="field__label" htmlFor={htmlFor}>
        {label}
      </label>
      {children}
      {error ? (
        <span className="field__error">{error}</span>
      ) : (
        hint && <span className="field__hint">{hint}</span>
      )}
    </div>
  )
}

/**
 * Lista editável de textos (objetivos, recursos, critérios).
 *
 * Vira exatamente o array que o backend guarda — sem editor de texto rico, que
 * está fora do escopo desta iteração.
 */
export function EditableList({ items, onChange, placeholder, addLabel = 'Adicionar item' }) {
  const update = (index, text) => {
    const next = [...items]
    next[index] = text
    onChange(next)
  }
  const remove = (index) => onChange(items.filter((_, i) => i !== index))

  return (
    <div className="editable-list">
      {items.map((item, index) => (
        <div className="editable-list__row" key={index}>
          <textarea
            className="editable-list__input"
            rows={1}
            value={item}
            placeholder={placeholder}
            onChange={(e) => update(index, e.target.value)}
            onInput={(e) => {
              e.target.style.height = 'auto'
              e.target.style.height = `${e.target.scrollHeight}px`
            }}
          />
          <button
            type="button"
            className="editable-list__remove"
            onClick={() => remove(index)}
            aria-label="Remover item"
          >
            <IconClose />
          </button>
        </div>
      ))}
      <button type="button" className="editable-list__add" onClick={() => onChange([...items, ''])}>
        + {addLabel}
      </button>
    </div>
  )
}
