import { useEffect } from 'react'

/**
 * Barra de página do backoffice: abas à esquerda (com ícone e contagem) e
 * ações à direita, na mesma linha. Usada no Painel e em Créditos de IA.
 */
export function PageBar({ children, actions }) {
  return (
    <div className="bo__pagebar">
      {children}
      {actions && <div className="bo__pagebar-actions">{actions}</div>}
    </div>
  )
}

/**
 * Lista de abas acessível: setas esquerda/direita, Home e End trocam de aba.
 * tabs: [{ id, label, Icon?, count? }]. Os ids dos elementos usam o prefixo
 * idPrefix (`${idPrefix}-tab-${id}` e `${idPrefix}-panel-${id}`).
 */
export function Tabs({ tabs, active, onChange, idPrefix, label }) {
  // No celular a barra rola: a aba ativa (ex.: aberta pela URL) entra na tela.
  useEffect(() => {
    document.getElementById(`${idPrefix}-tab-${active}`)?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
  }, [active, idPrefix])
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
    <div className="bo__tabs bo__pagetabs" role="tablist" aria-label={label} onKeyDown={onKey}>
      {tabs.map(({ id, label: text, Icon, count }) => (
        <button
          key={id}
          id={`${idPrefix}-tab-${id}`}
          type="button"
          role="tab"
          aria-selected={active === id}
          aria-controls={`${idPrefix}-panel-${id}`}
          tabIndex={active === id ? 0 : -1}
          className="bo__tab"
          onClick={() => onChange(id)}
        >
          {Icon && <Icon aria-hidden="true" />}
          {text}
          {count > 0 && <span className="bo__tab-count">{count}</span>}
        </button>
      ))}
    </div>
  )
}

export function TabPanel({ idPrefix, id, children }) {
  return (
    <div className="bo__tabpanel" role="tabpanel" id={`${idPrefix}-panel-${id}`} aria-labelledby={`${idPrefix}-tab-${id}`}>
      {children}
    </div>
  )
}
