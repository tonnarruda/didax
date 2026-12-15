import { useEffect, useId, useRef } from 'react'
import { createPortal } from 'react-dom'

import { FOCUSABLE, trapIndex } from '../../lib/focus.js'
import { cx } from '../../lib/cx.js'
import { Button } from './Button.jsx'
import './Modal.css'

/**
 * Diálogo modal (NF-14, NF-15): foco preso, Esc fecha, o foco volta a quem
 * abriu, fundo sem rolagem; no celular ocupa a tela toda. footer recebe os
 * botões (a ação principal por último). dismissable=false para operação em
 * andamento (Esc e o X não fecham).
 */
export function Modal({ open, title, description, onClose, footer, size = 'md', dismissable = true, children }) {
  const ref = useRef(null)
  const titleId = useId()
  const descId = useId()

  useEffect(() => {
    if (!open) return undefined
    const opener = document.activeElement
    const { overflow } = document.body.style
    document.body.style.overflow = 'hidden'
    // Foco no primeiro campo; sem campo, no próprio diálogo.
    const first = ref.current?.querySelector('input, select, textarea') ?? ref.current
    first?.focus()
    return () => {
      document.body.style.overflow = overflow
      if (opener instanceof HTMLElement) opener.focus()
    }
  }, [open])

  if (!open) return null

  const onKeyDown = (e) => {
    if (e.key === 'Escape' && dismissable) {
      e.stopPropagation()
      onClose?.()
      return
    }
    if (e.key !== 'Tab') return
    const items = [...ref.current.querySelectorAll(FOCUSABLE)]
    const next = trapIndex(items.length, items.indexOf(document.activeElement), e.shiftKey)
    if (next < 0) return
    e.preventDefault()
    items[next].focus()
  }

  return createPortal(
    <div className="modal-backdrop" onMouseDown={(e) => dismissable && e.target === e.currentTarget && onClose?.()}>
      <div
        ref={ref}
        className={cx('modal', `modal--${size}`)}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={description ? descId : undefined}
        tabIndex={-1}
        onKeyDown={onKeyDown}
      >
        <header className="modal__head">
          <div>
            <h2 id={titleId} className="modal__title">
              {title}
            </h2>
            {description && (
              <p id={descId} className="modal__desc">
                {description}
              </p>
            )}
          </div>
          {dismissable && <Button variant="ghost" icon="close" iconOnly aria-label="Fechar" onClick={onClose} />}
        </header>
        <div className="modal__body">{children}</div>
        {footer && <footer className="modal__foot">{footer}</footer>}
      </div>
    </div>,
    document.body,
  )
}

/** Confirmação de ação destrutiva ou com custo: diz o que acontece, o botão diz a ação. */
export function Confirm({ open, title, children, confirmLabel, danger = false, busy = false, onConfirm, onCancel }) {
  return (
    <Modal
      open={open}
      title={title}
      onClose={onCancel}
      size="sm"
      dismissable={!busy}
      footer={
        <>
          <Button onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button variant={danger ? 'danger' : 'primary'} loading={busy} onClick={onConfirm}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      {children}
    </Modal>
  )
}
