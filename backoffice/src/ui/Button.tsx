import type { ButtonHTMLAttributes, ReactNode } from 'react'

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger'

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant
  size?: 'md' | 'sm'
  busy?: boolean
  children: ReactNode
}

export function Button({ variant = 'secondary', size = 'md', busy, disabled, children, type = 'button', className, ...rest }: ButtonProps) {
  return (
    <button
      type={type}
      className={`btn btn--${variant} ${size === 'sm' ? 'btn--sm' : ''} ${className ?? ''}`}
      disabled={disabled || busy}
      aria-busy={busy || undefined}
      {...rest}
    >
      {busy ? <span className="spinner" aria-hidden /> : null}
      {children}
    </button>
  )
}
