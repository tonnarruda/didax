import { IconSearch } from './icons/Icons.jsx'

/** Cabeçalho das listas no padrão do legado: título, texto e ação principal. */
export function ListHead({ title, subtitle, action }) {
  return (
    <div className="pl-head">
      <div className="pl-head__text">
        <h1 className="pl-head__title">{title}</h1>
        {subtitle ? <p className="pl-head__sub">{subtitle}</p> : null}
      </div>
      {action}
    </div>
  )
}

/** Busca da faixa de filtros. */
export function ListSearch({ value, onChange, placeholder, label }) {
  return (
    <div className="pl-search">
      <IconSearch className="pl-search__icon" />
      <input
        className="pe-input pl-search__input"
        type="search"
        placeholder={placeholder}
        aria-label={label || placeholder}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
    </div>
  )
}

/** Estado vazio tracejado das listas. */
export function ListEmpty({ icon: Icon, title, text, action }) {
  return (
    <div className="pl-empty">
      {Icon ? <Icon className="pl-empty__icon" /> : null}
      <div className="pl-empty__text">
        <h2 className="pl-empty__title">{title}</h2>
        <p className="pl-empty__desc">{text}</p>
      </div>
      {action}
    </div>
  )
}

/** Selo de situação do cartão. */
export function StatusTag({ children, tone = 'neutral' }) {
  return <span className={`pe-tag pe-tag--${tone}`}>{children}</span>
}

export function statusTone(status) {
  if (status === 'published' || status === 'active') return 'positive'
  if (status === 'draft' || status === 'pending') return 'warning'
  if (status === 'archived' || status === 'inactive' || status === 'trashed') return 'neutral'
  return 'neutral'
}
