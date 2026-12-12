import { useEffect, useId, useRef } from 'react'

/**
 * Painel que sobe de baixo (bottom sheet) no app: Criar e Perfil. Fecha no
 * fundo escurecido, no Esc e no botão voltar do teclado; o foco entra nele.
 */
export default function AppSheet({ title, onClose, children }) {
  const titleId = useId()
  const ref = useRef(null)

  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', onKey)
    ref.current?.focus()
    return () => document.removeEventListener('keydown', onKey)
  }, [onClose])

  return (
    <div className="mapp-sheet" onClick={onClose}>
      <div
        ref={ref}
        className="mapp-sheet__panel"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        onClick={(e) => e.stopPropagation()}
      >
        <span className="mapp-sheet__grip" aria-hidden="true" />
        <h2 id={titleId} className="mapp-sheet__title">{title}</h2>
        {children}
      </div>
    </div>
  )
}
