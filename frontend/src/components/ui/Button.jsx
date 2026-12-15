import { forwardRef } from 'react'
import { Link } from 'react-router-dom'

import { cx } from '../../lib/cx.js'
import { Icon } from './Icon.jsx'
import { Spinner } from './Spinner.jsx'
import './Button.css'

/**
 * Botão. variant: primary (uma por tela), secondary, ghost, danger.
 * loading desabilita e anuncia; iconOnly exige aria-label; iconEnd põe o ícone
 * depois do texto (seta de menu suspenso).
 */
export const Button = forwardRef(function Button(
  { variant = 'secondary', size = 'md', icon, iconEnd = false, iconOnly = false, loading = false, block = false, type = 'button', className, children, disabled, ...rest },
  ref,
) {
  if (iconOnly && !rest['aria-label']) throw new Error('botão só com ícone precisa de aria-label')
  return (
    <button
      ref={ref}
      type={type}
      className={cx('btn', `btn--${variant}`, `btn--${size}`, iconOnly && 'btn--icon', block && 'btn--block', className)}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      {...rest}
    >
      {loading ? <Spinner size="sm" label="" /> : icon && !iconEnd && <Icon name={icon} size={18} />}
      {!iconOnly && <span>{children}</span>}
      {!loading && icon && iconEnd && <Icon name={icon} size={18} />}
    </button>
  )
})

/** Link de navegação com cara de botão (a ação principal que leva a outra tela). */
export function ButtonLink({ to, variant = 'secondary', size = 'md', icon, block = false, className, children, ...rest }) {
  return (
    <Link to={to} className={cx('btn', `btn--${variant}`, `btn--${size}`, block && 'btn--block', 'btn--link', className)} {...rest}>
      {icon && <Icon name={icon} size={18} />}
      <span>{children}</span>
    </Link>
  )
}
