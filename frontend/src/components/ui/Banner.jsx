import { cx } from '../../lib/cx.js'
import { Icon } from './Icon.jsx'
import './Banner.css'

const icons = { info: 'info', success: 'check', warning: 'alert', danger: 'alert' }

/**
 * Aviso dentro da página. tone: info, success, warning, danger. danger e
 * warning são anunciados na hora (role=alert); os outros, com calma (status).
 */
export function Banner({ tone = 'info', title, action, children }) {
  const urgent = tone === 'danger' || tone === 'warning'
  return (
    <div className={cx('banner', `banner--${tone}`)} role={urgent ? 'alert' : 'status'}>
      <span className="banner__icon">
        <Icon name={icons[tone]} />
      </span>
      <div className="banner__text">
        {title && <p className="banner__title">{title}</p>}
        {children && <div className="banner__body">{children}</div>}
      </div>
      {action && <div className="banner__action">{action}</div>}
    </div>
  )
}
