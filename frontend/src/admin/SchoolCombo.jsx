import { useEffect, useId, useMemo, useRef, useState } from 'react'

import { IconChevronDown } from '../components/icons/Icons.jsx'
import { Chip, Spinner } from '../components/ui.jsx'
import { findSchools, isSuspended } from '../lib/adminSession.js'

/** Seletor de escola com busca. Setas, Enter e Esc funcionam a partir da busca. */
export default function SchoolCombo({ schools, value, label, open, onOpenChange, onPick }) {
  const { items, error, load } = schools
  const [term, setTerm] = useState('')
  const [active, setActive] = useState(0)
  const box = useRef(null)
  const trigger = useRef(null)
  const search = useRef(null)
  const list = useRef(null)
  const id = useId()
  const shown = useMemo(() => findSchools(items ?? [], term), [items, term])

  useEffect(() => {
    if (!open) return undefined
    setTerm('')
    if (!items) load()
    search.current?.focus()
    const outside = (e) => !box.current?.contains(e.target) && onOpenChange(false)
    document.addEventListener('mousedown', outside)
    return () => document.removeEventListener('mousedown', outside)
    // eslint-disable-next-line react-hooks/exhaustive-deps -- só ao abrir e fechar
  }, [open])

  // Abre na escola atual; ao buscar, na primeira encontrada.
  useEffect(() => {
    const at = term ? 0 : Math.max(0, shown.findIndex((s) => s.id === value))
    setActive(at)
  }, [term, shown, value, open])

  useEffect(() => {
    if (open) list.current?.children[active]?.scrollIntoView({ block: 'nearest' })
  }, [active, open, shown])

  const close = () => {
    onOpenChange(false)
    trigger.current?.focus()
  }
  const pick = (school) => {
    if (!school || isSuspended(school)) return
    close()
    if (school.id !== value) onPick(school)
  }
  const onKeyDown = (e) => {
    if (e.key === 'Escape') {
      e.preventDefault()
      close()
    } else if (e.key === 'Enter') {
      e.preventDefault()
      pick(shown[active])
    } else if (e.key === 'Tab') onOpenChange(false)
    else if (shown.length && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
      e.preventDefault()
      setActive((i) => (i + (e.key === 'ArrowDown' ? 1 : -1) + shown.length) % shown.length)
    }
  }

  return (
    <div className="school-combo" ref={box}>
      <button
        ref={trigger}
        type="button"
        className="school-combo__trigger"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={value ? `Escola: ${label}. Trocar` : 'Escolher escola'}
        title={label}
        onClick={() => onOpenChange(!open)}
      >
        <span>{label || 'Escolher escola'}</span>
        <IconChevronDown aria-hidden="true" />
      </button>
      {open && (
        <div className="school-combo__panel">
          <input
            ref={search}
            className="school-combo__search"
            type="search"
            role="combobox"
            aria-label="Buscar escola"
            aria-expanded="true"
            aria-controls={`${id}-list`}
            aria-activedescendant={shown[active] ? `${id}-${active}` : undefined}
            autoComplete="off"
            placeholder="Buscar por nome ou CNPJ"
            value={term}
            onChange={(e) => setTerm(e.target.value)}
            onKeyDown={onKeyDown}
          />
          {!items && !error && <div className="school-combo__state"><Spinner label="Carregando escolas" /></div>}
          {!items && error && (
            <div className="school-combo__state" role="alert">
              <p>{error}</p>
              <button type="button" className="btn btn--ghost" onClick={load}>Tentar de novo</button>
            </div>
          )}
          {items && !shown.length && (
            <p className="school-combo__state" role="status">
              {items.length ? `Nenhuma escola encontrada para "${term}".` : 'Nenhuma escola cadastrada.'}
            </p>
          )}
          <ul ref={list} id={`${id}-list`} role="listbox" aria-label="Escolas" className="school-combo__list" hidden={!shown.length}>
            {shown.map((s, i) => (
              // O teclado é tratado na busca, que guarda o foco.
              <li
                key={s.id}
                id={`${id}-${i}`}
                role="option"
                aria-selected={s.id === value}
                aria-disabled={isSuspended(s)}
                className={`school-combo__option${i === active ? ' school-combo__option--active' : ''}`}
                onMouseMove={() => setActive(i)}
                onClick={() => pick(s)}
              >
                <span className="school-combo__text">
                  <strong>{s.name}</strong>
                  <span>{isSuspended(s) ? 'Reative no backoffice para abrir' : s.organization_name}</span>
                </span>
                {isSuspended(s) && <Chip>Suspensa</Chip>}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}
