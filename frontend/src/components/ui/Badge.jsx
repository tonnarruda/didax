import { cx } from '../../lib/cx.js'
import { Icon } from './Icon.jsx'
import './Badge.css'

/** Selo de status curto ("Ativa", "Convite pendente"). tone: neutral, info, success, warning, danger. */
export function Badge({ tone = 'neutral', children }) {
  return <span className={cx('badge', `badge--${tone}`)}>{children}</span>
}

/** Chip de seleção (habilidade BNCC escolhida); onRemove mostra o X acessível. */
export function Chip({ children, onRemove, removeLabel }) {
  return (
    <span className="chip">
      <span className="chip__text">{children}</span>
      {onRemove && (
        <button type="button" className="chip__remove" onClick={onRemove} aria-label={removeLabel ?? `Remover ${children}`}>
          <Icon name="close" size={14} />
        </button>
      )}
    </span>
  )
}
