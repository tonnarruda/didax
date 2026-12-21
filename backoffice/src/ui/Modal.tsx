import { useEffect, useRef, type ReactNode } from 'react'

/**
 * Janela modal. No celular ocupa a tela toda (skill §4: modal longo vira tela
 * cheia). `side` abre como painel lateral para detalhes.
 */
export function Modal({ title, onClose, children, footer, side, wide }: { title: ReactNode; onClose: () => void; children: ReactNode; footer?: ReactNode; side?: boolean; wide?: boolean }) {
  const ref = useRef<HTMLDivElement>(null)
  // onClose num ref: o efeito roda só na montagem. Se dependesse de onClose,
  // cada re-render do pai devolveria o foco ao diálogo e teclas se perderiam.
  const closeRef = useRef(onClose)
  closeRef.current = onClose
  useEffect(() => {
    const prev = document.activeElement as HTMLElement | null
    ref.current?.focus()
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && closeRef.current()
    document.addEventListener('keydown', onKey)
    document.body.classList.add('no-scroll')
    return () => {
      document.removeEventListener('keydown', onKey)
      document.body.classList.remove('no-scroll')
      prev?.focus?.()
    }
  }, [])
  return (
    <div className={`overlay ${side ? 'overlay--side' : ''}`} onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className={`modal ${side ? 'modal--side' : ''} ${wide ? 'modal--wide' : ''}`} role="dialog" aria-modal="true" aria-label={typeof title === 'string' ? title : undefined} tabIndex={-1} ref={ref}>
        <header className="modal__head">
          <h2 className="modal__title">{title}</h2>
          <button type="button" className="icon-btn" aria-label="Fechar" onClick={onClose}>
            ✕
          </button>
        </header>
        <div className="modal__body">{children}</div>
        {footer && <footer className="modal__foot">{footer}</footer>}
      </div>
    </div>
  )
}
