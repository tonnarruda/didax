import { forwardRef } from 'react'

import { cx } from '../../lib/cx.js'
import { Icon } from './Icon.jsx'
import { Spinner } from './Spinner.jsx'
import './Button.css'

/**
 * Botão. variant: primary (uma por tela), secondary, ghost, danger.
 * loading desabilita e anuncia; iconOnly exige aria-label.
 */
export const Button = forwardRef(function Button(
  { variant = 'secondary', size = 'md', icon, iconOnly = false, loading = false, block = false, type = 'button', className, children, disabled, ...rest },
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
      {loading ? <Spinner size="sm" label="" /> : icon && <Icon name={icon} size={18} />}
      {!iconOnly && <span>{children}</span>}
    </button>
  )
})
