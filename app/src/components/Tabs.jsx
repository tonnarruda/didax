import { useEffect, useRef } from 'react'

import './Tabs.css'

/**
 * Abas do Didax: o único componente de abas do app da escola, do backoffice e
 * do portal dos responsáveis (o padrão nasceu no backoffice). Sublinhado na
 * cor primária, contagem opcional ao lado do nome, rolagem horizontal no
 * celular e teclado do WAI-ARIA (setas, Home e End trocam de aba).
 *
 * tabs: [{ id, label, Icon?, count? }]; count aparece quando é maior que 0.
 * Os ids seguem o prefixo: `${idPrefix}-tab-${id}` e `${idPrefix}-panel-${id}`.
 * panels=false quando a aba troca um filtro da página, não um painel: aí não
 * há aria-controls apontando para um painel que não existe.
 */
export function Tabs({ tabs, active, onChange, idPrefix, label, panels = true, className = '' }) {
  const listRef = useRef(null)

  // No celular a barra rola: a aba ativa entra na tela, só na horizontal (um
  // scrollIntoView rolaria a página até as abas ao abrir a tela).
  useEffect(() => {
    const list = listRef.current
    const tab = list?.querySelector('[aria-selected="true"]')
    if (!list || !tab || list.scrollWidth <= list.clientWidth) return
    const left = tab.offsetLeft - list.offsetLeft
    if (left < list.scrollLeft) list.scrollLeft = left
    else if (left + tab.offsetWidth > list.scrollLeft + list.clientWidth) list.scrollLeft = left + tab.offsetWidth - list.clientWidth
  }, [active])

  const onKey = (e) => {
    const i = tabs.findIndex((t) => t.id === active)
    const next = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: tabs.length - 1 }[e.key]
    if (next === undefined) return
    e.preventDefault()
    const t = tabs[(next + tabs.length) % tabs.length]
    onChange(t.id)
    document.getElementById(`${idPrefix}-tab-${t.id}`)?.focus()
  }

  return (
    <div ref={listRef} className={`tabs ${className}`.trim()} role="tablist" aria-label={label} onKeyDown={onKey}>
      {tabs.map(({ id, label: text, Icon, count }) => (
        <button
          key={id}
          id={`${idPrefix}-tab-${id}`}
          type="button"
          role="tab"
          aria-selected={active === id}
          aria-controls={panels ? `${idPrefix}-panel-${id}` : undefined}
          tabIndex={active === id ? 0 : -1}
          className="tabs__tab"
          onClick={() => onChange(id)}
        >
          {Icon && <Icon width={16} height={16} aria-hidden="true" />}
          {text}
          {count > 0 && <span className="tabs__count">{count}</span>}
        </button>
      ))}
    </div>
  )
}

/** Painel da aba ativa, ligado à aba pelo mesmo prefixo. */
export function TabPanel({ idPrefix, id, className = '', children, ...rest }) {
  return (
    <div className={`tabs__panel ${className}`.trim()} role="tabpanel" id={`${idPrefix}-panel-${id}`} aria-labelledby={`${idPrefix}-tab-${id}`} {...rest}>
      {children}
    </div>
  )
}
