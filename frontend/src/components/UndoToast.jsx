import { useEffect, useRef, useState } from 'react'

import { IconClose } from './icons/Icons.jsx'
import './UndoToast.css'

export const UNDO_TOAST_MS = 8000

/**
 * Aviso no rodapé da tela com "Desfazer", para ação que já aconteceu (remover
 * questão). Fica perto de onde a pessoa está, mesmo com a página rolada; pausa
 * com o mouse em cima ou o foco dentro, e some sozinho depois de UNDO_TOAST_MS.
 * `version` muda a cada nova ação e reinicia a contagem.
 */
export default function UndoToast({ message, detail, version, onUndo, onClose, undoLabel = 'Desfazer' }) {
  const [paused, setPaused] = useState(false)
  const onCloseRef = useRef(onClose)
  useEffect(() => {
    onCloseRef.current = onClose
  })

  useEffect(() => {
    if (paused) return undefined
    const timer = setTimeout(() => onCloseRef.current?.(), UNDO_TOAST_MS)
    return () => clearTimeout(timer)
  }, [paused, version])

  return (
    <div
      className="undo-toast"
      role="status"
      aria-live="polite"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={(e) => !e.currentTarget.contains(e.relatedTarget) && setPaused(false)}
    >
      <span className="undo-toast__text">
        <span className="undo-toast__title">{message}</span>
        {detail && <span className="undo-toast__detail">{detail}</span>}
      </span>
      <button type="button" className="undo-toast__undo" onClick={onUndo}>{undoLabel}</button>
      <button type="button" className="undo-toast__close" onClick={onClose} aria-label="Fechar aviso">
        <IconClose />
      </button>
    </div>
  )
}
