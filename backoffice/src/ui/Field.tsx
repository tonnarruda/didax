import { useId, type ReactNode } from 'react'
import { cloneElement, isValidElement, type ReactElement } from 'react'

/** Campo com rótulo, dica e erro ligados por id (acessibilidade). */
export function Field({ label, hint, error, required, children, wide }: { label: string; hint?: ReactNode; error?: string; required?: boolean; children: ReactElement; wide?: boolean }) {
  const id = useId()
  const describedBy = [hint ? `${id}-hint` : '', error ? `${id}-err` : ''].filter(Boolean).join(' ') || undefined
  const control = isValidElement(children)
    ? cloneElement(children as ReactElement<Record<string, unknown>>, { id, 'aria-describedby': describedBy, 'aria-invalid': error ? true : undefined, required })
    : children
  return (
    <div className={`field ${wide ? 'field--wide' : ''}`}>
      <label htmlFor={id} className="field__label">
        {label}
        {required && <span aria-hidden> *</span>}
      </label>
      {control}
      {hint && (
        <span id={`${id}-hint`} className="field__hint">
          {hint}
        </span>
      )}
      {error && (
        <span id={`${id}-err`} className="field__error" role="alert">
          {error}
        </span>
      )}
    </div>
  )
}

export function FormGrid({ children }: { children: ReactNode }) {
  return <div className="form-grid">{children}</div>
}
