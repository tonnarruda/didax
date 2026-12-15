import { useId } from 'react'

import { cx } from '../../lib/cx.js'
import './Field.css'

/**
 * Campo com rótulo, ajuda e erro ligados por aria (NF-15). O erro vem dos
 * details do 422 (SPEC-005 BR-57). control: 'input' | 'textarea' | 'select'.
 */
export function Field({ label, hint, error, required, control = 'input', className, children, ...rest }) {
  const id = useId()
  const hintId = hint ? `${id}-hint` : undefined
  const errorId = error ? `${id}-error` : undefined
  const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined
  const props = { id, 'aria-invalid': error ? true : undefined, 'aria-describedby': describedBy, required, ...rest }
  const Control = control
  return (
    <div className={cx('field', error && 'field--error', className)}>
      <label className="field__label" htmlFor={id}>
        {label}
        {required && <span className="field__required" aria-hidden="true"> *</span>}
      </label>
      {control === 'select' ? (
        <select className="field__control field__control--select" {...props}>
          {children}
        </select>
      ) : (
        <Control className={cx('field__control', control === 'textarea' && 'field__control--area')} {...props} />
      )}
      {hint && (
        <p className="field__hint" id={hintId}>
          {hint}
        </p>
      )}
      {error && (
        <p className="field__error" id={errorId}>
          {error}
        </p>
      )}
    </div>
  )
}

/** Caixa de seleção com rótulo clicável e alvo de 44px. */
export function Checkbox({ label, hint, ...rest }) {
  const id = useId()
  return (
    <div className="check">
      <input type="checkbox" id={id} className="check__box" aria-describedby={hint ? `${id}-hint` : undefined} {...rest} />
      <label htmlFor={id} className="check__label">
        {label}
        {hint && (
          <span className="check__hint" id={`${id}-hint`}>
            {hint}
          </span>
        )}
      </label>
    </div>
  )
}
