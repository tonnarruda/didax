import { createContext, useCallback, useContext, useEffect, useId, useRef, useState } from 'react'

/**
 * Confirmação do backoffice com o visual do Didax, no lugar do confirm() do
 * navegador. confirm({ title, message, confirmLabel, tone }) devolve uma
 * Promise<boolean>. Esc e clique fora cancelam; o foco fica preso no modal e
 * volta ao elemento de origem ao fechar.
 */
const ConfirmContext = createContext(null)

export function ConfirmProvider({ children }) {
  const [request, setRequest] = useState(null)

  const confirm = useCallback(
    (options) =>
      new Promise((resolve) => {
        setRequest({ ...options, resolve, returnFocus: document.activeElement })
      }),
    [],
  )

  const close = (answer) => {
    const req = request
    setRequest(null)
    req.resolve(answer)
    if (req.returnFocus && typeof req.returnFocus.focus === 'function') req.returnFocus.focus()
  }

  return (
    <ConfirmContext.Provider value={confirm}>
      {children}
      {request && <ConfirmDialog {...request} onClose={close} />}
    </ConfirmContext.Provider>
  )
}

export function useConfirm() {
  const confirm = useContext(ConfirmContext)
  if (!confirm) throw new Error('useConfirm fora do ConfirmProvider')
  return confirm
}

function ConfirmDialog({ title, message, confirmLabel = 'Confirmar', cancelLabel = 'Cancelar', tone = 'primary', onClose }) {
  const id = useId()
  const dialogRef = useRef(null)
  const cancelRef = useRef(null)

  useEffect(() => {
    // Ação destrutiva começa no Cancelar; as demais, no botão principal.
    const first = tone === 'danger' ? cancelRef.current : dialogRef.current?.querySelector('[data-confirm]')
    first?.focus()
  }, [tone])

  const onKeyDown = (e) => {
    if (e.key === 'Escape') {
      e.preventDefault()
      onClose(false)
      return
    }
    if (e.key !== 'Tab') return
    const buttons = [...dialogRef.current.querySelectorAll('button')]
    const i = buttons.indexOf(document.activeElement)
    const next = e.shiftKey ? (i <= 0 ? buttons.length - 1 : i - 1) : (i + 1) % buttons.length
    e.preventDefault()
    buttons[next].focus()
  }

  return (
    <div className="overlay" onMouseDown={(e) => e.target === e.currentTarget && onClose(false)}>
      <div
        ref={dialogRef}
        className="modal bo__confirm"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby={`${id}-title`}
        aria-describedby={`${id}-msg`}
        onKeyDown={onKeyDown}
      >
        <div className="modal__head">
          <h2 id={`${id}-title`} className="modal__title">
            {title}
          </h2>
        </div>
        <div className="modal__body">
          <p id={`${id}-msg`} className="bo__confirm-msg">
            {message}
          </p>
        </div>
        <div className="modal__foot">
          <button ref={cancelRef} type="button" className="btn btn--ghost" onClick={() => onClose(false)}>
            {cancelLabel}
          </button>
          <button
            type="button"
            data-confirm
            className={tone === 'danger' ? 'btn btn--danger' : 'btn btn--primary'}
            onClick={() => onClose(true)}
          >
            {confirmLabel}
          </button>
        </div>
      </div>
    </div>
  )
}

/** Dica própria (no lugar do title do navegador). Aparece no hover e no foco. */
export function Tip({ label, children }) {
  return (
    <span className="bo__tip" data-tip={label}>
      {children}
    </span>
  )
}
