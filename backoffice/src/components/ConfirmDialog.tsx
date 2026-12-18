import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Button } from './Button'

export interface ConfirmDialogProps {
  open: boolean
  title: string
  message: ReactNode
  confirmLabel?: string
  danger?: boolean
  /** Para operação crítica: a pessoa digita este texto para liberar o botão. */
  typeToConfirm?: string
  busy?: boolean
  onConfirm: () => void
  onCancel: () => void
}

/** Confirmação para operações críticas (§4.1). */
export function ConfirmDialog({ open, title, message, confirmLabel = 'Confirmar', danger, typeToConfirm, busy, onConfirm, onCancel }: ConfirmDialogProps) {
  const ref = useRef<HTMLDialogElement>(null)
  const [typed, setTyped] = useState('')
  useEffect(() => {
    const d = ref.current
    if (!d) return
    if (open && !d.open) {
      setTyped('')
      if (typeof d.showModal === 'function') d.showModal()
      else d.setAttribute('open', '')
    }
    if (!open && d.open) {
      if (typeof d.close === 'function') d.close()
      else d.removeAttribute('open')
    }
  }, [open])
  const blocked = !!typeToConfirm && typed.trim() !== typeToConfirm
  return (
    <dialog ref={ref} className="dialog" aria-labelledby="confirm-title" onCancel={(e) => (e.preventDefault(), onCancel())}>
      {open && (
        <>
          <h2 id="confirm-title" className="dialog__title">
            {title}
          </h2>
          <div className="dialog__body">{message}</div>
          {typeToConfirm && (
            <label className="field">
              <span className="field__label">
                Digite <strong>{typeToConfirm}</strong> para confirmar
              </span>
              <input className="input" value={typed} onChange={(e) => setTyped(e.target.value)} autoFocus />
            </label>
          )}
          <div className="dialog__actions">
            <Button variant="ghost" onClick={onCancel} disabled={busy}>
              Cancelar
            </Button>
            <Button variant={danger ? 'danger' : 'primary'} onClick={onConfirm} disabled={blocked} busy={busy}>
              {confirmLabel}
            </Button>
          </div>
        </>
      )}
    </dialog>
  )
}
