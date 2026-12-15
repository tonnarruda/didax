import { cx } from '../../lib/cx.js'
import './Spinner.css'

/** Indicador de carregamento. size: sm, md, lg. label vazio = decorativo (o pai já anuncia). */
export function Spinner({ size = 'md', label = 'Carregando' }) {
  return (
    <span className={cx('spinner', `spinner--${size}`)} role={label ? 'status' : undefined}>
      <span className="spinner__ring" aria-hidden="true" />
      {label && <span className="sr-only">{label}</span>}
    </span>
  )
}
